package service

import (
	"context"
	"net/url"
	"strconv"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestAdminUnlimitedBalanceAndBillingCommand(t *testing.T) {
	cfg := &config.Config{}
	billing := NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	defer billing.Stop()

	adminUser := &User{ID: 1, Role: RoleAdmin, Status: StatusActive, Balance: 0}
	apiKey := &APIKey{ID: 10, UserID: 1, Status: StatusActive, Quota: 50, User: adminUser}
	group := &Group{ID: 2, Name: "pro", Platform: PlatformOpenAI, Status: StatusActive, RateMultiplier: 1}

	err := billing.CheckBillingEligibility(context.Background(), adminUser, apiKey, group, nil, PlatformOpenAI)
	require.NoError(t, err)

	subGroup := &Group{ID: 3, Name: "sub", Platform: PlatformAnthropic, Status: StatusActive, SubscriptionType: SubscriptionTypeSubscription}
	err = billing.CheckBillingEligibility(context.Background(), adminUser, apiKey, subGroup, nil, PlatformAnthropic)
	require.NoError(t, err)

	cmd := buildUsageBillingCommand("req-admin-1", &UsageLog{Model: "gpt-image-1.5"}, &postUsageBillingParams{
		Cost:                  &CostBreakdown{TotalCost: 0.4, ActualCost: 0.4},
		User:                  adminUser,
		APIKey:                apiKey,
		Account:               &Account{ID: 5, Type: AccountTypeAPIKey},
		Platform:              PlatformOpenAI,
		AccountRateMultiplier: 1,
		APIKeyService:         noopQuotaUpdater{},
	})
	require.NotNil(t, cmd)
	require.Equal(t, 0.0, cmd.BalanceCost)
	require.Equal(t, 0.0, cmd.SubscriptionCost)
	require.Equal(t, 0.0, cmd.PlatformQuotaCost)
	require.Equal(t, 0.4, cmd.APIKeyQuotaCost)
}

type noopQuotaUpdater struct{}

func (noopQuotaUpdater) UpdateQuotaUsed(context.Context, int64, float64) error     { return nil }
func (noopQuotaUpdater) UpdateRateLimitUsage(context.Context, int64, float64) error { return nil }

func TestAdminImageStudioAssetLifecycleAndGeminiPayload(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{}
	cfg.Pricing.DataDir = dir
	cfg.JWT.Secret = "unit-test-secret"

	svc := NewAdminImageStudioService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, cfg)
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

	asset, err := svc.saveAsset(context.Background(), "image/png", "#1", "clean prompt", pngHeader)
	require.NoError(t, err)
	require.NotEmpty(t, asset.LocalKey)
	require.Contains(t, asset.URL, "/api/v1/image-studio-assets?")

	parsedURL, err := url.Parse(asset.URL)
	require.NoError(t, err)
	exp, err := strconv.ParseInt(parsedURL.Query().Get("exp"), 10, 64)
	require.NoError(t, err)

	resolvedPath, mimeType, err := svc.VerifyAndResolveAsset(parsedURL.Query().Get("key"), exp, parsedURL.Query().Get("sig"))
	require.NoError(t, err)
	require.Equal(t, "image/png", mimeType)
	require.FileExists(t, resolvedPath)

	_, _, err = svc.VerifyAndResolveAsset("../outside.png", exp, parsedURL.Query().Get("sig"))
	require.ErrorIs(t, err, ErrImageStudioAssetForbidden)

	payload3, err := buildStudioGeminiPayload("gemini-3-pro-image", "add lantern", "16:9", "2K", []studioBinaryRef{
		{Asset: asset, MimeType: "image/png", Data: pngHeader},
	}, []studioTurnText{{UserPrompt: "street scene", ResponseText: "Generated"}}, false)
	require.NoError(t, err)
	require.Contains(t, string(payload3), `"aspectRatio":"16:9"`)
	require.Contains(t, string(payload3), `"imageSize":"2K"`)
	require.Contains(t, string(payload3), `"inlineData"`)

	payload25, err := buildStudioGeminiPayload("gemini-2.5-flash-image", "cat", "1:1", "2K", nil, nil, false)
	require.NoError(t, err)
	require.NotContains(t, string(payload25), `"imageSize"`)
}
