package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

type requestTimezoneEgressKey struct{}

type requestTimezoneBinding struct {
	service *OpenAIGatewayService
	account *Account
}

type egressTimezoneEntry struct {
	name    string
	expires time.Time // refresh after this
	// staleUntil bounds serving name while refreshes fail or are pending.
	staleUntil time.Time
}

// Cache by complete egress identity, including credentials used by rotating
// proxies. A different account proxy, ticket exit or fallback gets a new key.
//
// Only the first request of an egress waits for the probe. Once a result exists,
// an expired entry is served while one background probe refreshes it, because a
// probe through a slow proxy would otherwise add up to egressTimezoneProbeTimeout
// to the first token of a live request every time the entry expires.
const (
	egressTimezoneProbeTimeout = 3 * time.Second
	egressTimezoneTTL          = time.Minute
	egressTimezoneFailureTTL   = 15 * time.Second
	// egressTimezoneMaxStale bounds how long an idle egress keeps a timezone that
	// was never reconfirmed; past it the next request waits for a fresh probe.
	egressTimezoneMaxStale = 10 * time.Minute
)

type openAIRequestTimezoneEgress struct {
	mu      sync.Mutex
	entries map[[32]byte]egressTimezoneEntry
	flight  singleflight.Group
}

func (s *OpenAIGatewayService) withRequestTimezoneEgress(ctx context.Context, account *Account) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if s == nil || account == nil || !account.IsOpenAI() {
		return ctx
	}
	return context.WithValue(ctx, requestTimezoneEgressKey{}, &requestTimezoneBinding{s, account})
}

func (b *requestTimezoneBinding) enabled(ctx context.Context) bool {
	return b != nil && b.service.settingService.GetOpenAIRequestTimezoneEnabled(ctx, false) &&
		b.service.settingService.GetOpenAIRequestTimezoneAuto(ctx, false)
}

func (s *OpenAIGatewayService) egressRequestTimezone(ctx context.Context, proxy string) string {
	return s.requestTimezoneEgress.resolve(ctx, s.requestTimezoneProber, proxy)
}

func (cache *openAIRequestTimezoneEgress) resolve(ctx context.Context, prober ProxyExitInfoProber, proxy string) string {
	if prober == nil || ctx.Err() != nil {
		return ""
	}
	key := sha256.Sum256([]byte(proxy))
	// A failed probe has nothing worth waiting for again: keep serving "" (the
	// request stays unchanged) until a background probe succeeds.
	lookup := func() (entry egressTimezoneEntry, fresh, usable bool) {
		cache.mu.Lock()
		defer cache.mu.Unlock()
		entry, ok := cache.entries[key]
		now := time.Now()
		return entry, ok && now.Before(entry.expires), ok && (entry.name == "" || now.Before(entry.staleUntil))
	}
	cached, fresh, usable := lookup()
	if fresh {
		return cached.name
	}
	result := cache.flight.DoChan(string(key[:]), func() (any, error) {
		previous, fresh, previousUsable := lookup()
		if fresh {
			return previous.name, nil
		}
		probeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), egressTimezoneProbeTimeout)
		defer cancel()
		info, _, err := prober.ProbeProxy(probeCtx, proxy)
		now := time.Now()
		next := egressTimezoneEntry{expires: now.Add(egressTimezoneFailureTTL)}
		if err == nil && info != nil && net.ParseIP(info.IP) != nil && isAllowedOpenAIRequestTimezone(info.Timezone) {
			next = egressTimezoneEntry{name: info.Timezone, expires: now.Add(egressTimezoneTTL), staleUntil: now.Add(egressTimezoneTTL + egressTimezoneMaxStale)}
		} else if previousUsable && previous.name != "" {
			// One failed refresh does not disprove the last confirmed timezone.
			next.name, next.staleUntil = previous.name, previous.staleUntil
		}
		cache.mu.Lock()
		if cache.entries == nil {
			cache.entries = make(map[[32]byte]egressTimezoneEntry)
		}
		if len(cache.entries) >= 512 {
			// Evict expired entries first; bound memory even for short-lived exits.
			for k, v := range cache.entries {
				if time.Now().After(v.expires) {
					delete(cache.entries, k)
				}
			}
			if len(cache.entries) >= 512 {
				for k := range cache.entries {
					delete(cache.entries, k)
					break
				}
			}
		}
		cache.entries[key] = next
		cache.mu.Unlock()
		return next.name, nil
	})
	if usable {
		return cached.name
	}
	select {
	case <-ctx.Done():
		return ""
	case r := <-result:
		name, _ := r.Val.(string)
		return name
	}
}

