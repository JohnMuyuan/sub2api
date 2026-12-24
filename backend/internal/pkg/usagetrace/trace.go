package usagetrace

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/tidwall/gjson"
)

const (
	maxJSONCaptureBytes      = 256 << 10 // 256 KB for regular text/JSON bodies
	maxImageJSONCaptureBytes = 24 << 20  // 24 MB for image-bearing JSON/multipart bodies
	maxMediaAssetBytes       = 12 << 20  // 12 MB per captured media image
	maxMediaAssetsPerRole    = 4
	maxMultipartParts        = 64
	maxStringFieldRunes      = 12000
	maxSSETextBytes          = 32 << 10
	sseLineBufShrinkCap      = 256 << 10
)

var (
	rawBearerSecretRE = regexp.MustCompile(`(?i)\b(bearer\s+)[a-z0-9._\-+/=]{8,}`)
	rawAPIKeyPrefixRE = regexp.MustCompile(`\b(sk-[a-zA-Z0-9_\-]{12,})`)
	rawJSONSecretRE   = regexp.MustCompile(`(?i)("(?:authorization|proxy-authorization|api[_-]?key|x-api-key|x-goog-api-key|x-auth-token|access_token|refresh_token|id_token|session_token|client_secret|private_key|password|passwd|secret|cookie|set-cookie)"\s*:\s*")([^"]*)(")`)
	htmlVideoSrcRE    = regexp.MustCompile(`(?i)<(?:video|source)\b[^>]*\bsrc\s*=\s*["'](https?://[^"'\s<>]+)["']`)
	httpURLRE         = regexp.MustCompile(`https?://[A-Za-z0-9\-._~:/?#\[\]@!$&'()*+,;=%]+`)
)

type contextKey struct{}

// MediaAsset describes a reference or generated image/video linked to a request trace.
type MediaAsset struct {
	Role        string `json:"role"` // "reference" or "output"
	Label       string `json:"label,omitempty"`
	MimeType    string `json:"mime_type"`
	SizeBytes   int64  `json:"size_bytes"`
	LocalKey    string `json:"local_key,omitempty"`
	RemoteURL   string `json:"remote_url,omitempty"`
	URL         string `json:"url,omitempty"`
	ProxyURL    string `json:"proxy_url,omitempty"`
	DownloadURL string `json:"download_url,omitempty"`
	Data        []byte `json:"-"`
}

// UsageLogMeta carries the immutable identifiers copied when a usage_log row is persisted.
type UsageLogMeta struct {
	UsageLogID      int64
	RequestID       string
	APIKeyID        int64
	UserID          int64
	AccountID       int64
	Model           string
	UpstreamModel   string
	InboundEndpoint string
	CreatedAt       time.Time
}

// Record is the finalized, sanitized payload snapshot ready for storage.
type Record struct {
	UsageLogID       int64           `json:"usage_log_id,omitempty"`
	RequestID        string          `json:"request_id"`
	APIKeyID         int64           `json:"api_key_id"`
	UserID           int64           `json:"user_id"`
	AccountID        int64           `json:"account_id"`
	Model            string          `json:"model"`
	UpstreamModel    string          `json:"upstream_model"`
	InboundEndpoint  string          `json:"inbound_endpoint"`
	UpstreamURL      string          `json:"upstream_url"`
	HTTPMethod       string          `json:"http_method"`
	UpstreamStatus   int             `json:"upstream_status"`
	Prompt           string          `json:"prompt"`
	ResponseText     string          `json:"response_text"`
	InboundPayload   json.RawMessage `json:"inbound_payload"`
	UpstreamRequest  json.RawMessage `json:"upstream_request"`
	UpstreamResponse json.RawMessage `json:"upstream_response"`
	MediaAssets      []MediaAsset    `json:"media_assets"`
	CreatedAt        time.Time       `json:"created_at"`
}

type recorderHolder struct {
	fn func(*Record)
}

type asyncRecorderHolder struct {
	fn func(*Collector, UsageLogMeta)
}

var (
	globalRecorder      atomic.Value
	globalAsyncRecorder atomic.Value
)

// SetRecorder installs a synchronous trace sink (used by tests or direct consumers).
func SetRecorder(fn func(*Record)) {
	globalRecorder.Store(recorderHolder{fn: fn})
}

// SetAsyncRecorder installs the process-wide async sink that runs BuildRecord off the request goroutine.
func SetAsyncRecorder(fn func(*Collector, UsageLogMeta)) {
	globalAsyncRecorder.Store(asyncRecorderHolder{fn: fn})
}

// RecordUsageLog hands the context's Collector (if present) to the registered recorder
// without blocking the caller.
func RecordUsageLog(ctx context.Context, meta UsageLogMeta) {
	c := FromContext(ctx)
	if c == nil {
		return
	}
	if holder, _ := globalRecorder.Load().(recorderHolder); holder.fn != nil {
		rec := c.BuildRecord(meta)
		if rec == nil {
			return
		}
		holder.fn(rec)
		return
	}
	if asyncHolder, _ := globalAsyncRecorder.Load().(asyncRecorderHolder); asyncHolder.fn != nil {
		asyncHolder.fn(c, meta)
	}
}

// EstimatedBytes returns an upper-bound estimate of raw bytes currently buffered on the collector.
func (c *Collector) EstimatedBytes() int64 {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	total := int64(len(c.inboundDecoded))
	if c.inboundBuf != nil {
		total += int64(c.inboundBuf.Len())
	}
	if c.upstreamReqBuf != nil {
		total += int64(c.upstreamReqBuf.Len())
	}
	if c.upstreamRespBuf != nil {
		total += int64(c.upstreamRespBuf.Len())
	}
	for _, m := range c.presetMedia {
		total += int64(len(m.Data))
	}
	if c.upstreamSSE != nil {
		total += c.upstreamSSE.EstimatedBytes()
	}
	return total
}

// EstimatedBytes returns an estimate of heap bytes retained by a finalized record.
func (r *Record) EstimatedBytes() int64 {
	if r == nil {
		return 0
	}
	total := int64(len(r.InboundPayload) + len(r.UpstreamRequest) + len(r.UpstreamResponse) + len(r.Prompt) + len(r.ResponseText))
	for _, m := range r.MediaAssets {
		total += int64(len(m.Data))
	}
	return total
}

// WithCollector attaches a trace Collector to ctx.
func WithCollector(ctx context.Context, c *Collector) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if c == nil {
		return ctx
	}
	return context.WithValue(ctx, contextKey{}, c)
}

// FromContext retrieves the active trace Collector from ctx, or nil.
func FromContext(ctx context.Context) *Collector {
	if ctx == nil {
		return nil
	}
	c, _ := ctx.Value(contextKey{}).(*Collector)
	return c
}

// Collector accumulates inbound and upstream request/response snapshots for one request.
type Collector struct {
	mu sync.Mutex

	method                  string
	inboundEndpoint         string
	inboundCT               string
	inboundBuf              *boundedCaptureBuf
	inboundDecoded          []byte
	inboundDecodedTruncated bool
	inboundDecodedSet       bool
	inboundStructured       any
	presetPrompt            string
	presetRespText          string
	presetMedia             []MediaAsset

	attemptCount    int
	upstreamURL     string
	upstreamMethod  string
	upstreamReqCT   string
	upstreamReqBuf  *boundedCaptureBuf
	upstreamStatus  int
	upstreamRespCT  string
	upstreamRespHdr map[string]string
	upstreamRespBuf *boundedCaptureBuf
	upstreamSSE     *sseAccumulator
	upstreamErr     string
	recorded        bool
}

