package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/tidwall/gjson"
)

const (
	imageStudioMediaImage       = "image"
	imageStudioMediaVideo       = "video"
	imageStudioMaxVideoBytes    = 256 << 20
	imageStudioMaxPollErrors    = 5
	imageStudioVideoSaveTimeout = 3 * time.Minute
)

func normalizeStudioMediaType(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), imageStudioMediaVideo) {
		return imageStudioMediaVideo
	}
	return imageStudioMediaImage
}

func normalizeStudioVideoDuration(d int) int {
	if d <= 0 {
		return 5
	}
	if d > 30 {
		return 30
	}
	return d
}

func normalizeStudioVideoResolution(size string) string {
	switch strings.ToLower(strings.TrimSpace(size)) {
	case "480p", "low":
		return "480p"
	case "1080p", "2k", "4k", "high":
		return "1080p"
	default:
		return "720p"
	}
}

func studioOpenAIVideoSize(aspectRatio, resolution string) string {
	res := normalizeStudioVideoResolution(resolution)
	ratio := strings.TrimSpace(aspectRatio)
	switch res {
	case "480p":
		switch ratio {
		case "9:16":
			return "480x854"
		case "1:1":
			return "480x480"
		case "4:3":
			return "640x480"
		case "3:4":
			return "480x640"
		case "3:2":
			return "720x480"
		case "2:3":
			return "480x720"
		default:
			return "854x480"
		}
	case "1080p":
		switch ratio {
		case "9:16":
			return "1080x1920"
		case "1:1":
			return "1080x1080"
		case "4:3":
			return "1440x1080"
		case "3:4":
			return "1080x1440"
		case "3:2":
			return "1620x1080"
		case "2:3":
			return "1080x1620"
		default:
			return "1920x1080"
		}
	default:
		switch ratio {
		case "9:16":
			return "720x1280"
		case "1:1":
			return "720x720"
		case "4:3":
			return "960x720"
		case "3:4":
			return "720x960"
		case "3:2":
			return "1080x720"
		case "2:3":
			return "720x1080"
		default:
			return "1280x720"
		}
	}
}

func studioPlatformSupportsVideo(platform string) bool {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case PlatformOpenAI, PlatformGrok, PlatformGateway, PlatformComposite:
		return true
	default:
		return false
	}
}

func looksLikeStudioVideoModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	if m == "" || strings.Contains(m, "image") || strings.Contains(m, "imagen") || strings.Contains(m, "dall-e") {
		return false
	}
	for _, kw := range []string{
		"video", "sora", "veo", "kling", "runway", "luma", "pika",
		"hailuo", "seedance", "vidu", "cogvideo", "jimeng", "wan2", "wanx", "wan-",
	} {
		if strings.Contains(m, kw) {
			return true
		}
	}
	return false
}

func accountHasExplicitVideoModel(acc *Account) bool {
	if acc == nil {
		return false
	}
	for k := range acc.GetModelMapping() {
		if k != "*" && !strings.Contains(k, "*") && looksLikeStudioVideoModel(k) {
			return true
		}
	}
	for _, ag := range acc.AccountGroups {
		for _, m := range ag.AllowedModels {
			if looksLikeStudioVideoModel(m) {
				return true
			}
		}
	}
	return false
}

func studioAccountSupportsVideo(acc *Account) bool {
	if acc == nil {
		return false
	}
	switch acc.Platform {
	case PlatformGrok:
		return true
	case PlatformOpenAI:
		return acc.Type == AccountTypeAPIKey &&
			(acc.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityVideos) || accountHasExplicitVideoModel(acc))
	case PlatformGateway:
		return accountHasExplicitVideoModel(acc)
	default:
		return false
	}
}

func studioGroupSupportsVideo(group *Group, bound []Account) bool {
	if group == nil || !studioPlatformSupportsVideo(group.Platform) {
		return false
	}
	for i := range bound {
		if studioAccountSupportsVideo(&bound[i]) {
			return true
		}
	}
	if group.ModelAllowlistEnabled() {
		for _, m := range group.ModelAllowlist.Models {
			if looksLikeStudioVideoModel(m) {
				return true
			}
		}
	}
	return group.Platform == PlatformGrok
}

