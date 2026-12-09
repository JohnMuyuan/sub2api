package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagetrace"
	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
	"github.com/google/uuid"
)

const (
	usageTraceQueueCap       = 512
	usageTraceMaxQueuedBytes = 64 << 20 // 64 MiB cap across queued collectors/records
	usageTraceRetentionDays  = 7
	usageTraceCleanupEvery   = 6 * time.Hour
	usageTraceStartupPrune   = 30 * time.Second
	usageTraceAssetSubdir    = "traces"
)

type usageTraceQueueItem struct {
	collector *usagetrace.Collector
	meta      usagetrace.UsageLogMeta
	rec       *usagetrace.Record
	estBytes  int64
}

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
	InputTokens          int       `json:"input_tokens"`
	OutputTokens         int       `json:"output_tokens"`
	ImageCount           int       `json:"image_count"`
	ImageSize            string    `json:"image_size,omitempty"`
	VideoCount           int       `json:"video_count"`
	VideoResolution      string    `json:"video_resolution,omitempty"`
	VideoDurationSeconds int       `json:"video_duration_seconds,omitempty"`
	DurationMs           int       `json:"duration_ms"`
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

	queue           chan usageTraceQueueItem
	queuedBytes     atomic.Int64
	stopCh          chan struct{}
	stopOnce        sync.Once
	secretMu        sync.Mutex
	ephemeralSecret []byte
	mediaHTTPClient *http.Client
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
		queue:      make(chan usageTraceQueueItem, usageTraceQueueCap),
		stopCh:     make(chan struct{}),
	}
	if traceRepo != nil {
		usagetrace.SetAsyncRecorder(svc.EnqueueCollector)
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
	s.enqueueItem(usageTraceQueueItem{rec: rec, estBytes: rec.EstimatedBytes()})
}

func (s *UsageTraceService) EnqueueCollector(collector *usagetrace.Collector, meta usagetrace.UsageLogMeta) {
	if s == nil || collector == nil || s.traceRepo == nil {
		return
	}
	s.enqueueItem(usageTraceQueueItem{collector: collector, meta: meta, estBytes: collector.EstimatedBytes()})
}

func (s *UsageTraceService) enqueueItem(item usageTraceQueueItem) {
	if item.estBytes < 0 {
		item.estBytes = 0
	}
	if s.queuedBytes.Add(item.estBytes) > usageTraceMaxQueuedBytes {
		s.queuedBytes.Add(-item.estBytes)
		return
	}
	select {
	case <-s.stopCh:
		s.queuedBytes.Add(-item.estBytes)
	case s.queue <- item:
	default:
		s.queuedBytes.Add(-item.estBytes)
		// Never block gateway billing/request paths when trace queue is saturated.
	}
}

func (s *UsageTraceService) processQueueItem(item usageTraceQueueItem) {
	s.queuedBytes.Add(-item.estBytes)
	rec := item.rec
	if rec == nil && item.collector != nil {
		rec = item.collector.BuildRecord(item.meta)
	}
	s.persistRecord(rec)
}

func (s *UsageTraceService) runWorker() {
	for {
		select {
		case <-s.stopCh:
			for {
				select {
				case item := <-s.queue:
					s.processQueueItem(item)
				default:
					return
				}
			}
		case item := <-s.queue:
			s.processQueueItem(item)
		}
	}
}

func (s *UsageTraceService) runCleanupLoop() {
	startupTimer := time.NewTimer(usageTraceStartupPrune)
	ticker := time.NewTicker(usageTraceCleanupEvery)
	defer startupTimer.Stop()
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-startupTimer.C:
			s.pruneExpired()
		case <-ticker.C:
			s.pruneExpired()
		}
	}
}

func (s *UsageTraceService) persistRecord(rec *usagetrace.Record) {
	if rec == nil || s.traceRepo == nil {
		return
	}
	writtenPaths := s.saveTransientMedia(rec)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.traceRepo.Save(ctx, rec); err != nil {
		for _, fullPath := range writtenPaths {
			_ = os.Remove(fullPath)
		}
		logger.LegacyPrintf("service.usage_trace", "save trace failed: request_id=%s err=%v", rec.RequestID, err)
	}
}