// NewCollector allocates an empty per-request trace Collector.
func NewCollector() *Collector {
	return &Collector{}
}

// ObserveInboundHTTP wraps req.Body with a pass-through bounded capture reader.
func (c *Collector) ObserveInboundHTTP(req *http.Request) {
	if c == nil || req == nil {
		return
	}
	ct := strings.TrimSpace(req.Header.Get("Content-Type"))
	limit := captureLimitForInbound(req.URL.Path, ct)

	c.mu.Lock()
	c.method = req.Method
	if req.URL != nil {
		c.inboundEndpoint = req.URL.Path
	}
	c.inboundCT = ct
	if req.Body != nil && req.Method != http.MethodGet && req.Method != http.MethodHead && !strings.EqualFold(req.Header.Get("Upgrade"), "websocket") {
		// Preserve zero-copy *httputil.PrereadBody fast path without wrapping req.Body.
		if preread, ok := req.Body.(interface{ Bytes() []byte }); ok {
			raw := preread.Bytes()
			c.mu.Unlock()
			c.ObserveDecodedInbound(raw, ct)
			return
		}
		buf := newBoundedCaptureBuf(limit)
		c.inboundBuf = buf
		req.Body = &teeReadCloser{rc: req.Body, buf: buf}
	}
	c.mu.Unlock()
}

// ObserveDecodedInbound records the first decompressed client request body (e.g. from
// httputil.ReadRequestBodyWithPrealloc) so gzip/zstd-encoded inbound payloads are stored
// as readable JSON instead of raw compressed bytes. Subsequent middleware rewrites are ignored.
func (c *Collector) ObserveDecodedInbound(data []byte, contentType string) {
	if c == nil || len(data) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.inboundDecodedSet {
		return
	}
	if ct := strings.TrimSpace(contentType); ct != "" {
		c.inboundCT = ct
	}
	limit := captureLimitForInbound(c.inboundEndpoint, c.inboundCT)
	truncated := false
	captured := data
	if len(captured) > limit {
		captured = captured[:limit]
		truncated = true
	}
	c.inboundDecoded = append([]byte(nil), captured...)
	c.inboundDecodedTruncated = truncated
	c.inboundDecodedSet = true
	c.inboundBuf = nil
}

// SetInboundStructured records a structured inbound payload directly (e.g. Admin Image Studio).
func (c *Collector) SetInboundStructured(method, endpoint string, payload map[string]any, prompt string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.method = method
	c.inboundEndpoint = endpoint
	c.inboundStructured = payload
	if strings.TrimSpace(prompt) != "" {
		c.presetPrompt = strings.TrimSpace(prompt)
	}
	c.mu.Unlock()
}

// SetStudioOutcome attaches already-persisted media assets and response text from Image Studio.
func (c *Collector) SetStudioOutcome(responseText string, refs, outputs []MediaAsset) {
	if c == nil {
		return
	}
	c.mu.Lock()
	if strings.TrimSpace(responseText) != "" {
		c.presetRespText = strings.TrimSpace(responseText)
	}
	media := make([]MediaAsset, 0, len(refs)+len(outputs))
	for _, r := range refs {
		r.Role = "reference"
		media = append(media, r)
	}
	for _, o := range outputs {
		o.Role = "output"
		media = append(media, o)
	}
	c.presetMedia = media
	c.mu.Unlock()
}

// SetPresetPrompt sets a fallback prompt when the billed HTTP request itself carries no body
// (for example, async video completion polling).
func (c *Collector) SetPresetPrompt(prompt string) {
	if c == nil {
		return
	}
	trimmed := strings.TrimSpace(prompt)
	if trimmed == "" {
		return
	}
	c.mu.Lock()
	if c.presetPrompt == "" {
		c.presetPrompt = trimmed
	}
	c.mu.Unlock()
}

// AddPresetMedia appends pre-resolved media assets (e.g. async video create-time reference URLs).
func (c *Collector) AddPresetMedia(items ...MediaAsset) {
	if c == nil || len(items) == 0 {
		return
	}
	c.mu.Lock()
	c.presetMedia = append(c.presetMedia, items...)
	c.mu.Unlock()
}

// ObserveUpstreamRequest wraps req.Body and returns a callback to attach to the decompressed response.
func (c *Collector) ObserveUpstreamRequest(req *http.Request) func(*http.Response, error) {
	if c == nil || req == nil {
		return func(*http.Response, error) {}
	}
	rawURL := ""
	if req.URL != nil {
		rawURL = SanitizeURL(req.URL.String())
	}
	ct := strings.TrimSpace(req.Header.Get("Content-Type"))
	limit := captureLimitForInbound(rawURL, ct)

	var reqBuf *boundedCaptureBuf
	if req.Body != nil {
		reqBuf = newBoundedCaptureBuf(limit)
		capturedFromGetBody := false
		if req.GetBody != nil {
			if src, err := req.GetBody(); err == nil && src != nil {
				data, readErr := io.ReadAll(io.LimitReader(src, int64(limit)+1))
				_ = src.Close()
				if readErr == nil {
					reqBuf.Write(data)
					capturedFromGetBody = true
				}
			}
		}
		if !capturedFromGetBody {
			req.Body = &teeReadCloser{rc: req.Body, buf: reqBuf}
		}
	}

	c.mu.Lock()
	c.attemptCount++
	attempt := c.attemptCount
	c.upstreamURL = rawURL
	c.upstreamMethod = req.Method
	c.upstreamReqCT = ct
	c.upstreamReqBuf = reqBuf
	c.upstreamStatus = 0
	c.upstreamRespCT = ""
	c.upstreamRespHdr = nil
	c.upstreamRespBuf = nil
	c.upstreamSSE = nil
	c.upstreamErr = ""
	c.mu.Unlock()

	return func(resp *http.Response, err error) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.attemptCount != attempt {
			return
		}
		if err != nil {
			c.upstreamErr = err.Error()
		}
		if resp == nil {
			return
		}
		c.upstreamStatus = resp.StatusCode
		respCT := strings.TrimSpace(resp.Header.Get("Content-Type"))
		c.upstreamRespCT = respCT
		c.upstreamRespHdr = pickSafeHeaders(resp.Header, resp.StatusCode)
		if resp.Body == nil {
			return
		}
		if strings.Contains(strings.ToLower(respCT), "text/event-stream") {
			acc := newSSEAccumulator()
			c.upstreamSSE = acc
			resp.Body = &sseTeeReadCloser{rc: resp.Body, acc: acc}
			return
		}
		respLimit := captureLimitForResponse(c.inboundEndpoint, c.upstreamURL, respCT)
		buf := newBoundedCaptureBuf(respLimit)
		c.upstreamRespBuf = buf
		resp.Body = &teeReadCloser{rc: resp.Body, buf: buf}
	}
}