func candidateVideoModelsForAccount(acc *Account) []string {
	if !studioAccountSupportsVideo(acc) {
		return nil
	}
	seen := make(map[string]struct{})
	var out []string
	add := func(m string) {
		m = strings.TrimSpace(m)
		if m == "" {
			return
		}
		if _, ok := seen[m]; !ok {
			seen[m] = struct{}{}
			out = append(out, m)
		}
	}
	for k := range acc.GetModelMapping() {
		if k != "*" && !strings.Contains(k, "*") && looksLikeStudioVideoModel(k) {
			add(k)
		}
	}
	for _, ag := range acc.AccountGroups {
		for _, m := range ag.AllowedModels {
			if looksLikeStudioVideoModel(m) {
				add(m)
			}
		}
	}
	switch acc.Platform {
	case PlatformGrok:
		add("grok-imagine-video")
		add("grok-imagine-video-1.5")
	case PlatformOpenAI:
		if acc.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityVideos) && len(out) == 0 {
			add("sora-2")
			add("sora-2-pro")
		}
	}
	return out
}

func candidateVideoModelsForGroup(group *Group, bound []Account) []string {
	if group == nil {
		return nil
	}
	seen := make(map[string]struct{})
	var out []string
	add := func(m string) {
		m = strings.TrimSpace(m)
		if m == "" {
			return
		}
		if group.ModelAllowlistEnabled() && !group.ModelAllowlist.Allows(m) {
			return
		}
		if _, ok := seen[m]; !ok {
			seen[m] = struct{}{}
			out = append(out, m)
		}
	}
	if group.ModelAllowlistEnabled() {
		for _, m := range group.ModelAllowlist.Models {
			if !strings.Contains(m, "*") && looksLikeStudioVideoModel(m) {
				add(m)
			}
		}
	}
	for i := range bound {
		for _, m := range candidateVideoModelsForAccount(&bound[i]) {
			add(m)
		}
	}
	if group.Platform == PlatformGrok && len(out) == 0 {
		add("grok-imagine-video")
		add("grok-imagine-video-1.5")
	}
	return out
}

func isStudioVideoMime(mimeType string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(mimeType)), "video/")
}

func normalizeStudioVideoMime(hint string, data []byte) string {
	h := strings.ToLower(strings.TrimSpace(strings.Split(hint, ";")[0]))
	switch h {
	case "video/mp4", "video/webm", "video/quicktime":
		return h
	}
	if len(data) >= 12 && string(data[4:8]) == "ftyp" {
		if strings.HasPrefix(string(data[8:12]), "qt") {
			return "video/quicktime"
		}
		return "video/mp4"
	}
	if len(data) >= 4 && data[0] == 0x1a && data[1] == 0x45 && data[2] == 0xdf && data[3] == 0xa3 {
		return "video/webm"
	}
	if len(data) > 0 {
		detected := http.DetectContentType(data)
		if strings.HasPrefix(detected, "video/") {
			return detected
		}
	}
	return "video/mp4"
}

func (s *AdminImageStudioService) executeAccountVideo(
	ctx context.Context,
	group *Group,
	account *Account,
	model, prompt, aspectRatio, resolution string,
	duration int,
	refs []studioBinaryRef,
) (*studioAccountRunResult, error) {
	if s.accountRepo != nil {
		if fullAccount, err := s.accountRepo.GetByID(ctx, account.ID); err == nil && fullAccount != nil {
			account = fullAccount
		}
	}
	if group != nil {
		ctx = context.WithValue(ctx, ctxkey.Group, group)
	}
	imageRefs := make([]studioBinaryRef, 0, len(refs))
	for _, r := range refs {
		if !isStudioVideoMime(r.MimeType) {
			imageRefs = append(imageRefs, r)
		}
	}
	switch account.Platform {
	case PlatformGrok:
		return s.generateVideoViaGrok(ctx, account, model, prompt, aspectRatio, resolution, duration, imageRefs)
	case PlatformOpenAI:
		if account.Type != AccountTypeAPIKey {
			return nil, errors.New("OpenAI video generation requires an API Key account")
		}
		return s.generateVideoViaOpenAIAPIKey(ctx, account, model, prompt, aspectRatio, resolution, duration, imageRefs)
	case PlatformGateway:
		wireModel := account.GetMappedModel(model)
		if wireModel == "" {
			wireModel = model
		}
		if view, err := gatewayDiagnosticAccountFromSnapshot(ctx, account, account, group, domain.PlatformGatewayOpenAI, model); err == nil && view != nil {
			view.Type = AccountTypeAPIKey
			return s.generateVideoViaOpenAIAPIKey(ctx, view, wireModel, prompt, aspectRatio, resolution, duration, imageRefs)
		}
		clone := *account
		clone.Type = AccountTypeAPIKey
		return s.generateVideoViaOpenAIAPIKey(ctx, &clone, wireModel, prompt, aspectRatio, resolution, duration, imageRefs)
	default:
		return nil, fmt.Errorf("platform %s does not support video generation", account.Platform)
	}
}