func (s *UsageTraceService) saveTransientMedia(rec *usagetrace.Record) []string {
	if s.studioSvc == nil || len(rec.MediaAssets) == 0 {
		return nil
	}
	baseDir := s.studioSvc.studioBaseDir()
	subDir := filepath.Join(usageTraceAssetSubdir, time.Now().UTC().Format("2006-01"))
	fullDir := filepath.Join(baseDir, subDir)
	kept := make([]usagetrace.MediaAsset, 0, len(rec.MediaAssets))
	var writtenPaths []string
	for _, asset := range rec.MediaAssets {
		if len(asset.Data) == 0 || asset.LocalKey != "" {
			asset.Data = nil
			if asset.LocalKey != "" || asset.RemoteURL != "" {
				kept = append(kept, asset)
			}
			continue
		}
		if err := os.MkdirAll(fullDir, 0o755); err != nil {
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
			asset.Data = nil
			kept = append(kept, asset)
			writtenPaths = append(writtenPaths, fullPath)
		}
	}
	rec.MediaAssets = kept
	return writtenPaths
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
		assets := append([]usagetrace.MediaAsset(nil), rec.MediaAssets...)
		if len(rec.UpstreamResponse) > 0 || strings.TrimSpace(rec.ResponseText) != "" {
			var upRespObj any
			if len(rec.UpstreamResponse) > 0 {
				_ = json.Unmarshal(rec.UpstreamResponse, &upRespObj)
			}
			assets = usagetrace.ExtractRemoteMediaAssets(
				detail.Summary.InboundEndpoint,
				detail.Summary.UpstreamURL,
				upRespObj,
				detail.ResponseText,
				assets,
			)
		}
		detail.MediaAssets = s.signMediaAssets(logEntry.ID, assets)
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
				detail.MediaAssets = s.signMediaAssets(logEntry.ID, media)
			}
		}
	}

	return detail, nil
}

func (s *UsageTraceService) signMediaAssets(usageLogID int64, items []usagetrace.MediaAsset) []usagetrace.MediaAsset {
	if len(items) == 0 {
		return []usagetrace.MediaAsset{}
	}
	out := make([]usagetrace.MediaAsset, 0, len(items))
	for idx, item := range items {
		item.Data = nil
		if item.LocalKey != "" && s.studioSvc != nil {
			item.URL = s.studioSvc.signAssetURL(item.LocalKey)
			if item.URL != "" {
				item.DownloadURL = item.URL + "&download=1"
			}
		} else if item.RemoteURL != "" {
			item.URL = item.RemoteURL
			if usageLogID > 0 {
				item.ProxyURL = s.signTraceMediaURL(usageLogID, idx, item.RemoteURL, false)
				item.DownloadURL = s.signTraceMediaURL(usageLogID, idx, item.RemoteURL, true)
			}
		}
		out = append(out, item)
	}
	return out
}

func (s *UsageTraceService) traceSigningSecret() []byte {
	if s.cfg != nil && strings.TrimSpace(s.cfg.JWT.Secret) != "" {
		mac := hmac.New(sha256.New, []byte(strings.TrimSpace(s.cfg.JWT.Secret)))
		_, _ = mac.Write([]byte("usage-trace-media-v1"))
		return mac.Sum(nil)
	}
	s.secretMu.Lock()
	defer s.secretMu.Unlock()
	if len(s.ephemeralSecret) == 0 {
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		s.ephemeralSecret = buf
	}
	return s.ephemeralSecret
}

func traceMediaMAC(secret []byte, usageLogID int64, idx int, remoteURL string, exp int64) []byte {
	urlHash := sha256.Sum256([]byte(strings.TrimSpace(remoteURL)))
	mac := hmac.New(sha256.New, secret)
	_, _ = fmt.Fprintf(mac, "trace-media|%d|%d|%s|%d", usageLogID, idx, hex.EncodeToString(urlHash[:]), exp)
	return mac.Sum(nil)
}

func (s *UsageTraceService) signTraceMediaURL(usageLogID int64, idx int, remoteURL string, download bool) string {
	remoteURL = strings.TrimSpace(remoteURL)
	if usageLogID <= 0 || idx < 0 || remoteURL == "" {
		return ""
	}
	exp := time.Now().UTC().Truncate(imageStudioAssetURLBucket).Add(imageStudioAssetURLTTL + imageStudioAssetURLBucket).Unix()
	sig := hex.EncodeToString(traceMediaMAC(s.traceSigningSecret(), usageLogID, idx, remoteURL, exp))
	q := url.Values{}
	q.Set("usage_id", strconv.FormatInt(usageLogID, 10))
	q.Set("idx", strconv.Itoa(idx))
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", sig)
	if download {
		q.Set("download", "1")
	}
	return "/api/v1/usage-trace-media?" + q.Encode()
}