// BuildRecord builds a sanitized, storage-ready Record. Subsequent calls return nil to prevent duplicates.
func (c *Collector) BuildRecord(meta UsageLogMeta) *Record {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	if c.recorded {
		c.mu.Unlock()
		return nil
	}
	c.recorded = true

	method := c.method
	if method == "" {
		method = c.upstreamMethod
	}
	inboundEndpoint := strings.TrimSpace(meta.InboundEndpoint)
	if inboundEndpoint == "" {
		inboundEndpoint = c.inboundEndpoint
	}
	inboundCT := c.inboundCT
	var inboundRaw []byte
	var inboundTruncated bool
	if c.inboundDecodedSet {
		inboundRaw = c.inboundDecoded
		inboundTruncated = c.inboundDecodedTruncated
		c.inboundDecoded = nil
	} else if c.inboundBuf != nil {
		inboundRaw, inboundTruncated = c.inboundBuf.snapshotAndReset()
	}
	inboundStructured := c.inboundStructured
	presetPrompt := c.presetPrompt
	presetRespText := c.presetRespText
	presetMedia := append([]MediaAsset(nil), c.presetMedia...)

	upstreamURL := c.upstreamURL
	upstreamReqCT := c.upstreamReqCT
	var upstreamReqRaw []byte
	var upstreamReqTruncated bool
	if c.upstreamReqBuf != nil {
		upstreamReqRaw, upstreamReqTruncated = c.upstreamReqBuf.snapshotAndReset()
	}
	upstreamStatus := c.upstreamStatus
	upstreamRespCT := c.upstreamRespCT
	upstreamRespHdr := c.upstreamRespHdr
	var upstreamRespRaw []byte
	var upstreamRespTruncated bool
	if c.upstreamRespBuf != nil {
		upstreamRespRaw, upstreamRespTruncated = c.upstreamRespBuf.snapshotAndReset()
	}
	sse := c.upstreamSSE
	upstreamErr := c.upstreamErr
	attemptCount := c.attemptCount
	c.mu.Unlock()

	var media []MediaAsset
	hasPresetRefs := false
	hasPresetOutputs := false
	for _, m := range presetMedia {
		if m.Role == "reference" {
			hasPresetRefs = true
		}
		if m.Role == "output" {
			hasPresetOutputs = true
		}
		media = append(media, m)
	}

	var inboundObj any
	if inboundStructured != nil {
		inboundObj = sanitizeValue(inboundStructured, nil, "", 0)
	} else if len(inboundRaw) > 0 {
		var inRefs []MediaAsset
		inboundObj, inRefs = parseAndSanitizeBody(inboundCT, inboundRaw, inboundTruncated, "reference", !hasPresetRefs)
		media = append(media, inRefs...)
	}

	var upstreamReqObj any
	if len(upstreamReqRaw) > 0 {
		// Reference media is already captured from inbound or studio presets.
		upstreamReqObj, _ = parseAndSanitizeBody(upstreamReqCT, upstreamReqRaw, upstreamReqTruncated, "reference", false)
	}
	if attemptCount > 1 {
		if m, ok := upstreamReqObj.(map[string]any); ok {
			m["_trace_attempt_count"] = attemptCount
		}
	}

	var upstreamRespObj any
	var sseText string
	if sse != nil {
		var sseMedia []MediaAsset
		upstreamRespObj, sseText, sseMedia = sse.summarize(!hasPresetOutputs)
		media = append(media, sseMedia...)
	} else if len(upstreamRespRaw) > 0 {
		var outAssets []MediaAsset
		upstreamRespObj, outAssets = parseAndSanitizeBody(upstreamRespCT, upstreamRespRaw, upstreamRespTruncated, "output", !hasPresetOutputs)
		if loc := upstreamRespHdr["location"]; loc != "" {
			if m, ok := upstreamRespObj.(map[string]any); ok {
				if _, exists := m["location"]; !exists {
					m["location"] = loc
				}
			}
		}
		media = append(media, outAssets...)
	} else if upstreamErr != "" || upstreamStatus > 0 {
		m := map[string]any{}
		if upstreamStatus > 0 {
			m["status"] = upstreamStatus
		}
		if upstreamErr != "" {
			m["error"] = upstreamErr
		}
		if len(upstreamRespHdr) > 0 {
			m["headers"] = upstreamRespHdr
		}
		upstreamRespObj = m
	}

	prompt := presetPrompt
	if prompt == "" {
		prompt = extractPrompt(inboundObj)
	}
	if prompt == "" {
		prompt = extractPrompt(upstreamReqObj)
	}

	respText := presetRespText
	if respText == "" && sseText != "" {
		respText = sseText
	}
	if respText == "" {
		respText = extractResponseText(upstreamRespObj)
	}
	if !hasPresetOutputs {
		media = ExtractRemoteMediaAssets(inboundEndpoint, upstreamURL, upstreamRespObj, respText, media)
	}

	createdAt := meta.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}

	return &Record{
		UsageLogID:       meta.UsageLogID,
		RequestID:        strings.TrimSpace(meta.RequestID),
		APIKeyID:         meta.APIKeyID,
		UserID:           meta.UserID,
		AccountID:        meta.AccountID,
		Model:            strings.TrimSpace(meta.Model),
		UpstreamModel:    strings.TrimSpace(meta.UpstreamModel),
		InboundEndpoint:  inboundEndpoint,
		UpstreamURL:      upstreamURL,
		HTTPMethod:       method,
		UpstreamStatus:   upstreamStatus,
		Prompt:           truncateRunes(prompt, maxStringFieldRunes),
		ResponseText:     truncateRunes(respText, maxStringFieldRunes),
		InboundPayload:   marshalJSONOrEmpty(inboundObj),
		UpstreamRequest:  marshalJSONOrEmpty(upstreamReqObj),
		UpstreamResponse: marshalJSONOrEmpty(upstreamRespObj),
		MediaAssets:      media,
		CreatedAt:        createdAt,
	}
}

func captureLimitForInbound(path, contentType string) int {
	lowerCT := strings.ToLower(contentType)
	lowerPath := strings.ToLower(path)
	if strings.Contains(lowerCT, "multipart/form-data") ||
		strings.Contains(lowerPath, "/images/") ||
		strings.Contains(lowerPath, "generatecontent") {
		return maxImageJSONCaptureBytes
	}
	return maxJSONCaptureBytes
}

func captureLimitForResponse(inboundPath, upstreamURL, contentType string) int {
	lowerCT := strings.ToLower(contentType)
	if strings.HasPrefix(lowerCT, "image/") {
		return maxMediaAssetBytes
	}
	combined := strings.ToLower(inboundPath + " " + upstreamURL)
	if strings.Contains(combined, "/images/") ||
		strings.Contains(combined, "generatecontent") ||
		strings.Contains(combined, "/responses") {
		return maxImageJSONCaptureBytes
	}
	return maxJSONCaptureBytes
}

// SanitizeURL redacts sensitive query parameters such as Gemini ?key=...
func SanitizeURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		if qIdx := strings.IndexByte(trimmed, '?'); qIdx >= 0 {
			return trimmed[:qIdx] + "?[redacted]"
		}
		return "[invalid-url-redacted]"
	}
	u.User = nil
	q := u.Query()
	changed := false
	for k := range q {
		lk := strings.ToLower(k)
		if lk == "key" || lk == "auth" || lk == "sig" || lk == "signature" || isSecretKey(lk) {
			q.Set(k, "[redacted]")
			changed = true
		}
	}
	if changed {
		u.RawQuery = q.Encode()
	}
	return u.String()
}