func buildStudioOpenAIVideoMultipart(model, prompt, size string, duration int, ref studioBinaryRef) ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("model", model)
	_ = w.WriteField("prompt", prompt)
	_ = w.WriteField("seconds", strconv.Itoa(duration))
	if size != "" && size != "auto" {
		_ = w.WriteField("size", size)
	}
	mimeType := normalizeStudioImageMime(ref.MimeType, ref.Data)
	ext := studioExtForMime(mimeType)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="input_reference"; filename="reference%s"`, ext))
	h.Set("Content-Type", mimeType)
	part, err := w.CreatePart(h)
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(ref.Data); err != nil {
		return nil, "", err
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

func (s *AdminImageStudioService) generateVideoViaOpenAIAPIKey(
	ctx context.Context,
	account *Account,
	modelID, prompt, aspectRatio, resolution string,
	duration int,
	refs []studioBinaryRef,
) (*studioAccountRunResult, error) {
	if s.accountTestSvc == nil || s.accountTestSvc.httpUpstream == nil {
		return nil, errors.New("account test service is not configured")
	}
	authToken := strings.TrimSpace(account.GetOpenAIApiKey())
	if authToken == "" {
		authToken = strings.TrimSpace(account.GetCredential("api_key"))
	}
	if authToken == "" {
		return nil, errors.New("account has no API key configured")
	}
	baseURL := strings.TrimSpace(account.GetOpenAIBaseURL())
	if baseURL == "" {
		baseURL = strings.TrimSpace(account.GetCredential("base_url"))
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	normalizedBase, err := s.accountTestSvc.validateUpstreamBaseURL(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}
	createPath, err := openAIVideoCreatePath(account)
	if err != nil {
		return nil, err
	}
	upstreamModel := strings.TrimSpace(account.GetMappedModel(modelID))
	if upstreamModel == "" {
		upstreamModel = modelID
	}
	size := studioOpenAIVideoSize(aspectRatio, resolution)
	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}

	var bodyBytes []byte
	var contentType string
	if len(refs) > 0 {
		bodyBytes, contentType, err = buildStudioOpenAIVideoMultipart(upstreamModel, prompt, size, duration, refs[0])
		if err != nil {
			return nil, err
		}
	} else {
		payload := map[string]any{
			"model":   upstreamModel,
			"prompt":  prompt,
			"seconds": duration,
			"size":    size,
		}
		bodyBytes, err = json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		contentType = "application/json"
	}

	createURL := buildOpenAIEndpointURL(normalizedBase, createPath)
	req, err := http.NewRequestWithContext(WithHTTPUpstreamRedirectsDisabled(ctx), http.MethodPost, createURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req = req.WithContext(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileOpenAI))
	req.Header.Set("Authorization", "Bearer "+authToken)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	applyOpenAIAPIKeyIdentityHeaders(req.Header, account, account.GetOpenAIUserAgent())
	account.ApplyHeaderOverridesWithContext(req.Context(), req.Header)

	resp, err := s.accountTestSvc.httpUpstream.Do(req, proxyURL, account.ID, account.Concurrency)
	if err != nil {
		return nil, fmt.Errorf("video create request failed: %w", err)
	}
	respBody, readErr := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	_ = resp.Body.Close()
	if readErr != nil {
		return nil, fmt.Errorf("read video create response: %w", readErr)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("video upstream returned %d: %s", resp.StatusCode, truncateStudioRunes(string(respBody), 300))
	}

	if directURL := extractStudioVideoDownloadURL(respBody); directURL != "" && isStudioVideoTerminalSuccess(extractStudioVideoStatus(respBody)) {
		return s.finalizeStudioVideoFromURL(ctx, account, proxyURL, "", upstreamModel, directURL)
	}

	taskID := firstNonEmpty(
		strings.TrimSpace(gjson.GetBytes(respBody, "id").String()),
		strings.TrimSpace(gjson.GetBytes(respBody, "data.id").String()),
		strings.TrimSpace(gjson.GetBytes(respBody, "task_id").String()),
		strings.TrimSpace(gjson.GetBytes(respBody, "request_id").String()),
	)
	if taskID == "" {
		return nil, fmt.Errorf("video upstream response missing task id: %s", truncateStudioRunes(string(respBody), 300))
	}
	if err := validateUpstreamPathSegment("video task ID", taskID); err != nil {
		return nil, err
	}

	statusURL := strings.TrimRight(buildOpenAIEndpointURL(normalizedBase, "/v1/videos"), "/") + "/" + url.PathEscape(taskID)
	contentURL := statusURL + "/content"
	started := time.Now()
	pollErrors := 0
	for {
		if err := sleepStudioPoll(ctx, started); err != nil {
			return nil, err
		}
		sReq, err := http.NewRequestWithContext(WithHTTPUpstreamRedirectsDisabled(ctx), http.MethodGet, statusURL, nil)
		if err != nil {
			return nil, err
		}
		sReq = sReq.WithContext(WithHTTPUpstreamProfile(sReq.Context(), HTTPUpstreamProfileOpenAI))
		sReq.Header.Set("Authorization", "Bearer "+authToken)
		sReq.Header.Set("Accept", "application/json")
		applyOpenAIAPIKeyIdentityHeaders(sReq.Header, account, account.GetOpenAIUserAgent())
		account.ApplyHeaderOverridesWithContext(sReq.Context(), sReq.Header)

		sResp, doErr := s.accountTestSvc.httpUpstream.Do(sReq, proxyURL, account.ID, account.Concurrency)
		if doErr != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			pollErrors++
			if pollErrors >= imageStudioMaxPollErrors {
				return nil, fmt.Errorf("video status poll failed after %d retries: %w", pollErrors, doErr)
			}
			continue
		}
		sBody, _ := io.ReadAll(io.LimitReader(sResp.Body, 16<<20))
		_ = sResp.Body.Close()
		if sResp.StatusCode >= 500 || sResp.StatusCode == http.StatusTooManyRequests {
			pollErrors++
			if pollErrors >= imageStudioMaxPollErrors {
				return nil, fmt.Errorf("video status returned %d: %s", sResp.StatusCode, truncateStudioRunes(string(sBody), 300))
			}
			continue
		}
		if sResp.StatusCode >= 400 {
			return nil, fmt.Errorf("video status returned %d: %s", sResp.StatusCode, truncateStudioRunes(string(sBody), 300))
		}
		pollErrors = 0

		st := extractStudioVideoStatus(sBody)
		if isStudioVideoTerminalFailure(st) {
			return nil, fmt.Errorf("video generation failed: %s", extractStudioVideoError(sBody, st))
		}
		if isStudioVideoTerminalSuccess(st) {
			if directURL := extractStudioVideoDownloadURL(sBody); directURL != "" && !strings.HasSuffix(strings.TrimRight(directURL, "/"), "/videos/"+taskID) {
				if res, dlErr := s.finalizeStudioVideoFromURL(ctx, account, proxyURL, "", upstreamModel, directURL); dlErr == nil {
					return res, nil
				}
			}
			return s.finalizeStudioVideoFromURL(ctx, account, proxyURL, "Bearer "+authToken, upstreamModel, contentURL)
		}
	}
}

func (s *AdminImageStudioService) generateVideoViaGrok(
	ctx context.Context,
	account *Account,
	modelID, prompt, aspectRatio, resolution string,
	duration int,
	refs []studioBinaryRef,
) (*studioAccountRunResult, error) {
	if s.accountTestSvc == nil || s.accountTestSvc.grokTokenProvider == nil || s.accountTestSvc.httpUpstream == nil {
		return nil, errors.New("grok token provider is not configured")
	}
	authToken, err := s.accountTestSvc.grokTokenProvider.GetAccessToken(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain grok token: %w", err)
	}
	hasSource := len(refs) > 0
	effectiveModel := NormalizeGrokMediaModelForEndpoint(GrokMediaEndpointVideosGenerations, account.GetMappedModel(modelID), hasSource)
	if strings.TrimSpace(effectiveModel) == "" {
		effectiveModel = "grok-imagine-video"
	}
	apiURL, err := buildGrokMediaURL(account, s.cfg, GrokMediaEndpointVideosGenerations, "")
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"model":      effectiveModel,
		"prompt":     prompt,
		"duration":   duration,
		"resolution": normalizeStudioVideoResolution(resolution),
	}
	if aspectRatio != "" && aspectRatio != "auto" {
		payload["aspect_ratio"] = aspectRatio
	}
	if hasSource {
		dataURL := "data:" + refs[0].MimeType + ";base64," + base64.StdEncoding.EncodeToString(refs[0].Data)
		payload["image"] = grokMediaImageObject(dataURL)
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	proxyURL := s.accountTestSvc.grokTestProxyURL(account)
	req, err := http.NewRequestWithContext(WithHTTPUpstreamRedirectsDisabled(ctx), http.MethodPost, apiURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, err
	}
	s.accountTestSvc.applyGrokTestRequestHeaders(req, account, authToken, "application/json")
	resp, err := s.accountTestSvc.httpUpstream.Do(req, proxyURL, account.ID, account.Concurrency)
	if err != nil {
		return nil, fmt.Errorf("grok video request failed: %w", err)
	}
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("grok video upstream returned %d: %s", resp.StatusCode, truncateStudioRunes(string(respBody), 300))
	}

	if directURL := extractStudioVideoDownloadURL(respBody); directURL != "" && isStudioVideoTerminalSuccess(extractStudioVideoStatus(respBody)) {
		return s.finalizeStudioVideoFromURL(ctx, account, proxyURL, "", effectiveModel, directURL)
	}
	requestID := firstNonEmpty(
		strings.TrimSpace(gjson.GetBytes(respBody, "request_id").String()),
		strings.TrimSpace(gjson.GetBytes(respBody, "id").String()),
	)
	if requestID == "" {
		return nil, fmt.Errorf("grok video response missing request_id: %s", truncateStudioRunes(string(respBody), 300))
	}

	statusURL, err := buildGrokMediaURL(account, s.cfg, GrokMediaEndpointVideoStatus, requestID)
	if err != nil {
		return nil, err
	}
	contentURL, err := buildGrokMediaURL(account, s.cfg, GrokMediaEndpointVideoContent, requestID)
	if err != nil {
		return nil, err
	}

	started := time.Now()
	pollErrors := 0
	for {
		if err := sleepStudioPoll(ctx, started); err != nil {
			return nil, err
		}
		sReq, err := http.NewRequestWithContext(WithHTTPUpstreamRedirectsDisabled(ctx), http.MethodGet, statusURL, nil)
		if err != nil {
			return nil, err
		}
		s.accountTestSvc.applyGrokTestRequestHeaders(sReq, account, authToken, "application/json")
		sResp, doErr := s.accountTestSvc.httpUpstream.Do(sReq, proxyURL, account.ID, account.Concurrency)
		if doErr != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			pollErrors++
			if pollErrors >= imageStudioMaxPollErrors {
				return nil, fmt.Errorf("grok video status poll failed: %w", doErr)
			}
			continue
		}
		sBody, _ := io.ReadAll(io.LimitReader(sResp.Body, 16<<20))
		_ = sResp.Body.Close()
		if sResp.StatusCode >= 500 || sResp.StatusCode == http.StatusTooManyRequests {
			pollErrors++
			if pollErrors >= imageStudioMaxPollErrors {
				return nil, fmt.Errorf("grok video status returned %d: %s", sResp.StatusCode, truncateStudioRunes(string(sBody), 300))
			}
			continue
		}
		if sResp.StatusCode >= 400 {
			return nil, fmt.Errorf("grok video status returned %d: %s", sResp.StatusCode, truncateStudioRunes(string(sBody), 300))
		}
		pollErrors = 0

		st := extractStudioVideoStatus(sBody)
		if isStudioVideoTerminalFailure(st) {
			return nil, fmt.Errorf("grok video failed: %s", extractStudioVideoError(sBody, st))
		}
		if isStudioVideoTerminalSuccess(st) {
			if directURL := extractStudioVideoDownloadURL(sBody); directURL != "" {
				if res, dlErr := s.finalizeStudioVideoFromURL(ctx, account, proxyURL, "", effectiveModel, directURL); dlErr == nil {
					return res, nil
				}
			}
			return s.finalizeStudioVideoFromGrokContent(ctx, account, authToken, proxyURL, effectiveModel, contentURL)
		}
	}
}

func (s *AdminImageStudioService) finalizeStudioVideoFromGrokContent(ctx context.Context, account *Account, authToken, proxyURL, upstreamModel, contentURL string) (*studioAccountRunResult, error) {
	req, err := http.NewRequestWithContext(WithHTTPUpstreamRedirectsDisabled(ctx), http.MethodGet, contentURL, nil)
	if err != nil {
		return nil, err
	}
	s.accountTestSvc.applyGrokTestRequestHeaders(req, account, authToken, "video/*, application/octet-stream")
	return s.consumeStudioVideoResponse(ctx, account, proxyURL, upstreamModel, req, true)
}

func (s *AdminImageStudioService) finalizeStudioVideoFromURL(ctx context.Context, account *Account, proxyURL, authHeader, upstreamModel, rawURL string) (*studioAccountRunResult, error) {
	if _, err := s.accountTestSvc.validateUpstreamBaseURL(rawURL); err != nil {
		return nil, fmt.Errorf("invalid video download URL: %w", err)
	}
	req, err := http.NewRequestWithContext(WithHTTPUpstreamRedirectsDisabled(ctx), http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "video/*, application/octet-stream")
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	return s.consumeStudioVideoResponse(ctx, account, proxyURL, upstreamModel, req, true)
}

func (s *AdminImageStudioService) consumeStudioVideoResponse(ctx context.Context, account *Account, proxyURL, upstreamModel string, req *http.Request, allowRedirect bool) (*studioAccountRunResult, error) {
	resp, err := s.accountTestSvc.httpUpstream.Do(req, proxyURL, account.ID, account.Concurrency)
	if err != nil {
		return nil, fmt.Errorf("download video failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if allowRedirect && (resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusSeeOther || resp.StatusCode == http.StatusTemporaryRedirect || resp.StatusCode == http.StatusMovedPermanently || resp.StatusCode == http.StatusPermanentRedirect) {
		loc, locErr := resp.Location()
		if locErr != nil || (loc.Scheme != "https" && loc.Scheme != "http") || loc.Hostname() == "" || loc.User != nil {
			return nil, errors.New("invalid video redirect location")
		}
		if _, err := s.accountTestSvc.validateUpstreamBaseURL(loc.String()); err != nil {
			return nil, fmt.Errorf("video redirect blocked: %w", err)
		}
		// Never forward upstream Authorization headers across redirect.
		nextReq, err := http.NewRequestWithContext(WithHTTPUpstreamRedirectsDisabled(ctx), http.MethodGet, loc.String(), nil)
		if err != nil {
			return nil, err
		}
		nextReq.Header.Set("Accept", "video/*, application/octet-stream")
		return s.consumeStudioVideoResponse(ctx, account, proxyURL, upstreamModel, nextReq, false)
	}
	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("download video returned %d: %s", resp.StatusCode, truncateStudioRunes(string(errBody), 300))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, imageStudioMaxVideoBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read video bytes: %w", err)
	}
	if len(data) == 0 {
		return nil, errors.New("upstream returned empty video")
	}
	if len(data) > imageStudioMaxVideoBytes {
		return nil, errors.New("generated video exceeds 256MB limit")
	}
	ct := resp.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(ct)
	if strings.HasPrefix(mediaType, "application/json") || strings.HasPrefix(mediaType, "text/html") {
		return nil, fmt.Errorf("unexpected video content type %s: %s", mediaType, truncateStudioRunes(string(data), 300))
	}
	return &studioAccountRunResult{
		UpstreamModel: upstreamModel,
		Outputs: []studioRawOutput{{
			MimeType: normalizeStudioVideoMime(mediaType, data),
			Data:     data,
		}},
	}, nil
}

func sleepStudioPoll(ctx context.Context, started time.Time) error {
	interval := 3 * time.Second
	if time.Since(started) > 30*time.Second {
		interval = 5 * time.Second
	}
	timer := time.NewTimer(interval)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func extractStudioVideoStatus(body []byte) string {
	return strings.ToLower(strings.TrimSpace(firstNonEmpty(
		gjson.GetBytes(body, "status").String(),
		gjson.GetBytes(body, "data.status").String(),
		gjson.GetBytes(body, "state").String(),
	)))
}

func isStudioVideoTerminalSuccess(st string) bool {
	return slices.Contains([]string{"completed", "succeeded", "done", "success"}, st)
}

func isStudioVideoTerminalFailure(st string) bool {
	return slices.Contains([]string{"failed", "error", "canceled", "cancelled", "expired"}, st)
}

func extractStudioVideoError(body []byte, fallback string) string {
	msg := firstNonEmpty(
		strings.TrimSpace(gjson.GetBytes(body, "error.message").String()),
		strings.TrimSpace(gjson.GetBytes(body, "error").String()),
		strings.TrimSpace(gjson.GetBytes(body, "fail_reason").String()),
		strings.TrimSpace(gjson.GetBytes(body, "message").String()),
	)
	if msg == "" {
		return fallback
	}
	return truncateStudioRunes(msg, 300)
}

func extractStudioVideoDownloadURL(body []byte) string {
	for _, path := range []string{
		"video.url", "video_url", "download_url", "output.video_url",
		"data.video.url", "data.video_url", "data.url", "data.0.url",
		"assets.video", "url",
	} {
		v := strings.TrimSpace(gjson.GetBytes(body, path).String())
		if strings.HasPrefix(v, "https://") || strings.HasPrefix(v, "http://") {
			return v
		}
	}
	return ""
}

// ReadLocalAsset resolves a validated local studio asset path and metadata for trusted internal callers (e.g. Telegram bot).
func (s *AdminImageStudioService) ReadLocalAsset(localKey string) (string, string, int64, error) {
	fullPath, err := s.resolveSafeLocalPath(strings.TrimSpace(localKey))
	if err != nil {
		return "", "", 0, ErrImageStudioAssetForbidden
	}
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		return "", "", 0, ErrImageStudioAssetNotFound
	}
	return fullPath, studioMimeFromPath(fullPath), info.Size(), nil
}

// SignAssetPublicURL returns the public or signed relative URL for an asset.
func (s *AdminImageStudioService) SignAssetPublicURL(asset ImageStudioAsset) string {
	return s.assetPublicURL(asset)
}

func studioMimeFromPath(fullPath string) string {
	lower := strings.ToLower(fullPath)
	switch {
	case strings.HasSuffix(lower, ".mp4"):
		return "video/mp4"
	case strings.HasSuffix(lower, ".webm"):
		return "video/webm"
	case strings.HasSuffix(lower, ".mov"):
		return "video/quicktime"
	case strings.HasSuffix(lower, ".png"):
		return "image/png"
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(lower, ".webp"):
		return "image/webp"
	case strings.HasSuffix(lower, ".gif"):
		return "image/gif"
	}
	if m := mime.TypeByExtension(filepath.Ext(lower)); m != "" {
		return m
	}
	return "application/octet-stream"
}
