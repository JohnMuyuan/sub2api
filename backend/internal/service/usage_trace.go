package service

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagetrace"
	"github.com/google/uuid"
)

const (
	usageTraceQueueCap       = 512
	usageTraceRetentionDays  = 7
	usageTraceCleanupEvery   = 6 * time.Hour
	usageTraceAssetSubdir    = "traces"
)

type UsageTraceRepository interface {
	Save(ctx context.Context, rec *usagetrace.Record) error
	FindByUsageLogOrRequest(ctx context.Context, usageLogID int64, requestID string, apiKeyID int64) (*usagetrace.Record, error)
	PruneOlderThan(ctx context.Context, cutoff time.Time) ([]string, error)
}

type UsageTraceSummary struct {
	ID               int64     `json:"id"`
	RequestID        string    `json:"request_id"`
	UpstreamReqID    string    `json:"upstream_request_id,omitempty"`
	UserID           int64     `json:"user_id"`
	APIKeyID         int64     `json:"api_key_id"`
	AccountID        int64     `json:"account_id"`
	Model            string    `json:"model"`
	RequestedModel   string    `json:"requested_model,omitempty"`
	UpstreamModel    string    `json:"upstream_model,omitempty"`
	InboundEndpoint  string    `json:"inbound_endpoint,omitempty"`
	UpstreamEndpoint string    `json:"upstream_endpoint,omitempty"`
	UpstreamURL      string    `json:"upstream_url,omitempty"`
	HTTPMethod       string    `json:"http_method,omitempty"`
	UpstreamStatus   int       `json:"upstream_status,omitempty"`
	InputTokens      int       `json:"input_tokens"`
	OutputTokens     int       `json:"output_tokens"`
	ImageCount       int       `json:"image_count"`
	ImageSize        string    `json:"image_size,omitempty"`
	DurationMs       int       `json:"duration_ms"`
	TotalCost        float64   `json:"total_cost"`
	ActualCost       float64   `json:"actual_cost"`
	Stream           bool      `json:"stream"`
	CreatedAt        time.Time `json:"created_at"`
}

type UsageTraceDetail struct {
	Summary          UsageTraceSummary       `json:"summary"`
	HasTrace         bool                    `json:"has_trace"`
	Prompt           string                  `json:"prompt"`
	ResponseText     string                  `json:"response_text"`
	InboundPayload   json.RawMessage         `json:"inbound_payload"`
	UpstreamRequest  json.RawMessage         `json:"upstream_request"`
	UpstreamResponse json.RawMessage         `json:"upstream_response"`
	MediaAssets      []usagetrace.MediaAsset `json:"media_assets"`
}

type UsageTraceService struct {
	traceRepo  UsageTraceRepository
	usageRepo  UsageLogRepository
	studioRepo AdminImageStudioRepository
	studioSvc  *AdminImageStudioService
	cfg        *config.Config

	queue     chan *usagetrace.Record
	stopCh    chan struct{}
	stopOnce  sync.Once
}

func NewUsageTraceService(
	traceRepo UsageTraceRepository,
	usageRepo UsageLogRepository,
	studioRepo AdminImageStudioRepository,
	studioSvc *AdminImageStudioService,
	cfg *config.Config,
) *UsageTraceService {
	svc := &UsageTraceService{
		traceRepo:  traceRepo,
		usageRepo:  usageRepo,
		studioRepo: studioRepo,
		studioSvc:  studioSvc,
		cfg:        cfg,
		queue:      make(chan *usagetrace.Record, usageTraceQueueCap),
		stopCh:     make(chan struct{}),
	}
	if traceRepo != nil {
		usagetrace.SetRecorder(svc.Enqueue)
		go svc.runWorker()
		go svc.runCleanupLoop()
	}
	return svc
}

func (s *UsageTraceService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
}

func (s *UsageTraceService) Enqueue(rec *usagetrace.Record) {
	if s == nil || rec == nil || s.traceRepo == nil {
		return
	}
	select {
	case s.queue <- rec:
	default:
		// Never block gateway billing/request paths when trace queue is saturated.
	}
}

func (s *UsageTraceService) runWorker() {
	for {
		select {
		case <-s.stopCh:
			return
		case rec := <-s.queue:
			s.persistRecord(rec)
		}
	}
}

func (s *UsageTraceService) runCleanupLoop() {
	ticker := time.NewTicker(usageTraceCleanupEvery)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.pruneExpired()
		}
	}
}

