//go:build unit

package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestCompatibleImagesGeminiModels(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, model := range []string{"gemini-2.5-flash-image", "gemini-2.5-flash-image-preview", "gemini-3-pro-image", "gemini-3.1-flash-image"} {
		t.Run(model, func(t *testing.T) {
			body := []byte(fmt.Sprintf(`{"model":%q,"prompt":"draw"}`, model))
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, openAIImagesGenerationsEndpoint, bytes.NewReader(body))
			parsed, err := (&OpenAIGatewayService{}).ParseOpenAIImagesRequest(c, body)
			require.NoError(t, err)
			require.True(t, (&Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey}).SupportsOpenAIImageCapability(parsed.RequiredCapability))
			for _, typ := range []string{AccountTypeOAuth, AccountTypeSetupToken} {
				require.False(t, (&Account{Platform: PlatformOpenAI, Type: typ}).SupportsOpenAIImageCapability(parsed.RequiredCapability))
			}
			require.False(t, isOpenAIImageGenerationModel(model), "compatible image IDs must not enter native Responses normalization")
		})
	}
	for _, model := range []string{"gemini-2.5-pro", "gemini-2.5-flash", "gemini-3-pro-imageless", "unknown-image", "gpt-5.5"} {
		t.Run("reject_"+model, func(t *testing.T) {
			body := []byte(fmt.Sprintf(`{"model":%q,"prompt":"draw"}`, model))
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, openAIImagesGenerationsEndpoint, bytes.NewReader(body))
			_, err := (&OpenAIGatewayService{}).ParseOpenAIImagesRequest(c, body)
			require.ErrorContains(t, err, "images endpoint requires an image model")
		})
	}
}