func pickSafeHeaders(h http.Header, statusCode int) map[string]string {
	if len(h) == 0 {
		return nil
	}
	out := make(map[string]string)
	for _, key := range []string{"Content-Type", "X-Request-Id", "Openai-Request-Id", "Request-Id", "X-Amzn-Requestid"} {
		if v := strings.TrimSpace(h.Get(key)); v != "" {
			out[strings.ToLower(key)] = v
		}
	}
	if statusCode >= 300 && statusCode < 400 {
		if loc := strings.TrimSpace(h.Get("Location")); isSafeHTTPMediaURL(loc) {
			out["location"] = loc
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

type boundedCaptureBuf struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func newBoundedCaptureBuf(limit int) *boundedCaptureBuf {
	if limit <= 0 {
		limit = maxJSONCaptureBytes
	}
	return &boundedCaptureBuf{limit: limit}
}

func (b *boundedCaptureBuf) Write(p []byte) {
	if b == nil || len(p) == 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	rem := b.limit - b.buf.Len()
	if rem <= 0 {
		b.truncated = true
		return
	}
	if len(p) > rem {
		_, _ = b.buf.Write(p[:rem])
		b.truncated = true
		return
	}
	_, _ = b.buf.Write(p)
}

func (b *boundedCaptureBuf) Len() int {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Len()
}

func (b *boundedCaptureBuf) snapshotAndReset() ([]byte, bool) {
	if b == nil {
		return nil, false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.buf.Bytes()
	trunc := b.truncated
	b.buf = bytes.Buffer{}
	return out, trunc
}

type teeReadCloser struct {
	rc  io.ReadCloser
	buf *boundedCaptureBuf
}

func (t *teeReadCloser) Read(p []byte) (int, error) {
	n, err := t.rc.Read(p)
	if n > 0 {
		t.buf.Write(p[:n])
	}
	return n, err
}

func (t *teeReadCloser) Close() error {
	return t.rc.Close()
}

type sseTeeReadCloser struct {
	rc  io.ReadCloser
	acc *sseAccumulator
}

func (t *sseTeeReadCloser) Read(p []byte) (int, error) {
	n, err := t.rc.Read(p)
	if n > 0 {
		t.acc.Write(p[:n])
	}
	return n, err
}

func (t *sseTeeReadCloser) Close() error {
	t.acc.Flush()
	return t.rc.Close()
}

type sseAccumulator struct {
	mu            sync.Mutex
	lineBuf       bytes.Buffer
	oversizedLine bool
	eventCount    int
	textBuf       strings.Builder
	model         string
	usage         any
	// firstRaw keeps the first event undecoded; it is the summary only when no
	// later event qualifies, so sanitizing it waits for the trace worker.
	firstRaw   []byte
	finalEvent any
	errorEvent any
	media      []MediaAsset
}

func newSSEAccumulator() *sseAccumulator {
	return &sseAccumulator{}
}

func (a *sseAccumulator) EstimatedBytes() int64 {
	if a == nil {
		return 0
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	total := int64(a.lineBuf.Len() + a.textBuf.Len() + len(a.firstRaw))
	for _, m := range a.media {
		total += int64(len(m.Data))
	}
	return total
}

func (a *sseAccumulator) appendLineFragmentLocked(fragment []byte) {
	if a.oversizedLine || len(fragment) == 0 {
		return
	}
	rem := maxImageJSONCaptureBytes - a.lineBuf.Len()
	if rem <= 0 {
		a.oversizedLine = true
		return
	}
	if len(fragment) > rem {
		_, _ = a.lineBuf.Write(fragment[:rem])
		a.oversizedLine = true
		return
	}
	_, _ = a.lineBuf.Write(fragment)
}

func (a *sseAccumulator) resetLineBufLocked() {
	if a.lineBuf.Cap() > sseLineBufShrinkCap {
		a.lineBuf = bytes.Buffer{}
	} else {
		a.lineBuf.Reset()
	}
	a.oversizedLine = false
}

func (a *sseAccumulator) Write(p []byte) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for len(p) > 0 {
		idx := bytes.IndexByte(p, '\n')
		if idx < 0 {
			a.appendLineFragmentLocked(p)
			return
		}
		if a.lineBuf.Len() == 0 && !a.oversizedLine && idx <= maxImageJSONCaptureBytes {
			// The whole line is in p: parse it in place.
			a.consumeLineLocked(p[:idx])
		} else {
			a.appendLineFragmentLocked(p[:idx])
			a.finishBufferedLineLocked()
		}
		p = p[idx+1:]
	}
}

func (a *sseAccumulator) Flush() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.lineBuf.Len() > 0 {
		a.finishBufferedLineLocked()
	}
}

func (a *sseAccumulator) finishBufferedLineLocked() {
	if !a.oversizedLine {
		a.consumeLineLocked(a.lineBuf.Bytes())
	}
	a.resetLineBufLocked()
}

// consumeStreamingEventLocked handles the events that make up almost all of a
// stream without decoding them. It runs inside the relay's read path, so work
// here delays the client's first token and every token after it. It returns
// false for events that need the full decode.
func (a *sseAccumulator) consumeStreamingEventLocked(payload []byte) bool {
	text := ""
	switch eventType := gjson.GetBytes(payload, "type").String(); {
	case eventType == "response.output_text.delta":
		text = gjson.GetBytes(payload, "delta").String()
	case eventType == "content_block_delta":
		text = gjson.GetBytes(payload, "delta.text").String()
	case eventType == "response.created", eventType == "response.in_progress",
		eventType == "content_block_start", eventType == "content_block_stop", eventType == "ping",
		strings.HasPrefix(eventType, "response.") && strings.HasSuffix(eventType, ".delta"):
	case eventType == "":
		// Chat Completions chunk. Usage, error and media chunks take the slow path.
		if !gjson.GetBytes(payload, "choices").IsArray() {
			return false
		}
		for _, key := range [...]string{"usage", "error", "b64_json", "result", "candidates"} {
			if value := gjson.GetBytes(payload, key); value.Exists() && value.Type != gjson.Null {
				return false
			}
		}
		for _, content := range gjson.GetBytes(payload, "choices.#.delta.content").Array() {
			if content.Type == gjson.String {
				a.appendTextLocked(content.String())
			}
		}
	default:
		return false
	}
	if a.model == "" {
		a.model = gjson.GetBytes(payload, "model").String()
	}
	a.appendTextLocked(text)
	if a.finalEvent == nil && a.firstRaw == nil {
		a.firstRaw = bytes.Clone(payload)
	}
	return true
}

func (a *sseAccumulator) consumeLineLocked(line []byte) {
	payload, ok := bytes.CutPrefix(bytes.TrimSpace(line), []byte("data:"))
	if !ok {
		return
	}
	payload = bytes.TrimSpace(payload)
	if len(payload) == 0 || string(payload) == "[DONE]" {
		return
	}
	a.eventCount++
	if a.consumeStreamingEventLocked(payload) {
		return
	}
	var obj map[string]any
	if err := json.Unmarshal(payload, &obj); err != nil {
		return
	}

	if m, _ := obj["model"].(string); m != "" && a.model == "" {
		a.model = m
	}
	if u, ok := obj["usage"]; ok && u != nil {
		a.usage = u
	}

	eventType, _ := obj["type"].(string)
	switch eventType {
	case "message_start":
		if msg, ok := obj["message"].(map[string]any); ok {
			if m, _ := msg["model"].(string); m != "" && a.model == "" {
				a.model = m
			}
			if u, ok := msg["usage"]; ok && u != nil && a.usage == nil {
				a.usage = u
			}
		}
	case "message_delta":
		if u, ok := obj["usage"]; ok && u != nil {
			a.usage = u
		}
	case "response.output_text.delta":
		if delta, _ := obj["delta"].(string); delta != "" {
			a.appendTextLocked(delta)
		}
	case "content_block_delta":
		if delta, ok := obj["delta"].(map[string]any); ok {
			if txt, _ := delta["text"].(string); txt != "" {
				a.appendTextLocked(txt)
			}
		}
	case "response.output_item.done":
		if item, ok := obj["item"].(map[string]any); ok {
			itemType, _ := item["type"].(string)
			if strings.Contains(itemType, "image_generation") || item["result"] != nil || item["b64_json"] != nil {
				var extracted []MediaAsset
				sanitized := sanitizeValue(obj, &extracted, "output", 0)
				a.appendMediaLocked(extracted)
				a.finalEvent = sanitized
			}
		}
	case "response.completed", "response.done", "response.failed", "response.incomplete", "message_stop", "error":
		var extracted []MediaAsset
		var target *[]MediaAsset
		if len(a.media) == 0 {
			target = &extracted
		}
		sanitized := sanitizeValue(obj, target, "output", 0)
		a.appendMediaLocked(extracted)
		if eventType == "error" || eventType == "response.failed" {
			a.errorEvent = sanitized
		} else {
			a.finalEvent = sanitized
		}
		if respObj, ok := obj["response"].(map[string]any); ok {
			if m, _ := respObj["model"].(string); m != "" {
				a.model = m
			}
			if u, ok := respObj["usage"]; ok && u != nil {
				a.usage = u
			}
		}
		return
	}

	// OpenAI Chat Completions stream delta
	if choices, ok := obj["choices"].([]any); ok {
		for _, ch := range choices {
			cm, ok := ch.(map[string]any)
			if !ok {
				continue
			}
			if delta, ok := cm["delta"].(map[string]any); ok {
				if content, _ := delta["content"].(string); content != "" {
					a.appendTextLocked(content)
				}
			}
		}
	}

	// Gemini SSE chunk
	if candidates, ok := obj["candidates"].([]any); ok {
		hasInlineMedia := false
		for _, cand := range candidates {
			cm, ok := cand.(map[string]any)
			if !ok {
				continue
			}
			content, _ := cm["content"].(map[string]any)
			parts, _ := content["parts"].([]any)
			for _, part := range parts {
				pm, ok := part.(map[string]any)
				if !ok {
					continue
				}
				if txt, _ := pm["text"].(string); txt != "" {
					a.appendTextLocked(txt)
				}
				if pm["inlineData"] != nil || pm["inline_data"] != nil {
					hasInlineMedia = true
				}
			}
		}
		if hasInlineMedia {
			var extracted []MediaAsset
			sanitized := sanitizeValue(obj, &extracted, "output", 0)
			a.appendMediaLocked(extracted)
			a.finalEvent = sanitized
		} else if !a.hasSummaryEventLocked() || obj["usageMetadata"] != nil || obj["usage"] != nil {
			a.finalEvent = sanitizeValue(obj, nil, "", 0)
		}
		return
	}

	// Inline image_generation_call partial/final item in Responses stream
	if strings.Contains(eventType, "image_generation_call") || obj["b64_json"] != nil || obj["result"] != nil {
		var extracted []MediaAsset
		sanitized := sanitizeValue(obj, &extracted, "output", 0)
		a.appendMediaLocked(extracted)
		a.finalEvent = sanitized
	} else if !a.hasSummaryEventLocked() || obj["usage"] != nil || obj["error"] != nil {
		a.finalEvent = sanitizeValue(obj, nil, "", 0)
		if obj["error"] != nil {
			a.errorEvent = a.finalEvent
		}
	}
}

func (a *sseAccumulator) hasSummaryEventLocked() bool {
	return a.finalEvent != nil || a.firstRaw != nil
}

func (a *sseAccumulator) appendTextLocked(delta string) {
	if a.textBuf.Len() >= maxSSETextBytes {
		return
	}
	rem := maxSSETextBytes - a.textBuf.Len()
	if len(delta) > rem {
		delta = truncateBytesUTF8(delta, rem)
	}
	a.textBuf.WriteString(delta)
}

func (a *sseAccumulator) appendMediaLocked(items []MediaAsset) {
	for _, item := range items {
		if len(a.media) >= maxMediaAssetsPerRole {
			return
		}
		a.media = append(a.media, item)
	}
}

func (a *sseAccumulator) summarize(keepMedia bool) (map[string]any, string, []MediaAsset) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.lineBuf.Len() > 0 {
		a.finishBufferedLineLocked()
	}
	if a.finalEvent == nil && a.firstRaw != nil {
		var first map[string]any
		if json.Unmarshal(a.firstRaw, &first) == nil {
			a.finalEvent = sanitizeValue(first, nil, "", 0)
		}
	}
	a.firstRaw = nil
	text := strings.TrimSpace(a.textBuf.String())
	out := map[string]any{
		"stream":      true,
		"event_count": a.eventCount,
	}
	if a.model != "" {
		out["model"] = a.model
	}
	if a.usage != nil {
		out["usage"] = sanitizeValue(a.usage, nil, "", 0)
	}
	if text != "" {
		out["assembled_text"] = text
	}
	if a.errorEvent != nil {
		out["error"] = a.errorEvent
	}
	if a.finalEvent != nil {
		out["final_event"] = a.finalEvent
	}
	var media []MediaAsset
	if keepMedia && len(a.media) > 0 {
		media = append([]MediaAsset(nil), a.media...)
	}
	a.media = nil
	return out, text, media
}

func parseAndSanitizeBody(contentType string, raw []byte, truncated bool, mediaRole string, captureMedia bool) (any, []MediaAsset) {
	var collected []MediaAsset
	var target *[]MediaAsset
	if captureMedia {
		target = &collected
	}

	mediaType, params, _ := mime.ParseMediaType(contentType)
	lowerMT := strings.ToLower(strings.TrimSpace(mediaType))

	if strings.HasPrefix(lowerMT, "image/") {
		if captureMedia && len(raw) > 0 && len(raw) <= maxMediaAssetBytes {
			collected = append(collected, MediaAsset{
				Role:      mediaRole,
				MimeType:  lowerMT,
				SizeBytes: int64(len(raw)),
				Data:      append([]byte(nil), raw...),
			})
		}
		return map[string]any{
			"_content_type": lowerMT,
			"_size_bytes":   len(raw),
		}, collected
	}

	if lowerMT == "multipart/form-data" && params["boundary"] != "" {
		obj, files := parseMultipartBody(raw, params["boundary"], mediaRole, captureMedia)
		if truncated {
			obj["_truncated"] = true
		}
		return obj, files
	}

	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		var parsed any
		if err := json.Unmarshal(trimmed, &parsed); err == nil {
			sanitized := sanitizeValue(parsed, target, mediaRole, 0)
			if truncated {
				if m, ok := sanitized.(map[string]any); ok {
					m["_truncated"] = true
				}
			}
			return sanitized, collected
		}
	}

	// Fallback for truncated JSON or plain text.
	text := string(trimmed)
	if !utf8.ValidString(text) {
		return map[string]any{
			"_content_type": contentType,
			"_binary_bytes": len(raw),
			"_truncated":    truncated,
		}, collected
	}
	out := map[string]any{
		"_raw_text": redactRawSecrets(truncateRunes(text, maxStringFieldRunes)),
	}
	if truncated {
		out["_truncated"] = true
	}
	return out, collected
}

func redactRawSecrets(text string) string {
	if text == "" {
		return ""
	}
	text = rawBearerSecretRE.ReplaceAllString(text, "${1}[redacted]")
	text = rawAPIKeyPrefixRE.ReplaceAllString(text, "sk-[redacted]")
	text = rawJSONSecretRE.ReplaceAllString(text, "${1}[redacted]${3}")
	return text
}

func parseMultipartBody(raw []byte, boundary, mediaRole string, captureMedia bool) (map[string]any, []MediaAsset) {
	mr := multipart.NewReader(bytes.NewReader(raw), boundary)
	fields := make(map[string]any)
	var filesMeta []map[string]any
	var media []MediaAsset
	partCount := 0
	for {
		part, err := mr.NextPart()
		if err != nil {
			break
		}
		partCount++
		if partCount > maxMultipartParts {
			_ = part.Close()
			fields["_parts_truncated"] = true
			break
		}
		name := part.FormName()
		filename := part.FileName()
		partCT := strings.TrimSpace(part.Header.Get("Content-Type"))
		data, _ := io.ReadAll(io.LimitReader(part, maxMediaAssetBytes+1))
		_ = part.Close()

		if filename != "" || strings.HasPrefix(strings.ToLower(partCT), "image/") {
			mimeType := partCT
			if mimeType == "" && len(data) > 0 {
				mimeType = http.DetectContentType(data)
			}
			filesMeta = append(filesMeta, map[string]any{
				"field":        name,
				"filename":     filename,
				"content_type": mimeType,
				"size_bytes":   len(data),
			})
			if captureMedia && len(media) < maxMediaAssetsPerRole && len(data) > 0 && len(data) <= maxMediaAssetBytes && strings.HasPrefix(strings.ToLower(mimeType), "image/") {
				label := filename
				if label == "" {
					label = name
				}
				media = append(media, MediaAsset{
					Role:      mediaRole,
					Label:     label,
					MimeType:  mimeType,
					SizeBytes: int64(len(data)),
					Data:      data,
				})
			}
			continue
		}
		val := truncateRunes(string(data), maxStringFieldRunes)
		if isSecretKey(strings.ToLower(strings.TrimSpace(name))) {
			val = "[redacted]"
		}
		if existing, exists := fields[name]; exists {
			if slice, ok := existing.([]string); ok {
				fields[name] = append(slice, val)
			} else if s, ok := existing.(string); ok {
				fields[name] = []string{s, val}
			}
		} else {
			fields[name] = val
		}
	}
	if len(filesMeta) > 0 {
		fields["_files"] = filesMeta
	}
	return fields, media
}

func sanitizeValue(v any, media *[]MediaAsset, mediaRole string, depth int) any {
	if v == nil {
		return nil
	}
	if depth > 16 {
		return "[max depth omitted]"
	}
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		inlineMime, _ := x["mimeType"].(string)
		if inlineMime == "" {
			inlineMime, _ = x["mime_type"].(string)
		}
		for k, val := range x {
			lk := strings.ToLower(strings.TrimSpace(k))
			if isSecretKey(lk) {
				out[k] = "[redacted]"
				continue
			}
			if s, ok := val.(string); ok {
				if replacement, handled := sanitizeBase64Field(lk, s, inlineMime, media, mediaRole); handled {
					out[k] = replacement
					continue
				}
			}
			out[k] = sanitizeValue(val, media, mediaRole, depth+1)
		}
		return out
	case []any:
		limit := len(x)
		truncated := false
		if limit > 100 {
			limit = 100
			truncated = true
		}
		out := make([]any, 0, limit+1)
		for i := 0; i < limit; i++ {
			out = append(out, sanitizeValue(x[i], media, mediaRole, depth+1))
		}
		if truncated {
			out = append(out, fmt.Sprintf("[... %d more items omitted]", len(x)-limit))
		}
		return out
	case string:
		if replacement, handled := sanitizeDataURL(x, media, mediaRole); handled {
			return replacement
		}
		return truncateRunes(x, maxStringFieldRunes)
	default:
		return v
	}
}

