package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagetrace"
	"github.com/stretchr/testify/require"
)

type stubUsageTraceRepo struct {
	saved      []*usagetrace.Record
	prunedKeys []string
}

func (r *stubUsageTraceRepo) Save(_ context.Context, rec *usagetrace.Record) error {
	cp := *rec
	cp.MediaAssets = append([]usagetrace.MediaAsset(nil), rec.MediaAssets...)
	r.saved = append(r.saved, &cp)
	return nil
}

func (r *stubUsageTraceRepo) FindByUsageLogOrRequest(_ context.Context, usageLogID int64, requestID string, _ int64) (*usagetrace.Record, error) {
	for i := len(r.saved) - 1; i >= 0; i-- {
		rec := r.saved[i]
		if (usageLogID > 0 && rec.UsageLogID == usageLogID) || (requestID != "" && rec.RequestID == requestID) {
			cp := *rec
			cp.MediaAssets = append([]usagetrace.MediaAsset(nil), rec.MediaAssets...)
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *stubUsageTraceRepo) PruneOlderThan(_ context.Context, _ time.Time) ([]string, error) {
	return append([]string(nil), r.prunedKeys...), nil
}

type stubTraceUsageLogRepo struct {
	UsageLogRepository
	logs map[int64]*UsageLog
}

func (r *stubTraceUsageLogRepo) GetByID(_ context.Context, id int64) (*UsageLog, error) {
	if l, ok := r.logs[id]; ok {
		cp := *l
		return &cp, nil
	}
	return nil, ErrUsageLogNotFound
}

func TestUsageTraceServicePersistSignAndStudioFallback(t *testing.T) {
	cfg := &config.Config{}
	cfg.Pricing.DataDir = t.TempDir()
	cfg.JWT.Secret = "trace-unit-secret"

	studioRepo := newStubStudioRepo()
	studioSvc := NewAdminImageStudioService(studioRepo, nil, nil, nil, nil, nil, nil, nil, nil, nil, cfg)

	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0xAA, 0xBB}
	sess, err := studioRepo.CreateSession(context.Background(), &ImageStudioSession{UserID: 1, Title: "hist"})
	require.NoError(t, err)
	savedAsset, err := studioSvc.saveAsset(context.Background(), "image/png", "#1", "", pngBytes)
	require.NoError(t, err)
	turn, err := studioRepo.CreateTurn(context.Background(), &ImageStudioTurn{
		SessionID:    sess.ID,
		UserID:       1,
		Prompt:       "历史工作站出图",
		Model:        "gpt-image-2.6-sunburst",
		UpstreamModel: "gpt-image-2.6-sunburst",
		Status:       imageStudioStatusSucceeded,
		OutputAssets: []ImageStudioAsset{savedAsset},
	})
	require.NoError(t, err)

	traceRepo := &stubUsageTraceRepo{}
	usageRepo := &stubTraceUsageLogRepo{
		logs: map[int64]*UsageLog{
			10: {ID: 10, RequestID: "req-gateway-10", APIKeyID: 5, Model: "gpt-image-2.6-sunburst", CreatedAt: time.Now()},
			11: {ID: 11, RequestID: "image-studio:1", APIKeyID: 5, Model: "gpt-image-2.6-sunburst", CreatedAt: time.Now()},
		},
	}
	require.Equal(t, int64(1), turn.ID)

	svc := NewUsageTraceService(traceRepo, usageRepo, studioRepo, studioSvc, cfg)
	defer svc.Stop()

	rec := &usagetrace.Record{
		UsageLogID:       10,
		RequestID:        "req-gateway-10",
		APIKeyID:         5,
		Model:            "gpt-image-2.6-sunburst",
		UpstreamStatus:   200,
		Prompt:           "户外机能外套",
		ResponseText:     "ok",
		InboundPayload:   json.RawMessage(`{"prompt":"户外机能外套"}`),
		UpstreamRequest:  json.RawMessage(`{"model":"gpt-image-2.6-sunburst"}`),
		UpstreamResponse: json.RawMessage(`{"data":[{"b64_json":"[base64 image/png omitted]"}]}`),
		MediaAssets: []usagetrace.MediaAsset{
			{Role: "output", MimeType: "image/png", Data: pngBytes},
		},
	}
	svc.persistRecord(rec)

	detail, err := svc.GetTraceForUsageLog(context.Background(), 10)
	require.NoError(t, err)
	require.True(t, detail.HasTrace)
	require.Equal(t, "户外机能外套", detail.Prompt)
	require.Len(t, detail.MediaAssets, 1)
	require.Contains(t, detail.MediaAssets[0].LocalKey, "traces/")
	require.Contains(t, detail.MediaAssets[0].URL, "/api/v1/image-studio-assets?")
	savedPath := filepath.Join(studioSvc.studioBaseDir(), filepath.FromSlash(detail.MediaAssets[0].LocalKey))
	require.FileExists(t, savedPath)

	// Historical Image Studio turn without trace row synthesizes trace seamlessly.
	histDetail, err := svc.GetTraceForUsageLog(context.Background(), 11)
	require.NoError(t, err)
	require.True(t, histDetail.HasTrace)
	require.Equal(t, "历史工作站出图", histDetail.Prompt)
	require.Len(t, histDetail.MediaAssets, 1)
	require.Contains(t, histDetail.MediaAssets[0].URL, "/api/v1/image-studio-assets?")

	// Retention pruning deletes trace media under traces/ but never touches studio assets.
	traceRepo.prunedKeys = []string{detail.MediaAssets[0].LocalKey, savedAsset.LocalKey}
	svc.pruneExpired()
	_, err = os.Stat(savedPath)
	require.ErrorIs(t, err, os.ErrNotExist)
	studioPath, err := studioSvc.resolveSafeLocalPath(savedAsset.LocalKey)
	require.NoError(t, err)
	require.FileExists(t, studioPath)
}

type stubDurableBillingForTrace struct {
	stagedUsage *UsageLog
}

func (s *stubDurableBillingForTrace) StageUsageBilling(_ context.Context, _ *UsageBillingCommand, usage *UsageLog) error {
	cp := *usage
	s.stagedUsage = &cp
	return nil
}

func (s *stubDurableBillingForTrace) ApplyStagedUsageBilling(_ context.Context, _ UsageBillingEventKey) (*UsageBillingRecovery, error) {
	return &UsageBillingRecovery{
		Event:   UsageBillingEvent{Version: 1, Usage: *s.stagedUsage},
		Result:  UsageBillingApplyResult{Applied: true},
		Settled: true,
	}, nil
}

func (s *stubDurableBillingForTrace) PendingUsageBilling(_ context.Context, _ int) ([]UsageBillingEventKey, error) {
	return nil, nil
}

func (s *stubDurableBillingForTrace) AcknowledgeUsageBillingCache(_ context.Context, _ UsageBillingEventKey) error {
	return nil
}

func TestApplyDurableUsageBillingRecordsGatewayTrace(t *testing.T) {
	cfg := &config.Config{}
	cfg.Pricing.DataDir = t.TempDir()
	cfg.JWT.Secret = "trace-durable-secret"

	traceRepo := &stubUsageTraceRepo{}
	usageRepo := &stubTraceUsageLogRepo{
		logs: map[int64]*UsageLog{
			42: {
				ID:        42,
				RequestID: "req-grok-chat-42",
				APIKeyID:  9,
				UserID:    3,
				AccountID: 15,
				Model:     "grok-4.5",
				CreatedAt: time.Now(),
			},
		},
	}
	svc := NewUsageTraceService(traceRepo, usageRepo, nil, nil, cfg)
	defer svc.Stop()

	recordedCh := make(chan *usagetrace.Record, 2)
	usagetrace.SetRecorder(func(rec *usagetrace.Record) {
		svc.persistRecord(rec)
		recordedCh <- rec
	})
	defer usagetrace.SetRecorder(nil)

	collector := usagetrace.NewCollector()
	inReq, err := http.NewRequest(http.MethodPost, "http://localhost/v1/chat/completions", strings.NewReader(`{"model":"grok-4.5","messages":[{"role":"user","content":"你好 Grok"}]}`))
	require.NoError(t, err)
	inReq.Header.Set("Content-Type", "application/json")
	collector.ObserveInboundHTTP(inReq)
	_, _ = io.ReadAll(inReq.Body)
	_ = inReq.Body.Close()

	upReq, err := http.NewRequest(http.MethodPost, "https://api.x.ai/v1/responses", strings.NewReader(`{"model":"grok-4.5","input":[{"role":"user","content":"你好 Grok"}]}`))
	require.NoError(t, err)
	upReq.Header.Set("Content-Type", "application/json")
	observeResp := collector.ObserveUpstreamRequest(upReq)
	_ = upReq.Body.Close()
	upResp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"你好！有什么我可以帮你的？"}]}]}`)),
	}
	observeResp(upResp, nil)
	_, _ = io.ReadAll(upResp.Body)
	_ = upResp.Body.Close()

	reqCtx := usagetrace.WithCollector(context.Background(), collector)
	upstreamModel := "grok-4.5"
	inboundEndpoint := "/v1/chat/completions"
	usage := &UsageLog{
		RequestID:       "req-grok-chat-42",
		APIKeyID:        9,
		UserID:          3,
		AccountID:       15,
		Model:           "grok-4.5",
		UpstreamModel:   &upstreamModel,
		InboundEndpoint: &inboundEndpoint,
		CreatedAt:       time.Now(),
	}
	cmd := &UsageBillingCommand{
		RequestID: "req-grok-chat-42",
		APIKeyID:  9,
		UserID:    3,
		AccountID: 15,
	}
	applied, err := applyDurableUsageBilling(reqCtx, &stubDurableBillingForTrace{}, cmd, usage, &postUsageBillingParams{
		SimpleModeKeyRateLimitOnly: true,
	}, &billingDeps{})
	require.NoError(t, err)
	require.True(t, applied)

	select {
	case rec := <-recordedCh:
		require.Equal(t, "你好 Grok", rec.Prompt)
		require.Equal(t, "你好！有什么我可以帮你的？", rec.ResponseText)
	case <-time.After(2 * time.Second):
		t.Fatal("expected durable usage billing to record trace")
	}

	detail, err := svc.GetTraceForUsageLog(context.Background(), 42)
	require.NoError(t, err)
	require.True(t, detail.HasTrace)
	require.Equal(t, "你好 Grok", detail.Prompt)
	require.Equal(t, "你好！有什么我可以帮你的？", detail.ResponseText)
	require.Contains(t, string(detail.InboundPayload), "你好 Grok")
	require.Contains(t, string(detail.UpstreamRequest), "你好 Grok")
	require.Equal(t, "https://api.x.ai/v1/responses", detail.Summary.UpstreamURL)
}

func TestUsageTraceServiceHistoricalVideoExtractionAndSignedProxy(t *testing.T) {
	cfg := &config.Config{}
	cfg.Pricing.DataDir = t.TempDir()
	cfg.JWT.Secret = "trace-video-proxy-secret"

	res := "720p"
	dur := 8
	inboundEP := "/v1/videos"
	traceRepo := &stubUsageTraceRepo{
		saved: []*usagetrace.Record{
			{
				UsageLogID:       77,
				RequestID:        "video:video_proxy_77",
				APIKeyID:         5,
				Model:            "sora-2",
				InboundEndpoint:  "/v1/videos",
				UpstreamURL:      "https://video-relay.example.com/v1/videos/task-77",
				HTTPMethod:       http.MethodGet,
				UpstreamStatus:   http.StatusOK,
				UpstreamResponse: json.RawMessage(`{"id":"task-77","status":"completed","video_url":"https://cdn.example.com/renders/clip-77.mp4?sig=ok"}`),
				// Simulate historical row stored before video MediaAsset extraction existed.
				MediaAssets: []usagetrace.MediaAsset{},
				CreatedAt:   time.Now(),
			},
			{
				UsageLogID:       78,
				RequestID:        "video:ssrf-78",
				APIKeyID:         5,
				Model:            "sora-2",
				InboundEndpoint:  "/v1/videos",
				UpstreamURL:      "https://video-relay.example.com/v1/videos/task-78",
				UpstreamResponse: json.RawMessage(`{"id":"task-78","status":"completed","video_url":"http://127.0.0.1:8080/internal.mp4"}`),
				MediaAssets:      []usagetrace.MediaAsset{},
				CreatedAt:        time.Now(),
			},
		},
	}
	usageRepo := &stubTraceUsageLogRepo{
		logs: map[int64]*UsageLog{
			77: {
				ID:                   77,
				RequestID:            "video:video_proxy_77",
				APIKeyID:             5,
				Model:                "sora-2",
				InboundEndpoint:      &inboundEP,
				VideoCount:           1,
				VideoResolution:      &res,
				VideoDurationSeconds: &dur,
				CreatedAt:            time.Now(),
			},
			78: {
				ID:              78,
				RequestID:       "video:ssrf-78",
				APIKeyID:        5,
				Model:           "sora-2",
				InboundEndpoint: &inboundEP,
				VideoCount:      1,
				CreatedAt:       time.Now(),
			},
		},
	}

	svc := NewUsageTraceService(traceRepo, usageRepo, nil, nil, cfg)
	defer svc.Stop()

	detail, err := svc.GetTraceForUsageLog(context.Background(), 77)
	require.NoError(t, err)
	require.True(t, detail.HasTrace)
	require.Equal(t, 1, detail.Summary.VideoCount)
	require.Equal(t, "720p", detail.Summary.VideoResolution)
	require.Equal(t, 8, detail.Summary.VideoDurationSeconds)
	require.Len(t, detail.MediaAssets, 1)

	asset := detail.MediaAssets[0]
	require.Equal(t, "video/mp4", asset.MimeType)
	require.Equal(t, "https://cdn.example.com/renders/clip-77.mp4?sig=ok", asset.URL)
	require.Contains(t, asset.ProxyURL, "/api/v1/usage-trace-media?")
	require.Contains(t, asset.DownloadURL, "download=1")

	parsedProxy, err := url.Parse(asset.ProxyURL)
	require.NoError(t, err)
	q := parsedProxy.Query()
	exp, err := strconv.ParseInt(q.Get("exp"), 10, 64)
	require.NoError(t, err)

	remoteURL, mimeType, filename, err := svc.ResolveTraceMediaProxy(context.Background(), 77, 0, exp, q.Get("sig"))
	require.NoError(t, err)
	require.Equal(t, "https://cdn.example.com/renders/clip-77.mp4?sig=ok", remoteURL)
	require.Equal(t, "video/mp4", mimeType)
	require.Equal(t, "clip-77.mp4", filename)

	// Tampered signature and expired token must be rejected.
	_, _, _, err = svc.ResolveTraceMediaProxy(context.Background(), 77, 0, exp, "0000")
	require.ErrorIs(t, err, ErrImageStudioAssetForbidden)
	_, _, _, err = svc.ResolveTraceMediaProxy(context.Background(), 77, 0, time.Now().Add(-time.Minute).Unix(), q.Get("sig"))
	require.ErrorIs(t, err, ErrImageStudioAssetForbidden)

	// Private/loopback remote URLs must be blocked by SSRF check even with a valid signature.
	ssrfDetail, err := svc.GetTraceForUsageLog(context.Background(), 78)
	require.NoError(t, err)
	require.Len(t, ssrfDetail.MediaAssets, 1)
	ssrfParsed, err := url.Parse(ssrfDetail.MediaAssets[0].ProxyURL)
	require.NoError(t, err)
	ssrfExp, _ := strconv.ParseInt(ssrfParsed.Query().Get("exp"), 10, 64)
	_, _, _, err = svc.ResolveTraceMediaProxy(context.Background(), 78, 0, ssrfExp, ssrfParsed.Query().Get("sig"))
	require.ErrorIs(t, err, ErrImageStudioAssetForbidden)
}