func TestCompatibleImagesForwardGemini(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, kind := range []string{"generation", "json_edit", "multipart_edit", "composite_multipart_alias", "channel_mapping", "account_mapping"} {
		t.Run(kind, func(t *testing.T) {
			model := "gemini-3.1-flash-image"
			endpoint := openAIImagesGenerationsEndpoint
			contentType := "application/json"
			channelModel := ""
			credentials := map[string]any{"api_key": "image-key", "base_url": "https://compatible.example/v1"}
			requestModel := model
			if kind == "channel_mapping" {
				requestModel, channelModel = "gpt-image-2", model
			}
			if kind == "account_mapping" {
				requestModel = "gpt-image-2"
				credentials["model_mapping"] = map[string]any{requestModel: model}
			}
			body := []byte(fmt.Sprintf(`{"model":%q,"prompt":"draw","size":"1024x1024","custom_field":"preserved"}`, requestModel))
			if kind == "json_edit" {
				endpoint = openAIImagesEditsEndpoint
				body = []byte(fmt.Sprintf(`{"model":%q,"prompt":"draw","images":[{"image_url":"https://source.example/input.png"}],"custom_field":"preserved"}`, model))
			}
			if strings.Contains(kind, "multipart") {
				endpoint = openAIImagesEditsEndpoint
				if kind == "composite_multipart_alias" {
					requestModel = "public-image"
				}
				var buf bytes.Buffer
				writer := multipart.NewWriter(&buf)
				require.NoError(t, writer.WriteField("model", requestModel))
				require.NoError(t, writer.WriteField("prompt", "draw"))
				require.NoError(t, writer.WriteField("custom_field", "preserved"))
				part, err := writer.CreateFormFile("image", "input.png")
				require.NoError(t, err)
				_, err = part.Write([]byte("original-image-bytes"))
				require.NoError(t, err)
				require.NoError(t, writer.Close())
				body, contentType = buf.Bytes(), writer.FormDataContentType()
			}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
			c.Request.Header.Set("Content-Type", contentType)
			if kind == "composite_multipart_alias" {
				ctx := WithResolvedTargetPlatform(c.Request.Context(), PlatformOpenAI)
				ctx = WithCompositeRouteDecision(ctx, CompositeRouteDecision{Matched: true, TargetPlatform: PlatformOpenAI, UpstreamModel: model, PublicModel: requestModel})
				c.Request = c.Request.WithContext(ctx)
			}
			upstream := &httpUpstreamRecorder{resp: &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"data":[{"b64_json":"aW1hZ2U="}]}`))}}
			svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
			parsed, err := svc.ParseOpenAIImagesRequest(c, body)
			require.NoError(t, err)
			if kind == "channel_mapping" {
				require.Equal(t, OpenAIImagesCapabilityAPIKey, parsed.RequiredCapabilityForModel(channelModel))
			}
			result, err := svc.ForwardImages(c.Request.Context(), c, &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: credentials}, body, parsed, channelModel)
			require.NoError(t, err)
			require.Equal(t, 1, result.ImageCount)
			require.Equal(t, model, result.UpstreamModel)
			require.Equal(t, firstNonEmptyString(channelModel, parsed.Model), result.Model)
			require.Equal(t, "https://compatible.example"+endpoint, upstream.lastReq.URL.String())
			require.Equal(t, "Bearer image-key", upstream.lastReq.Header.Get("Authorization"))
			if strings.Contains(kind, "multipart") {
				r := httptest.NewRequest(http.MethodPost, endpoint, bytes.NewReader(upstream.lastBody))
				r.Header.Set("Content-Type", upstream.lastReq.Header.Get("Content-Type"))
				require.NoError(t, r.ParseMultipartForm(1<<20))
				require.Equal(t, model, r.FormValue("model"))
				require.Equal(t, "preserved", r.FormValue("custom_field"))
				file, _, err := r.FormFile("image")
				require.NoError(t, err)
				defer file.Close()
				data, err := io.ReadAll(file)
				require.NoError(t, err)
				require.Equal(t, "original-image-bytes", string(data))
			} else {
				require.Equal(t, model, gjson.GetBytes(upstream.lastBody, "model").String())
				require.Equal(t, "preserved", gjson.GetBytes(upstream.lastBody, "custom_field").String())
			}
		})
	}
}

func TestCompatibleImagesNativeAccountsRejectGeminiBeforeForwarding(t *testing.T) {
	for _, typ := range []string{AccountTypeOAuth, AccountTypeSetupToken} {
		for _, mapping := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/mapping=%t", typ, mapping), func(t *testing.T) {
				model := "gemini-3-pro-image"
				account := &Account{Platform: PlatformOpenAI, Type: typ, Credentials: map[string]any{"access_token": "unused"}}
				if mapping {
					account.Credentials["model_mapping"] = map[string]any{"gpt-image-2": model}
					model = "gpt-image-2"
				}
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				c.Request = httptest.NewRequest(http.MethodPost, openAIImagesGenerationsEndpoint, nil)
				upstream := &httpUpstreamRecorder{}
				svc := &OpenAIGatewayService{httpUpstream: upstream}
				_, err := svc.ForwardImages(context.Background(), c, account, nil, &OpenAIImagesRequest{Model: model}, "")
				require.ErrorContains(t, err, "images endpoint requires an image model")
				require.Empty(t, upstream.requests)
			})
		}
	}
}

func TestOpenAIImagesMappedNonStandardModelPassthroughAndBilling(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const (
		publicModel   = "gpt-image-2.5-sunburst"
		upstreamModel = "image-1"
		upstreamBody  = `{"created":1796123750,"data":[{"url":"https://example.com/xxx.png"}],"task_id":122209,"requested_count":1,"delivered_count":1,"partial":false,"refunded":false}`
	)

	for _, mode := range []string{"account_mapping", "channel_mapping", "composite_mapping"} {
		t.Run(mode, func(t *testing.T) {
			gid := int64(880)
			group := &Group{
				ID:                   gid,
				Platform:             PlatformOpenAI,
				AllowImageGeneration: true,
				RateMultiplier:       1,
				ModelPricing: []ChannelModelPricing{{
					Models:      []string{publicModel},
					Platform:    PlatformOpenAI,
					BillingMode: BillingModeImage,
					PerRequestPrice: f64p(0.08),
				}},
			}
			key := &APIKey{ID: 88, GroupID: &gid, Group: group}
			account := &Account{
				ID:          101,
				Platform:    PlatformOpenAI,
				Type:        AccountTypeAPIKey,
				Status:      StatusActive,
				Schedulable: true,
				GroupIDs:    []int64{gid},
				Credentials: map[string]any{
					"api_key":  "compat-key",
					"base_url": "https://compat-images.example/v1",
				},
			}
			channelModel := ""
			fields := ChannelUsageFields{OriginalModel: publicModel}
			switch mode {
			case "account_mapping":
				account.Credentials["model_mapping"] = map[string]any{publicModel: upstreamModel}
			case "channel_mapping":
				channelModel = upstreamModel
				fields = (ChannelMappingResult{
					Mapped:             true,
					MappedModel:        upstreamModel,
					BillingModelSource: BillingModelSourceChannelMapped,
				}).ToUsageFields(publicModel, upstreamModel)
			case "composite_mapping":
				account.Credentials["model_mapping"] = map[string]any{upstreamModel: upstreamModel}
			}

			reqBody := []byte(`{"model":"gpt-image-2.5-sunburst","prompt":"draw a sunburst","n":1,"size":"1024x1024","quality":"high","response_format":"url","steps":24,"custom_ext":{"keep":true}}`)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, openAIImagesGenerationsEndpoint, bytes.NewReader(reqBody))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Set("api_key", key)
			if mode == "composite_mapping" {
				ctx := WithResolvedTargetPlatform(c.Request.Context(), PlatformOpenAI)
				ctx = WithCompositeRouteDecision(ctx, CompositeRouteDecision{
					Matched:        true,
					TargetPlatform: PlatformOpenAI,
					UpstreamModel:  upstreamModel,
					PublicModel:    publicModel,
				})
				c.Request = c.Request.WithContext(ctx)
			}

			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: http.StatusOK,
				Header: http.Header{
					"Content-Type": {"application/json; charset=utf-8"},
					"X-Request-Id": {"req-custom-img-1"},
				},
				Body: io.NopCloser(strings.NewReader(upstreamBody)),
			}}
			usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
			billingRepo := &openAIRecordUsageBillingRepoStub{}
			svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
			pricingSvc := &PricingService{pricingData: map[string]*LiteLLMModelPricing{
				publicModel: {OutputCostPerImage: 0.08},
			}}
			billingSvc := NewBillingService(&config.Config{}, pricingSvc)
			svc.billingService = billingSvc
			svc.resolver = NewModelPricingResolver(nil, billingSvc)
			svc.httpUpstream = upstream
			svc.accountRepo = &imageAuthorizationRepo{accounts: []Account{*account}}

			parsed, err := svc.ParseOpenAIImagesRequest(c, reqBody)
			require.NoError(t, err)
			require.NoError(t, svc.ValidateImagesRouting(c, parsed, channelModel))

			forwardCtx := WithImageBillingModel(c.Request.Context(), fields)
			result, err := svc.ForwardImages(forwardCtx, c, account, reqBody, parsed, channelModel)
			require.NoError(t, err)
			require.Equal(t, upstreamModel, result.UpstreamModel)
			require.Equal(t, 1, result.ImageCount)
			require.Equal(t, 0, result.Usage.InputTokens)
			require.Equal(t, 0, result.Usage.OutputTokens)

			// Only model was rewritten; all standard and custom fields are preserved.
			require.Len(t, upstream.requests, 1)
			require.Equal(t, "https://compat-images.example/v1/images/generations", upstream.lastReq.URL.String())
			require.Equal(t, upstreamModel, gjson.GetBytes(upstream.lastBody, "model").String())
			require.Equal(t, "draw a sunburst", gjson.GetBytes(upstream.lastBody, "prompt").String())
			require.Equal(t, int64(1), gjson.GetBytes(upstream.lastBody, "n").Int())
			require.Equal(t, "1024x1024", gjson.GetBytes(upstream.lastBody, "size").String())
			require.Equal(t, "high", gjson.GetBytes(upstream.lastBody, "quality").String())
			require.Equal(t, "url", gjson.GetBytes(upstream.lastBody, "response_format").String())
			require.Equal(t, int64(24), gjson.GetBytes(upstream.lastBody, "steps").Int())
			require.True(t, gjson.GetBytes(upstream.lastBody, "custom_ext.keep").Bool())

			// Response status, Content-Type, and body (including extension fields) pass through verbatim.
			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))
			require.Equal(t, upstreamBody, rec.Body.String())

			// Billing uses client original model pricing and succeeds without upstream usage.
			require.NoError(t, svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
				Result:             result,
				APIKey:             key,
				User:               &User{ID: 1},
				Account:            account,
				ChannelUsageFields: fields,
			}))
			require.Equal(t, 1, billingRepo.calls)
			require.InDelta(t, 0.08, billingRepo.lastCmd.BalanceCost, 1e-12)
			require.NotNil(t, usageRepo.lastLog)
			require.Equal(t, publicModel, usageRepo.lastLog.RequestedModel)
			require.Equal(t, 1, usageRepo.lastLog.ImageCount)
			require.NotNil(t, usageRepo.lastLog.UpstreamModel)
			require.Equal(t, upstreamModel, *usageRepo.lastLog.UpstreamModel)
		})
	}
}

func TestOpenAIImagesMappedNonStandardModelEditsMultipartAndNoUsageFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const (
		publicModel   = "gpt-image-2.5-sunburst"
		upstreamModel = "image-1"
		upstreamBody  = `{"created":1796123750,"data":[{"url":"https://example.com/edited.png"}],"task_id":122210,"partial":false}`
	)

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	require.NoError(t, writer.WriteField("model", publicModel))
	require.NoError(t, writer.WriteField("prompt", "add sunlight"))
	require.NoError(t, writer.WriteField("n", "1"))
	require.NoError(t, writer.WriteField("custom_param", "keep-me"))
	part, err := writer.CreateFormFile("image", "src.png")
	require.NoError(t, err)
	_, err = part.Write([]byte("raw-png-bytes"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	gid := int64(881)
	key := &APIKey{ID: 89, GroupID: &gid, Group: &Group{ID: gid, Platform: PlatformOpenAI, AllowImageGeneration: true, RateMultiplier: 1}}
	account := &Account{
		ID:          102,
		Platform:    PlatformOpenAI,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		GroupIDs:    []int64{gid},
		Credentials: map[string]any{
			"api_key":       "compat-key",
			"base_url":      "https://compat-images.example/v1",
			"model_mapping": map[string]any{publicModel: upstreamModel},
		},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, openAIImagesEditsEndpoint, bytes.NewReader(buf.Bytes()))
	c.Request.Header.Set("Content-Type", writer.FormDataContentType())
	c.Set("api_key", key)

	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(upstreamBody)),
	}}
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	billingRepo := &openAIRecordUsageBillingRepoStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	pricingSvc := &PricingService{pricingData: map[string]*LiteLLMModelPricing{
		publicModel: {OutputCostPerImage: 0.05},
	}}
	svc.billingService = NewBillingService(&config.Config{}, pricingSvc)
	svc.httpUpstream = upstream
	svc.accountRepo = &imageAuthorizationRepo{accounts: []Account{*account}}

	parsed, err := svc.ParseOpenAIImagesRequest(c, buf.Bytes())
	require.NoError(t, err)
	result, err := svc.ForwardImages(c.Request.Context(), c, account, buf.Bytes(), parsed, "")
	require.NoError(t, err)
	require.Equal(t, 1, result.ImageCount)
	require.Equal(t, upstreamBody, rec.Body.String())

	// Verify multipart only rewrote model and kept all other parts intact.
	r := httptest.NewRequest(http.MethodPost, openAIImagesEditsEndpoint, bytes.NewReader(upstream.lastBody))
	r.Header.Set("Content-Type", upstream.lastReq.Header.Get("Content-Type"))
	require.NoError(t, r.ParseMultipartForm(1<<20))
	require.Equal(t, upstreamModel, r.FormValue("model"))
	require.Equal(t, "add sunlight", r.FormValue("prompt"))
	require.Equal(t, "keep-me", r.FormValue("custom_param"))
	file, _, err := r.FormFile("image")
	require.NoError(t, err)
	defer file.Close()
	data, err := io.ReadAll(file)
	require.NoError(t, err)
	require.Equal(t, "raw-png-bytes", string(data))

	// Billing falls back to original model's PricingService entry when image-1 is absent.
	require.NoError(t, svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result:             result,
		APIKey:             key,
		User:               &User{ID: 1},
		Account:            account,
		ChannelUsageFields: ChannelUsageFields{OriginalModel: publicModel},
	}))
	require.Equal(t, 1, billingRepo.calls)
	require.InDelta(t, 0.05*1.5, billingRepo.lastCmd.BalanceCost, 1e-12) // default 2K tier multiplier when size omitted
}

func TestOpenAIImagesParseRejectsExplicitEmptyModel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, body := range []string{
		`{"model":"","prompt":"draw"}`,
		`{"model":"   ","prompt":"draw"}`,
		`{"model":null,"prompt":"draw"}`,
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, openAIImagesGenerationsEndpoint, strings.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		_, err := (&OpenAIGatewayService{}).ParseOpenAIImagesRequest(c, []byte(body))
		require.Error(t, err)
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	require.NoError(t, w.WriteField("model", "  "))
	require.NoError(t, w.WriteField("prompt", "edit"))
	part, err := w.CreateFormFile("image", "a.png")
	require.NoError(t, err)
	_, err = part.Write([]byte("png"))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, openAIImagesEditsEndpoint, bytes.NewReader(buf.Bytes()))
	c.Request.Header.Set("Content-Type", w.FormDataContentType())
	_, err = (&OpenAIGatewayService{}).ParseOpenAIImagesRequest(c, buf.Bytes())
	require.ErrorContains(t, err, "model is required")
}