func rewriteRequestTimezoneHeaders(headers http.Header, timezone string) {
	// Only replace timezone headers already supplied by the client or account.
	// Do not invent protocol fields or change language preferences.
	for key := range headers {
		switch http.CanonicalHeaderKey(key) {
		case "Oai-Client-Timezone", "X-Openai-Timezone", "X-Timezone":
			headers[key] = []string{timezone}
		}
	}
}

// BindOpenAIRequestTimezone runs after the HTTP transport selects its actual
// proxy, including regional routing and runtime fallback. It never mutates the
// caller's request, so retries start from the original timezone values.
func BindOpenAIRequestTimezone(req *http.Request, proxy string) (*http.Request, error) {
	var err error
	req, err = BindAccountRequestTimezone(req, proxy)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return req, nil
	}
	b, _ := req.Context().Value(requestTimezoneEgressKey{}).(*requestTimezoneBinding)
	if !b.enabled(req.Context()) {
		return req, nil
	}
	name := b.service.egressRequestTimezone(req.Context(), proxy)
	if name == "" {
		return req, nil
	}
	clone := req.Clone(req.Context())
	rewriteRequestTimezoneHeaders(clone.Header, name)
	// A rebuilt/explicitly preserved task already has a verified input and
	// tools snapshot. Keep that body at the physical transport boundary;
	// automatic egress timezone still applies to the header metadata.
	if openAIAgentRecoveryPreservesHistory(req.Context()) {
		return clone, nil
	}
	contentType := headerValueCI(req.Header, "Content-Type")
	if req.GetBody == nil || (contentType != "" && !strings.HasPrefix(strings.ToLower(contentType), "application/json")) {
		return clone, nil
	}
	reader, err := req.GetBody()
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		return nil, err
	}
	body = normalizeOpenAIRequestLocaleTimezone(req.Context(), b.account, body, "http", name)
	clone.Body = &requestTimezoneBody{Reader: bytes.NewReader(body), original: req.Body}
	clone.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(body)), nil }
	clone.ContentLength = int64(len(body))
	deleteHeaderCI(clone.Header, "Content-Length")
	return clone, nil
}

type requestTimezoneBody struct {
	io.Reader
	original io.Closer
}

func (b *requestTimezoneBody) Close() error {
	if b.original != nil {
		return b.original.Close()
	}
	return nil
}

// Keep the timezone headers alongside the existing client header allowlist only
// while timezone binding is enabled. No header is invented when none is sent.
func (s *OpenAIGatewayService) requestTimezoneHeaders(ctx context.Context, account *Account, source, target http.Header) {
	if s == nil || account == nil || !account.IsOpenAI() || !s.settingService.GetOpenAIRequestTimezoneEnabled(ctx, false) {
		return
	}
	for key, values := range source {
		switch http.CanonicalHeaderKey(key) {
		case "Oai-Client-Timezone", "X-Openai-Timezone", "X-Timezone":
			if target.Get(key) == "" {
				target[http.CanonicalHeaderKey(key)] = append([]string(nil), values...)
			}
		}
	}
	if !s.settingService.GetOpenAIRequestTimezoneAuto(ctx, false) {
		rewriteRequestTimezoneHeaders(target, account.OpenAIRequestTimezone())
	}
}