func (s *UsageTraceService) persistRecord(rec *usagetrace.Record) {
	if rec == nil || s.traceRepo == nil {
		return
	}
	s.saveTransientMedia(rec)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.traceRepo.Save(ctx, rec); err != nil {
		logger.LegacyPrintf("service.usage_trace", "save trace failed: request_id=%s err=%v", rec.RequestID, err)
	}
}

func (s *UsageTraceService) saveTransientMedia(rec *usagetrace.Record) {
	if s.studioSvc == nil || len(rec.MediaAssets) == 0 {
		return
	}
	baseDir := s.studioSvc.studioBaseDir()
	subDir := filepath.Join(usageTraceAssetSubdir, time.Now().UTC().Format("2006-01"))
	fullDir := filepath.Join(baseDir, subDir)
	for i := range rec.MediaAssets {
		asset := &rec.MediaAssets[i]
		if len(asset.Data) == 0 || asset.LocalKey != "" {
			asset.Data = nil
			continue
		}
		if err := os.MkdirAll(fullDir, 0o755); err != nil {
			asset.Data = nil
			continue
		}
		mimeType := normalizeStudioImageMime(asset.MimeType, asset.Data)
		fileName := uuid.NewString() + studioExtForMime(mimeType)
		localKey := filepath.ToSlash(filepath.Join(subDir, fileName))
		fullPath := filepath.Join(fullDir, fileName)
		if err := os.WriteFile(fullPath, asset.Data, 0o600); err == nil {
			asset.MimeType = mimeType
			asset.SizeBytes = int64(len(asset.Data))
			asset.LocalKey = localKey
		}
		asset.Data = nil
	}
}

func (s *UsageTraceService) pruneExpired() {
	if s.traceRepo == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cutoff := time.Now().AddDate(0, 0, -usageTraceRetentionDays)
	keys, err := s.traceRepo.PruneOlderThan(ctx, cutoff)
	if err != nil {
		logger.LegacyPrintf("service.usage_trace", "prune failed: %v", err)
		return
	}
	if s.studioSvc == nil {
		return
	}
	for _, key := range keys {
		if !strings.HasPrefix(key, usageTraceAssetSubdir+"/") {
			continue
		}
		if fullPath, resolveErr := s.studioSvc.resolveSafeLocalPath(key); resolveErr == nil {
			_ = os.Remove(fullPath)
		}
		s.studioSvc.removeCachedThumbnails(key)
	}
}