func isSecretKey(lk string) bool {
	switch lk {
	case "authorization", "proxy-authorization",
		"api_key", "apikey", "x-api-key", "x-goog-api-key", "x-auth-token",
		"token", "access_token", "refresh_token", "id_token", "session_token",
		"password", "passwd", "secret", "client_secret", "private_key",
		"cookie", "set-cookie":
		return true
	default:
		return strings.HasSuffix(lk, "_secret") || strings.HasSuffix(lk, "_password") || strings.HasSuffix(lk, "_token")
	}
}

func sanitizeBase64Field(key, val, mimeHint string, media *[]MediaAsset, mediaRole string) (string, bool) {
	if rep, ok := sanitizeDataURL(val, media, mediaRole); ok {
		return rep, true
	}
	if len(val) < 256 {
		return "", false
	}
	isImageField := key == "b64_json" ||
		(key == "data" && strings.HasPrefix(strings.ToLower(mimeHint), "image/")) ||
		(key == "result" && looksLikeBase64Image(val))
	if !isImageField {
		return "", false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(val))
	if err != nil {
		return fmt.Sprintf("[base64 omitted, ~%d bytes]", len(val)*3/4), true
	}
	mt := strings.ToLower(strings.TrimSpace(mimeHint))
	if mt == "" {
		mt = http.DetectContentType(decoded)
	}
	if media != nil && len(*media) < maxMediaAssetsPerRole && len(decoded) > 0 && len(decoded) <= maxMediaAssetBytes && strings.HasPrefix(mt, "image/") {
		*media = append(*media, MediaAsset{
			Role:      mediaRole,
			MimeType:  mt,
			SizeBytes: int64(len(decoded)),
			Data:      decoded,
		})
	}
	return fmt.Sprintf("[base64 %s omitted, %s]", mt, formatByteSize(len(decoded))), true
}

