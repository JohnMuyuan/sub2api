package handler

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestOpenAIGatewayHandlerImages_RejectsBeforeScheduling(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		model       string
		allowImages bool
		status      int
		errorType   string
	}{
		{"gpt-image-2", false, http.StatusForbidden, "permission_error"},
		{"nai-diffusion-4-5-full", false, http.StatusForbidden, "permission_error"},
		{"nai-diffusion-4-5-full", true, http.StatusBadRequest, "invalid_request_error"},
	} {
		t.Run(tc.model+tc.errorType, func(t *testing.T) {
			body := []byte(`{"model":"` + tc.model + `","prompt":"draw","size":"1024x1024"}`)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", bytes.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")
			groupID := int64(111)
			c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
				ID: 222, GroupID: &groupID,
				Group: &service.Group{ID: groupID, AllowImageGeneration: tc.allowImages},
				User:  &service.User{ID: 333},
			})
			c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 333, Concurrency: 1})
			h := &OpenAIGatewayHandler{
				gatewayService:      &service.OpenAIGatewayService{},
				billingCacheService: &service.BillingCacheService{},
				apiKeyService:       &service.APIKeyService{},
				concurrencyHelper:   &ConcurrencyHelper{concurrencyService: &service.ConcurrencyService{}},
			}
			h.Images(c)
			require.Equal(t, tc.status, rec.Code)
			require.Equal(t, tc.errorType, gjson.GetBytes(rec.Body.Bytes(), "error.type").String())
			if tc.allowImages {
				require.Contains(t, rec.Body.String(), "images endpoint requires an image model")
			} else {
				require.Contains(t, rec.Body.String(), service.ImageGenerationPermissionMessage())
			}
		})
	}
}

type mappedImagesAccountRepoStub struct {
	service.AccountRepository
	accounts []service.Account
}

func (r *mappedImagesAccountRepoStub) GetOpenAITurnAdmission(ctx context.Context, id int64) (*service.Account, *service.Account, error) {
	acc, err := r.GetByID(ctx, id)
	return acc, nil, err
}

func (r *mappedImagesAccountRepoStub) GetByID(_ context.Context, id int64) (*service.Account, error) {
	for i := range r.accounts {
		if r.accounts[i].ID == id {
			acc := r.accounts[i]
			return &acc, nil
		}
	}
	return nil, service.ErrNoAvailableAccounts
}

func (r *mappedImagesAccountRepoStub) ListByGroup(_ context.Context, _ int64) ([]service.Account, error) {
	return r.accounts, nil
}

func (r *mappedImagesAccountRepoStub) ListByPlatform(_ context.Context, _ string) ([]service.Account, error) {
	return r.accounts, nil
}

func (r *mappedImagesAccountRepoStub) ListSchedulableByGroupIDAndPlatform(_ context.Context, _ int64, _ string) ([]service.Account, error) {
	return r.accounts, nil
}

func (r *mappedImagesAccountRepoStub) ListSchedulableByPlatform(_ context.Context, _ string) ([]service.Account, error) {
	return r.accounts, nil
}

func (r *mappedImagesAccountRepoStub) ListModelAvailabilityCandidates(_ context.Context, _ *int64, _ []string, _ bool) ([]service.Account, error) {
	return r.accounts, nil
}

type mappedImagesUpstreamStub struct {
	service.HTTPUpstream
	calls    int
	lastReq  *http.Request
	lastBody []byte
	respBody string
}

func (u *mappedImagesUpstreamStub) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	u.calls++
	u.lastReq = req
	if req.Body != nil {
		u.lastBody, _ = io.ReadAll(req.Body)
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{
			"Content-Type": {"application/json; charset=utf-8"},
			"X-Request-Id": {"upstream-img-200"},
		},
		Body: io.NopCloser(strings.NewReader(u.respBody)),
	}, nil
}

type mappedImagesUsageRepoStub struct {
	service.UsageLogRepository
	logs []*service.UsageLog
}

func (r *mappedImagesUsageRepoStub) Create(_ context.Context, log *service.UsageLog) (bool, error) {
	r.logs = append(r.logs, log)
	return true, nil
}