func (s *UsageTraceService) GetTraceForUsageLog(ctx context.Context, usageLogID int64) (*UsageTraceDetail, error) {
	if s == nil || s.usageRepo == nil {
		return nil, ErrUsageLogNotFound
	}
	logEntry, err := s.usageRepo.GetByID(ctx, usageLogID)
	if err != nil {
		return nil, err
	}
	if logEntry == nil {
		return nil, ErrUsageLogNotFound
	}

	detail := &UsageTraceDetail{
		Summary:          buildUsageTraceSummary(logEntry),
		InboundPayload:   json.RawMessage("{}"),
		UpstreamRequest:  json.RawMessage("{}"),
		UpstreamResponse: json.RawMessage("{}"),
		MediaAssets:      []usagetrace.MediaAsset{},
	}

	var rec *usagetrace.Record
	if s.traceRepo != nil {
		rec, err = s.traceRepo.FindByUsageLogOrRequest(ctx, logEntry.ID, logEntry.RequestID, logEntry.APIKeyID)
		if err != nil {
			return nil, err
		}
	}

	if rec != nil {
		detail.HasTrace = true
		detail.Prompt = rec.Prompt
		detail.ResponseText = rec.ResponseText
		detail.InboundPayload = rec.InboundPayload
		detail.UpstreamRequest = rec.UpstreamRequest
		detail.UpstreamResponse = rec.UpstreamResponse
		detail.Summary.UpstreamURL = rec.UpstreamURL
		detail.Summary.HTTPMethod = rec.HTTPMethod
		detail.Summary.UpstreamStatus = rec.UpstreamStatus
		if detail.Summary.InboundEndpoint == "" {
			detail.Summary.InboundEndpoint = rec.InboundEndpoint
		}
		if detail.Summary.UpstreamModel == "" {
			detail.Summary.UpstreamModel = rec.UpstreamModel
		}
		detail.MediaAssets = s.signMediaAssets(rec.MediaAssets)
		return detail, nil
	}

	// Fallback for historical Image Studio turns recorded before usage_request_traces existed.
	if s.studioRepo != nil && strings.HasPrefix(logEntry.RequestID, "image-studio:") {
		if turnID, parseErr := strconv.ParseInt(strings.TrimPrefix(logEntry.RequestID, "image-studio:"), 10, 64); parseErr == nil && turnID > 0 {
			if turn, turnErr := s.studioRepo.GetTurn(ctx, turnID); turnErr == nil && turn != nil {
				detail.HasTrace = true
				detail.Prompt = turn.Prompt
				detail.ResponseText = turn.ResponseText
				if turn.UpstreamModel != "" && detail.Summary.UpstreamModel == "" {
					detail.Summary.UpstreamModel = turn.UpstreamModel
				}
				inPayload, _ := json.Marshal(map[string]any{
					"session_id":      turn.SessionID,
					"turn_id":         turn.ID,
					"prompt":          turn.Prompt,
					"model":           turn.Model,
					"route_mode":      turn.RouteMode,
					"aspect_ratio":    turn.AspectRatio,
					"image_size":      turn.ImageSize,
					"requested_count": turn.RequestedCount,
				})
				detail.InboundPayload = json.RawMessage(inPayload)
				media := make([]usagetrace.MediaAsset, 0, len(turn.ReferenceAssets)+len(turn.OutputAssets))
				for _, a := range turn.ReferenceAssets {
					media = append(media, usagetrace.MediaAsset{
						Role:      "reference",
						Label:     a.Label,
						MimeType:  a.MimeType,
						SizeBytes: a.SizeBytes,
						LocalKey:  a.LocalKey,
						RemoteURL: a.RemoteURL,
					})
				}
				for _, a := range turn.OutputAssets {
					media = append(media, usagetrace.MediaAsset{
						Role:      "output",
						Label:     a.Label,
						MimeType:  a.MimeType,
						SizeBytes: a.SizeBytes,
						LocalKey:  a.LocalKey,
						RemoteURL: a.RemoteURL,
					})
				}
				detail.MediaAssets = s.signMediaAssets(media)
			}
		}
	}

	return detail, nil
}

func (s *UsageTraceService) signMediaAssets(items []usagetrace.MediaAsset) []usagetrace.MediaAsset {
	if len(items) == 0 {
		return []usagetrace.MediaAsset{}
	}
	out := make([]usagetrace.MediaAsset, 0, len(items))
	for _, item := range items {
		item.Data = nil
		if item.LocalKey != "" && s.studioSvc != nil {
			item.URL = s.studioSvc.signAssetURL(item.LocalKey)
		} else if item.RemoteURL != "" {
			item.URL = item.RemoteURL
		}
		out = append(out, item)
	}
	return out
}

func buildUsageTraceSummary(logEntry *UsageLog) UsageTraceSummary {
	summary := UsageTraceSummary{
		ID:             logEntry.ID,
		RequestID:      logEntry.RequestID,
		UserID:         logEntry.UserID,
		APIKeyID:       logEntry.APIKeyID,
		AccountID:      logEntry.AccountID,
		Model:          logEntry.Model,
		RequestedModel: logEntry.RequestedModel,
		InputTokens:    logEntry.InputTokens,
		OutputTokens:   logEntry.OutputTokens,
		ImageCount:     logEntry.ImageCount,
		TotalCost:      logEntry.TotalCost,
		ActualCost:     logEntry.ActualCost,
		Stream:         logEntry.Stream,
		CreatedAt:      logEntry.CreatedAt,
	}
	if logEntry.UpstreamModel != nil {
		summary.UpstreamModel = *logEntry.UpstreamModel
	}
	if logEntry.UpstreamRequestID != nil {
		summary.UpstreamReqID = *logEntry.UpstreamRequestID
	}
	if logEntry.InboundEndpoint != nil {
		summary.InboundEndpoint = *logEntry.InboundEndpoint
	}
	if logEntry.UpstreamEndpoint != nil {
		summary.UpstreamEndpoint = *logEntry.UpstreamEndpoint
	}
	if logEntry.ImageSize != nil {
		summary.ImageSize = *logEntry.ImageSize
	}
	if logEntry.DurationMs != nil {
		summary.DurationMs = *logEntry.DurationMs
	}
	return summary
}