func sanitizeDataURL(val string, media *[]MediaAsset, mediaRole string) (string, bool) {
	if !strings.HasPrefix(val, "data:") {
		return "", false
	}
	comma := strings.IndexByte(val, ',')
	if comma <= 5 || comma > 128 {
		return "", false
	}
	meta := val[5:comma]
	if !strings.Contains(strings.ToLower(meta), ";base64") {
		return "", false
	}
	mimeType := strings.ToLower(strings.TrimSpace(strings.Split(meta, ";")[0]))
	b64 := strings.TrimSpace(val[comma+1:])
	approxBytes := len(b64) * 3 / 4
	if media != nil && len(*media) < maxMediaAssetsPerRole && strings.HasPrefix(mimeType, "image/") && approxBytes <= maxMediaAssetBytes {
		if decoded, err := base64.StdEncoding.DecodeString(b64); err == nil && len(decoded) > 0 {
			*media = append(*media, MediaAsset{
				Role:      mediaRole,
				MimeType:  mimeType,
				SizeBytes: int64(len(decoded)),
				Data:      decoded,
			})
			return fmt.Sprintf("[data URL %s omitted, %s]", mimeType, formatByteSize(len(decoded))), true
		}
	}
	return fmt.Sprintf("[data URL %s omitted, ~%s]", mimeType, formatByteSize(approxBytes)), true
}

func looksLikeBase64Image(val string) bool {
	// PNG (iVBOR), JPEG (/9j/), WEBP (UklGR), GIF (R0lGOD)
	return strings.HasPrefix(val, "iVBOR") ||
		strings.HasPrefix(val, "/9j/") ||
		strings.HasPrefix(val, "UklGR") ||
		strings.HasPrefix(val, "R0lGOD")
}

