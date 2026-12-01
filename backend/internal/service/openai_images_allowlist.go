package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	ExtraImageModelsKey        = "extra_image_models"
	ExtraImageModelPrefixesKey = "extra_image_model_prefixes"
)

var ErrImageModelAuthorizationUnavailable = errors.New("image model authorization is unavailable")

// AllowsExtraImageModel grants only the API-key Images generations path. It
// deliberately does not participate in native model classification or pricing.
func (a *Account) AllowsExtraImageModel(model string) bool {
	if a == nil || !a.IsOpenAI() || a.Type != AccountTypeAPIKey {
		return false
	}
	model = strings.TrimSpace(model)
	if model == "" {
		return false
	}
	for _, key := range []string{ExtraImageModelsKey, ExtraImageModelPrefixesKey} {
		match := func(entry string) bool {
			entry = strings.TrimSpace(entry)
			return entry != "" && (model == entry || (key == ExtraImageModelPrefixesKey && strings.HasPrefix(model, entry)))
		}
		switch entries := a.Extra[key].(type) {
		case []string:
			for _, entry := range entries {
				if match(entry) {
					return true
				}
			}
		case []any:
			for _, entry := range entries {
				if value, ok := entry.(string); ok && match(value) {
					return true
				}
			}
		}
	}
	return false
}

// OpenAIImagesModelError distinguishes local model rejection from upstream
// failure, including a mapping rejected after account selection.
type OpenAIImagesModelError struct{ Model string }

func (e *OpenAIImagesModelError) Error() string {
	if e.Model == "" {
		return "images endpoint requires an image model"
	}
	return fmt.Sprintf("images endpoint requires an image model, got %q", e.Model)
}

func isOpenAIImagesEndpoint(endpoint string) bool {
	return endpoint == openAIImagesGenerationsEndpoint || endpoint == openAIImagesEditsEndpoint
}

func (r *OpenAIImagesRequest) needsExtraImageAuthorization(channelModel string) bool {
	return validateCompatibleImagesModel(r.Model) != nil ||
		(strings.TrimSpace(channelModel) != "" && validateCompatibleImagesModel(channelModel) != nil)
}

// ValidateAccountModels checks the complete chain against one account.
// OpenAI-compatible API-key accounts forward /v1/images/generations and
// /v1/images/edits directly without protocol conversion, so mapped or custom
// model names are not blocked by a hardcoded local image-model whitelist;
// authorization is enforced by group/account model support (model_mapping /
// allowlist) and final model validation is left to the upstream.
// Protocol-converting accounts (OAuth/SetupToken) remain strictly gated to
// native OpenAI image models.
func (r *OpenAIImagesRequest) ValidateAccountModels(account *Account, channelModel string) error {
	if account == nil {
		return &OpenAIImagesModelError{Model: r.Model}
	}
	requestModel := firstNonEmptyString(strings.TrimSpace(channelModel), r.Model)
	if requestModel == "" {
		return &OpenAIImagesModelError{}
	}
	upstreamModel := account.GetMappedModel(requestModel)

	if account.IsOpenAI() && account.Type == AccountTypeAPIKey && isOpenAIImagesEndpoint(r.Endpoint) {
		return nil
	}

	if account.IsOpenAI() && (account.Type == AccountTypeOAuth || account.Type == AccountTypeSetupToken) {
		if err := validateOpenAIImagesModel(requestModel); err != nil {
			return err
		}
		if err := validateOpenAIImagesModel(upstreamModel); err != nil {
			return err
		}
		return nil
	}

	models := []string{r.Model, requestModel, upstreamModel}
	if r.needsExtraImageAuthorization(channelModel) || validateCompatibleImagesModel(upstreamModel) != nil {
		models = append(models, r.clientModel)
	}
	for _, model := range models {
		if model == "" || validateCompatibleImagesModel(model) == nil {
			continue
		}
		return &OpenAIImagesModelError{Model: model}
	}
	return nil
}

// ValidateImagesRouting runs before acquiring slots or writing keepalive bytes.
// Non-native image models can only be served by OpenAI-compatible API-key
// accounts; reject early when the group has none, while leaving per-account
// model_mapping / supported_models checks to scheduling so unconfigured models
// return 404 model_not_found.
func (s *OpenAIGatewayService) ValidateImagesRouting(c *gin.Context, r *OpenAIImagesRequest, channelModel string) error {
	if !r.needsExtraImageAuthorization(channelModel) {
		return nil
	}
	invalidModel := r.Model
	if validateCompatibleImagesModel(invalidModel) == nil {
		invalidModel = channelModel
	}
	rejected := &OpenAIImagesModelError{Model: invalidModel}
	if !isOpenAIImagesEndpoint(r.Endpoint) || s.accountRepo == nil {
		return rejected
	}
	if !r.authorizationLoaded {
		value, _ := c.Get("api_key")
		apiKey, ok := value.(*APIKey)
		if !ok || apiKey == nil {
			return rejected
		}
		ctx := c.Request.Context()
		var accounts []Account
		var err error
		simpleMode := simpleModeAccountScope(ctx, s.cfg)
		if apiKey.GroupID != nil && !simpleMode {
			accounts, err = s.accountRepo.ListByGroup(ctx, *apiKey.GroupID)
		} else {
			accounts, err = s.accountRepo.ListByPlatform(ctx, PlatformOpenAI)
			if !simpleMode {
				ungrouped := make([]Account, 0, len(accounts))
				for _, account := range accounts {
					if len(account.GroupIDs) == 0 && len(account.Groups) == 0 {
						ungrouped = append(ungrouped, account)
					}
				}
				accounts = ungrouped
			}
		}
		if err != nil {
			return ErrImageModelAuthorizationUnavailable
		}
		r.authorizationAccounts, r.authorizationLoaded = filterAPIKeyGroupAccounts(ctx, accounts), true
	}
	for i := range r.authorizationAccounts {
		account := &r.authorizationAccounts[i]
		if !accountAllowedByAPIKeyGroup(c.Request.Context(), account) {
			continue
		}
		if account.IsOpenAI() && account.Type == AccountTypeAPIKey && r.ValidateAccountModels(account, channelModel) == nil {
			return nil
		}
	}
	return rejected
}

type imagesAuthorizationContextKey struct{}
type imagesAuthorization struct {
	request      *OpenAIImagesRequest
	channelModel string
}

// WithModelAuthorization keeps sticky, fallback and fresh-account selection
// subject to the same per-account model validation as ingress and forwarding.
func (r *OpenAIImagesRequest) WithModelAuthorization(ctx context.Context, channelModel string) context.Context {
	if r == nil {
		return ctx
	}
	return context.WithValue(ctx, imagesAuthorizationContextKey{}, imagesAuthorization{r, channelModel})
}

func extraImagesAccountRejected(ctx context.Context, account *Account) bool {
	if ctx == nil {
		return false
	}
	policy, ok := ctx.Value(imagesAuthorizationContextKey{}).(imagesAuthorization)
	if !ok || policy.request == nil {
		return false
	}
	if account == nil {
		return true
	}
	return policy.request.ValidateAccountModels(account, policy.channelModel) != nil
}