func TestOpenAIGatewayHandlerImages_MappedModelSucceedsAndUnconfiguredReturns404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const upstreamResponse = `{"created":1796123750,"data":[{"url":"https://example.com/xxx.png"}],"task_id":122209,"requested_count":1,"delivered_count":1,"partial":false,"refunded":false}`

	groupID := int64(501)
	price1K := 0.06
	group := &service.Group{
		ID:                   groupID,
		Platform:             service.PlatformOpenAI,
		AllowImageGeneration: true,
		RateMultiplier:       1,
		ImagePrice1K:         &price1K,
	}
	account := service.Account{
		ID:          601,
		Platform:    service.PlatformOpenAI,
		Type:        service.AccountTypeAPIKey,
		Status:      service.StatusActive,
		Schedulable: true,
		Concurrency: 5,
		GroupIDs:    []int64{groupID},
		Credentials: map[string]any{
			"api_key":       "test-compat-key",
			"base_url":      "https://compat.example/v1",
			"model_mapping": map[string]any{"gpt-image-2.5-sunburst": "image-1"},
		},
	}

	newHandler := func() (*OpenAIGatewayHandler, *mappedImagesUpstreamStub, *mappedImagesUsageRepoStub) {
		cfg := &config.Config{RunMode: config.RunModeSimple}
		repo := &mappedImagesAccountRepoStub{accounts: []service.Account{account}}
		upstream := &mappedImagesUpstreamStub{respBody: upstreamResponse}
		usageRepo := &mappedImagesUsageRepoStub{}
		billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
		t.Cleanup(billingCache.Stop)
		gateway := service.NewOpenAIGatewayService(repo, nil, usageRepo, nil, nil, nil, nil, nil, cfg, nil, nil, service.NewBillingService(cfg, nil), nil, billingCache, upstream, &service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil)
		h := NewOpenAIGatewayHandler(gateway, service.NewConcurrencyService(nil), billingCache, service.NewAPIKeyService(nil, nil, nil, nil, nil, nil, cfg), nil, nil, nil, nil, cfg)
		return h, upstream, usageRepo
	}

	t.Run("configured_mapping_forwards_and_preserves_response", func(t *testing.T) {
		h, upstream, usageRepo := newHandler()
		body := []byte(`{"model":"gpt-image-2.5-sunburst","prompt":"a red cat","n":1,"size":"1024x1024","seed":42}`)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
			ID: 701, GroupID: &groupID, Group: group, User: &service.User{ID: 801},
		})
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 801})

		h.Images(c)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))
		require.Equal(t, upstreamResponse, rec.Body.String())
		require.Equal(t, 1, upstream.calls)
		require.Equal(t, "image-1", gjson.GetBytes(upstream.lastBody, "model").String())
		require.Equal(t, "a red cat", gjson.GetBytes(upstream.lastBody, "prompt").String())
		require.Equal(t, int64(42), gjson.GetBytes(upstream.lastBody, "seed").Int())
		require.Len(t, usageRepo.logs, 1)
		require.Equal(t, "gpt-image-2.5-sunburst", usageRepo.logs[0].RequestedModel)
		require.Equal(t, 1, usageRepo.logs[0].ImageCount)
		require.InDelta(t, 0.06, usageRepo.logs[0].ActualCost, 1e-9)
	})

	t.Run("unconfigured_model_rejected_with_404", func(t *testing.T) {
		h, upstream, usageRepo := newHandler()
		body := []byte(`{"model":"unconfigured-image-model","prompt":"a red cat","n":1,"size":"1024x1024"}`)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
			ID: 701, GroupID: &groupID, Group: group, User: &service.User{ID: 801},
		})
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 801})

		h.Images(c)

		require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
		require.Equal(t, "model_not_found", gjson.GetBytes(rec.Body.Bytes(), "error.type").String())
		require.Zero(t, upstream.calls)
		require.Empty(t, usageRepo.logs)
	})

	t.Run("empty_model_rejected_with_400", func(t *testing.T) {
		h, upstream, _ := newHandler()
		body := []byte(`{"model":"","prompt":"a red cat"}`)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
			ID: 701, GroupID: &groupID, Group: group, User: &service.User{ID: 801},
		})
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 801})

		h.Images(c)

		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		require.Zero(t, upstream.calls)
	})
}