func extractPrompt(obj any) string {
	m, ok := obj.(map[string]any)
	if !ok {
		return ""
	}
	if p, _ := m["prompt"].(string); strings.TrimSpace(p) != "" {
		return strings.TrimSpace(p)
	}
	if reqObj, ok := m["request"].(map[string]any); ok {
		if p := extractPrompt(reqObj); p != "" {
			return p
		}
	}
	if inp := m["input"]; inp != nil {
		if s, ok := inp.(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
		if arr, ok := inp.([]any); ok {
			if txt := lastUserTextFromMessages(arr); txt != "" {
				return txt
			}
		}
	}
	if msgs, ok := m["messages"].([]any); ok {
		if txt := lastUserTextFromMessages(msgs); txt != "" {
			return txt
		}
	}
	if contents, ok := m["contents"].([]any); ok {
		for i := len(contents) - 1; i >= 0; i-- {
			cm, ok := contents[i].(map[string]any)
			if !ok {
				continue
			}
			role, _ := cm["role"].(string)
			if role != "" && role != "user" {
				continue
			}
			if txt := joinPartsText(cm["parts"]); txt != "" {
				return txt
			}
		}
	}
	if inst, _ := m["instructions"].(string); strings.TrimSpace(inst) != "" {
		return strings.TrimSpace(inst)
	}
	if sys, ok := m["system"]; ok {
		if txt := extractContentText(sys); txt != "" {
			return txt
		}
	}
	return ""
}

func lastUserTextFromMessages(items []any) string {
	for i := len(items) - 1; i >= 0; i-- {
		mm, ok := items[i].(map[string]any)
		if !ok {
			continue
		}
		role, _ := mm["role"].(string)
		if role != "" && role != "user" {
			continue
		}
		if txt := extractContentText(mm["content"]); txt != "" {
			return txt
		}
		for _, field := range []string{"text", "input_text"} {
			if s, _ := mm[field].(string); strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func extractResponseText(obj any) string {
	m, ok := obj.(map[string]any)
	if !ok {
		return ""
	}
	if s, _ := m["assembled_text"].(string); strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s)
	}
	if s, _ := m["output_text"].(string); strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s)
	}
	if respObj, ok := m["response"].(map[string]any); ok {
		if txt := extractResponseText(respObj); txt != "" {
			return txt
		}
	}
	if fe, ok := m["final_event"].(map[string]any); ok {
		if txt := extractResponseText(fe); txt != "" {
			return txt
		}
	}
	if data, ok := m["data"].([]any); ok {
		var notes []string
		for _, item := range data {
			im, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if rp, _ := im["revised_prompt"].(string); strings.TrimSpace(rp) != "" {
				notes = append(notes, strings.TrimSpace(rp))
			}
		}
		if len(notes) > 0 {
			return strings.Join(notes, "\n")
		}
	}
	if choices, ok := m["choices"].([]any); ok {
		for _, ch := range choices {
			cm, ok := ch.(map[string]any)
			if !ok {
				continue
			}
			if msg, ok := cm["message"].(map[string]any); ok {
				if txt := extractContentText(msg["content"]); txt != "" {
					return txt
				}
			}
		}
	}
	if output, ok := m["output"].([]any); ok {
		var parts []string
		for _, item := range output {
			im, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if rp, _ := im["revised_prompt"].(string); strings.TrimSpace(rp) != "" {
				parts = append(parts, strings.TrimSpace(rp))
			}
			if txt := extractContentText(im["content"]); txt != "" {
				parts = append(parts, txt)
			}
		}
		if len(parts) > 0 {
			return strings.Join(parts, "\n")
		}
	}
	if content, ok := m["content"]; ok {
		if txt := extractContentText(content); txt != "" {
			return txt
		}
	}
	if candidates, ok := m["candidates"].([]any); ok {
		for _, cand := range candidates {
			cm, ok := cand.(map[string]any)
			if !ok {
				continue
			}
			content, _ := cm["content"].(map[string]any)
			if txt := joinPartsText(content["parts"]); txt != "" {
				return txt
			}
		}
	}
	return ""
}

func extractContentText(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case []any:
		var out []string
		for _, item := range x {
			im, ok := item.(map[string]any)
			if !ok {
				continue
			}
			for _, field := range []string{"text", "input_text", "output_text"} {
				if s, _ := im[field].(string); strings.TrimSpace(s) != "" {
					out = append(out, strings.TrimSpace(s))
					break
				}
			}
		}
		return strings.Join(out, "\n")
	default:
		return ""
	}
}

func joinPartsText(v any) string {
	arr, ok := v.([]any)
	if !ok {
		return ""
	}
	var out []string
	for _, item := range arr {
		pm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if s, _ := pm["text"].(string); strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return strings.Join(out, "\n")
}

func marshalJSONOrEmpty(v any) json.RawMessage {
	if v == nil {
		return json.RawMessage("{}")
	}
	b, err := json.Marshal(v)
	if err != nil || len(b) == 0 {
		return json.RawMessage("{}")
	}
	return json.RawMessage(b)
}

func formatByteSize(n int) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.2f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes]) + "...[truncated]"
}

func truncateBytesUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	n := maxBytes
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// ExtractRemoteMediaAssets scans upstream response JSON and response text for remote video
// output URLs and appends deduplicated MediaAssets without mutating existing entries.
func ExtractRemoteMediaAssets(inboundEndpoint, upstreamURL string, upstreamResp any, responseText string, existing []MediaAsset) []MediaAsset {
	out := append([]MediaAsset(nil), existing...)
	seen := make(map[string]struct{}, len(out))
	outputCount := 0
	for _, a := range out {
		if u := strings.TrimSpace(a.RemoteURL); u != "" {
			seen[u] = struct{}{}
		}
		if u := strings.TrimSpace(a.URL); u != "" {
			seen[u] = struct{}{}
		}
		if a.Role == "output" {
			outputCount++
		}
	}
	if outputCount >= maxMediaAssetsPerRole {
		return out
	}

	isVideoCtx := isVideoEndpointOrPayload(inboundEndpoint, upstreamURL, upstreamResp)
	var directCandidates []remoteMediaCandidate
	var fallbackCandidates []remoteMediaCandidate

	addCandidate := func(rawURL, mimeType, label string, preferred bool) {
		cleaned := cleanExtractedHTTPURL(rawURL)
		if !isSafeHTTPMediaURL(cleaned) {
			return
		}
		if isImageURLExtension(cleaned) {
			return
		}
		if mimeType == "" {
			mimeType = inferVideoMimeFromURL(cleaned)
		}
		if label == "" {
			label = filenameLabelFromURL(cleaned)
		}
		cand := remoteMediaCandidate{url: cleaned, mimeType: mimeType, label: label}
		if preferred && !looksLikeRelayContentPath(cleaned) {
			directCandidates = append(directCandidates, cand)
		} else {
			fallbackCandidates = append(fallbackCandidates, cand)
		}
	}

	if upstreamResp != nil {
		collectVideoURLsFromValue(upstreamResp, "", false, isVideoCtx, 0, addCandidate)
	}
	if strings.TrimSpace(responseText) != "" {
		collectVideoURLsFromText(responseText, addCandidate)
	}

	appendCandidates := func(list []remoteMediaCandidate) {
		for _, cand := range list {
			if outputCount >= maxMediaAssetsPerRole {
				return
			}
			if _, exists := seen[cand.url]; exists {
				continue
			}
			seen[cand.url] = struct{}{}
			outputCount++
			out = append(out, MediaAsset{
				Role:      "output",
				Label:     cand.label,
				MimeType:  cand.mimeType,
				RemoteURL: cand.url,
			})
		}
	}

	appendCandidates(directCandidates)
	if outputCount == 0 || len(directCandidates) == 0 {
		appendCandidates(fallbackCandidates)
	} else {
		// Also include non-relay fallback video URLs (e.g. explicit .mp4 found in text).
		var nonRelay []remoteMediaCandidate
		for _, cand := range fallbackCandidates {
			if !looksLikeRelayContentPath(cand.url) {
				nonRelay = append(nonRelay, cand)
			}
		}
		appendCandidates(nonRelay)
	}
	return out
}

type remoteMediaCandidate struct {
	url      string
	mimeType string
	label    string
}

