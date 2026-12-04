package service

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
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