// ResolveTraceMediaProxy verifies a signed trace media URL and returns the DB-backed remote URL.
func (s *UsageTraceService) ResolveTraceMediaProxy(ctx context.Context, usageLogID int64, idx int, exp int64, sig string) (string, string, string, error) {
	if s == nil || usageLogID <= 0 || idx < 0 || exp < time.Now().Unix() || strings.TrimSpace(sig) == "" {
		return "", "", "", ErrImageStudioAssetForbidden
	}
	provided, err := hex.DecodeString(strings.TrimSpace(sig))
	if err != nil {
		return "", "", "", ErrImageStudioAssetForbidden
	}
	detail, err := s.GetTraceForUsageLog(ctx, usageLogID)
	if err != nil {
		return "", "", "", err
	}
	if detail == nil || idx >= len(detail.MediaAssets) {
		return "", "", "", ErrImageStudioAssetNotFound
	}
	asset := detail.MediaAssets[idx]
	remoteURL := strings.TrimSpace(asset.RemoteURL)
	if remoteURL == "" {
		return "", "", "", ErrImageStudioAssetNotFound
	}
	expected := traceMediaMAC(s.traceSigningSecret(), usageLogID, idx, remoteURL, exp)
	if !hmac.Equal(expected, provided) {
		return "", "", "", ErrImageStudioAssetForbidden
	}
	if err := validateTraceProxyRemoteURL(remoteURL); err != nil {
		return "", "", "", ErrImageStudioAssetForbidden
	}
	mimeType := strings.TrimSpace(asset.MimeType)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	filename := sanitizeTraceDownloadFilename(asset.Label, usageLogID, idx, mimeType)
	return remoteURL, mimeType, filename, nil
}

// TraceMediaHTTPClient returns a shared SSRF-hardened HTTP client for proxying remote trace media.
func (s *UsageTraceService) TraceMediaHTTPClient() *http.Client {
	s.secretMu.Lock()
	defer s.secretMu.Unlock()
	if s.mediaHTTPClient != nil {
		return s.mediaHTTPClient
	}
	s.mediaHTTPClient = newSSRFProtectedMediaHTTPClient()
	return s.mediaHTTPClient
}

func validateTraceProxyRemoteURL(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errors.New("empty remote url")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.User != nil {
		return errors.New("invalid remote url")
	}
	if _, err := urlvalidator.ValidateHTTPURL(trimmed, true, urlvalidator.ValidationOptions{AllowPrivate: false}); err != nil {
		return err
	}
	return nil
}

func isDisallowedProxyIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	// Block RFC 6598 Carrier-Grade NAT (100.64.0.0/10) and metadata ranges.
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
			return true
		}
		if ip4[0] == 0 {
			return true
		}
	}
	return false
}

func newSSRFProtectedMediaHTTPClient() *http.Client {
	dialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	transport := &http.Transport{
		Proxy:                 nil,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			if urlvalidator.IsBlockedHost(host) {
				return nil, fmt.Errorf("blocked media host: %s", host)
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil || len(ips) == 0 {
				return nil, fmt.Errorf("resolve media host %s: %w", host, err)
			}
			for _, ipAddr := range ips {
				if isDisallowedProxyIP(ipAddr.IP) {
					return nil, fmt.Errorf("disallowed media ip: %s", ipAddr.IP.String())
				}
			}
			var lastErr error
			for _, ipAddr := range ips {
				conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(ipAddr.IP.String(), port))
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			return nil, lastErr
		},
	}
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if req.URL == nil || validateTraceProxyRemoteURL(req.URL.String()) != nil {
				return errors.New("blocked redirect target")
			}
			return nil
		},
	}
}

func sanitizeTraceDownloadFilename(label string, usageLogID int64, idx int, mimeType string) string {
	ext := traceExtForMime(mimeType)
	clean := strings.TrimSpace(filepath.Base(label))
	if clean != "" && clean != "." && clean != "/" && !strings.HasPrefix(clean, "#") && !strings.ContainsAny(clean, "\"\\\r\n/") && len(clean) <= 64 {
		if strings.Contains(clean, ".") {
			return clean
		}
		return clean + ext
	}
	prefix := "media"
	if strings.HasPrefix(strings.ToLower(mimeType), "video/") {
		prefix = "video"
	} else if strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		prefix = "image"
	}
	return fmt.Sprintf("%s-%d-%d%s", prefix, usageLogID, idx+1, ext)
}

func traceExtForMime(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	case "video/quicktime":
		return ".mov"
	case "video/x-m4v":
		return ".m4v"
	case "video/ogg":
		return ".ogv"
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ".bin"
	}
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
		VideoCount:     logEntry.VideoCount,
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
	if logEntry.VideoResolution != nil {
		summary.VideoResolution = *logEntry.VideoResolution
	}
	if logEntry.VideoDurationSeconds != nil {
		summary.VideoDurationSeconds = *logEntry.VideoDurationSeconds
	}
	if logEntry.DurationMs != nil {
		summary.DurationMs = *logEntry.DurationMs
	}
	return summary
}