func isVideoEndpointOrPayload(inboundEndpoint, upstreamURL string, upstreamResp any) bool {
	combined := strings.ToLower(inboundEndpoint + " " + upstreamURL)
	if strings.Contains(combined, "/video") || strings.Contains(combined, "/contents/generations/tasks") || strings.Contains(combined, "video-generation") {
		return true
	}
	m, ok := upstreamResp.(map[string]any)
	if !ok {
		return false
	}
	if obj, _ := m["object"].(string); strings.EqualFold(strings.TrimSpace(obj), "video") {
		return true
	}
	for _, key := range []string{"video", "videos", "video_url", "video_uri", "videourl"} {
		if _, exists := m[key]; exists {
			return true
		}
	}
	return false
}

func collectVideoURLsFromValue(v any, parentKey string, inVideoNode, isVideoCtx bool, depth int, add func(rawURL, mimeType, label string, preferred bool)) {
	if v == nil || depth > 16 {
		return
	}
	switch x := v.(type) {
	case map[string]any:
		objType, _ := x["type"].(string)
		objKind, _ := x["object"].(string)
		mimeHint, _ := x["mime_type"].(string)
		if mimeHint == "" {
			mimeHint, _ = x["mimeType"].(string)
		}
		if mimeHint == "" {
			mimeHint, _ = x["content_type"].(string)
		}
		nodeIsVideo := inVideoNode ||
			strings.Contains(strings.ToLower(objType), "video") ||
			strings.EqualFold(strings.TrimSpace(objKind), "video") ||
			strings.HasPrefix(strings.ToLower(strings.TrimSpace(mimeHint)), "video/")

		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			val := x[k]
			lk := strings.ToLower(strings.TrimSpace(k))
			if lk == "error" || lk == "errors" || isNonVideoURLKey(lk) {
				continue
			}
			childVideoNode := nodeIsVideo || lk == "video" || lk == "videos"
			if s, ok := val.(string); ok {
				trimmed := strings.TrimSpace(s)
				if trimmed == "" {
					continue
				}
				switch {
				case isExplicitVideoURLKey(lk):
					add(trimmed, normalizeVideoMimeHint(mimeHint, trimmed), "", true)
				case lk == "source_url" && childVideoNode:
					add(trimmed, normalizeVideoMimeHint(mimeHint, trimmed), "", true)
				case isGenericMediaURLKey(lk) && (childVideoNode || (isVideoCtx && isVideoResultContainerKey(parentKey))):
					if !looksLikeVideoTaskStatusURL(trimmed) {
						add(trimmed, normalizeVideoMimeHint(mimeHint, trimmed), "", childVideoNode || hasVideoURLExtension(trimmed) || lk == "location")
					}
				default:
					collectVideoURLsFromText(trimmed, add)
				}
				continue
			}
			collectVideoURLsFromValue(val, lk, childVideoNode, isVideoCtx, depth+1, add)
		}
	case []any:
		limit := len(x)
		if limit > 100 {
			limit = 100
		}
		for i := 0; i < limit; i++ {
			collectVideoURLsFromValue(x[i], parentKey, inVideoNode, isVideoCtx, depth+1, add)
		}
	case string:
		collectVideoURLsFromText(x, add)
	}
}

func collectVideoURLsFromText(text string, add func(rawURL, mimeType, label string, preferred bool)) {
	if !strings.Contains(text, "http://") && !strings.Contains(text, "https://") {
		return
	}
	for _, match := range htmlVideoSrcRE.FindAllStringSubmatch(text, 8) {
		if len(match) >= 2 {
			add(match[1], inferVideoMimeFromURL(match[1]), "", true)
		}
	}
	for _, raw := range httpURLRE.FindAllString(text, 16) {
		cleaned := cleanExtractedHTTPURL(raw)
		if hasVideoURLExtension(cleaned) {
			add(cleaned, inferVideoMimeFromURL(cleaned), "", true)
		}
	}
}

func isExplicitVideoURLKey(lk string) bool {
	switch lk {
	case "video_url", "video_uri", "videourl", "video_download_url", "mp4_url", "play_url":
		return true
	default:
		return false
	}
}

func isGenericMediaURLKey(lk string) bool {
	switch lk {
	case "url", "download_url", "result_url", "file_url", "media_url", "content_url", "output_url", "uri", "location":
		return true
	default:
		return false
	}
}

func isVideoResultContainerKey(parentKey string) bool {
	switch parentKey {
	case "", "video", "videos", "metadata", "output", "outputs", "content", "result", "results", "data", "files", "generations", "task_result", "headers":
		return true
	default:
		return false
	}
}

func isNonVideoURLKey(lk string) bool {
	switch lk {
	case "thumbnail_url", "thumb_url", "cover_url", "poster_url", "preview_image_url",
		"image_url", "first_frame_url", "last_frame_url", "avatar_url", "icon_url",
		"webhook_url", "callback_url", "status_url", "docs_url", "help_url":
		return true
	default:
		return strings.Contains(lk, "thumbnail") || strings.Contains(lk, "poster") || strings.Contains(lk, "cover")
	}
}

func cleanExtractedHTTPURL(raw string) string {
	s := strings.TrimSpace(raw)
	for len(s) > 0 {
		last := s[len(s)-1]
		if last == ')' || last == ']' || last == '>' || last == '"' || last == '\'' || last == ',' || last == ';' || last == '.' {
			s = s[:len(s)-1]
			continue
		}
		break
	}
	return s
}

func isSafeHTTPMediaURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.Contains(trimmed, "[redacted]") {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Hostname() == "" || u.User != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return scheme == "https" || scheme == "http"
}

func urlPathLower(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Path)
}

func hasVideoURLExtension(raw string) bool {
	p := urlPathLower(raw)
	for _, ext := range []string{".mp4", ".webm", ".mov", ".m4v", ".ogv"} {
		if strings.HasSuffix(p, ext) {
			return true
		}
	}
	return false
}

func isImageURLExtension(raw string) bool {
	p := urlPathLower(raw)
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg", ".avif", ".bmp", ".ico"} {
		if strings.HasSuffix(p, ext) {
			return true
		}
	}
	return false
}

func looksLikeRelayContentPath(raw string) bool {
	p := urlPathLower(raw)
	return strings.Contains(p, "/videos/") && strings.HasSuffix(p, "/content")
}

func looksLikeVideoTaskStatusURL(raw string) bool {
	if hasVideoURLExtension(raw) || looksLikeRelayContentPath(raw) {
		return false
	}
	p := strings.TrimRight(urlPathLower(raw), "/")
	if idx := strings.LastIndex(p, "/videos/"); idx >= 0 {
		rest := p[idx+len("/videos/"):]
		return rest != "" && !strings.Contains(rest, "/")
	}
	return false
}

func normalizeVideoMimeHint(hint, rawURL string) string {
	h := strings.ToLower(strings.TrimSpace(strings.Split(hint, ";")[0]))
	if strings.HasPrefix(h, "video/") {
		return h
	}
	return inferVideoMimeFromURL(rawURL)
}

func inferVideoMimeFromURL(rawURL string) string {
	p := urlPathLower(rawURL)
	switch {
	case strings.HasSuffix(p, ".webm"):
		return "video/webm"
	case strings.HasSuffix(p, ".mov"):
		return "video/quicktime"
	case strings.HasSuffix(p, ".m4v"):
		return "video/x-m4v"
	case strings.HasSuffix(p, ".ogv"):
		return "video/ogg"
	default:
		return "video/mp4"
	}
}

func filenameLabelFromURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	p := strings.TrimRight(u.Path, "/")
	if idx := strings.LastIndexByte(p, '/'); idx >= 0 {
		name := strings.TrimSpace(p[idx+1:])
		if hasVideoURLExtension("https://x/"+name) && len(name) <= 48 {
			return name
		}
	}
	return ""
}
