package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const codexAccountIdentityNamespaceVersion = "v1"

const codexAccountIdentitySourceContextKey = "openai_codex_account_identity_source"

// prepareCodexAccountIdentitySource resolves credential shadows once per selected
// attempt. The handler reuses gin.Context across failover attempts, so every entry
// point overwrites the staged source before projecting outbound identity.
func (s *OpenAIGatewayService) prepareCodexAccountIdentitySource(ctx context.Context, c *gin.Context, account *Account) (*Account, error) {
	source := account
	if account != nil && account.IsShadow() {
		resolved, err := resolveCredentialAccount(ctx, s.accountRepo, account)
		if err != nil {
			return nil, err
		}
		source = resolved
	}
	if c != nil {
		c.Set(codexAccountIdentitySourceContextKey, source)
	}
	return source, nil
}

func codexAccountIdentitySource(c *gin.Context, fallback *Account) *Account {
	if c != nil {
		if staged, ok := c.Get(codexAccountIdentitySourceContextKey); ok {
			if source, ok := staged.(*Account); ok && source != nil {
				return source
			}
		}
	}
	return fallback
}

// codexClientSessionID returns the client's own session header, before any
// outbound rewrite.
func codexClientSessionID(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	return extractClientSessionID(c.Request.Header)
}

// codexAccountIdentityNamespace returns a stable, credential-scoped namespace.
// Multiple local rows that use the same ChatGPT account intentionally share the
// same namespace. Setup tokens use an irreversible bearer fingerprint because
// they have no refresh lifecycle or imported account metadata. Refreshable OAuth
// otherwise falls back only to a persistent fingerprint seed: local row IDs are
// deployment-relative and must never become upstream identity.
func codexAccountIdentityNamespace(account *Account) string {
	if account != nil && account.AuthConnectionID != "" {
		return "connection:" + account.AuthConnectionID
	}
	if account == nil || !account.IsOpenAIOAuthLike() {
		return ""
	}
	if upstreamAccountID := strings.TrimSpace(account.GetChatGPTAccountID()); upstreamAccountID != "" {
		if upstreamUserID := strings.TrimSpace(account.GetCredential("chatgpt_user_id")); upstreamUserID != "" {
			return "chatgpt:" + upstreamAccountID + ":user:" + upstreamUserID
		}
		return "chatgpt:" + upstreamAccountID
	}
	if seed, ok := codexFingerprintSeed(account.Extra); ok {
		return "seed:" + seed
	}
	if account.Type == AccountTypeSetupToken {
		if token := strings.TrimSpace(account.GetOpenAIAccessToken()); token != "" {
			sum := sha256.Sum256([]byte("openai-setup-token:" + token))
			return fmt.Sprintf("setup-token:%x", sum[:16])
		}
	}
	return ""
}

// isolateOpenAIUpstreamSessionID preserves the existing API-key isolation while
// adding the selected OAuth credential namespace. A scheduler failover therefore
// cannot send the same session/conversation identity through two upstream accounts.
func isolateOpenAIUpstreamSessionID(apiKeyID int64, account *Account, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	namespace := codexAccountIdentityNamespace(account)
	if namespace == "" {
		return isolateOpenAISessionID(apiKeyID, raw)
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("u%d:a%s:%s", apiKeyID, namespace, raw)))
	return fmt.Sprintf("%x", sum[:8])
}

func scopeCodexAccountIdentityValue(account *Account, apiKeyID int64, kind, raw string) string {
	raw = strings.TrimSpace(raw)
	namespace := codexAccountIdentityNamespace(account)
	if raw == "" || namespace == "" {
		return raw
	}
	return deriveStableUUIDv4(fmt.Sprintf(
		"sub2api:codex-account-identity:%s:user:%d:account:%s:kind:%s:value:%s",
		codexAccountIdentityNamespaceVersion,
		apiKeyID,
		namespace,
		kind,
		raw,
	))
}

// Official Codex reuses one thread UUID across identity carriers: a root turn
// sends session-id == thread-id == x-client-request-id == prompt_cache_key,
// child turns name their parent through x-codex-parent-thread-id, and the
// window id is "{thread_id}:{n}" (codex-rs codex-api/src/endpoint/responses.rs,
// core/src/session/mod.rs). Thread-valued fields therefore share one scoping
// kind, so values that are equal on the client stay equal upstream.
const (
	codexAccountIdentityKindThread = "session"
	codexAccountIdentityKindWindow = "window"
)

var codexAccountIdentityFields = []struct {
	name string
	kind string
}{
	{name: "installation_id", kind: "installation"},
	{name: "x-codex-installation-id", kind: "installation"},
	{name: "session_id", kind: codexAccountIdentityKindThread},
	{name: "session-id", kind: codexAccountIdentityKindThread},
	{name: "thread_id", kind: codexAccountIdentityKindThread},
	{name: "thread-id", kind: codexAccountIdentityKindThread},
	{name: "x-client-request-id", kind: codexAccountIdentityKindThread},
	{name: "parent_thread_id", kind: codexAccountIdentityKindThread},
	{name: codexParentThreadIDHeader, kind: codexAccountIdentityKindThread},
	{name: "forked_from_thread_id", kind: codexAccountIdentityKindThread},
	{name: "turn_id", kind: "turn"},
	{name: "turn-id", kind: "turn"},
	{name: "parent_turn_id", kind: "turn"},
	{name: "root_turn_id", kind: "turn"},
	{name: "window_id", kind: codexAccountIdentityKindWindow},
	{name: "x-codex-window-id", kind: codexAccountIdentityKindWindow},
}

// scopeCodexAccountIdentityField scopes one identity value. Window ids keep the
// official "{thread_id}:{n}" shape with the thread part scoped like thread-id;
// any other window value is scoped as an opaque string.
func scopeCodexAccountIdentityField(account *Account, apiKeyID int64, kind, raw string) string {
	if kind == codexAccountIdentityKindWindow {
		raw = strings.TrimSpace(raw)
		if idx := strings.LastIndexByte(raw, ':'); idx > 0 && isASCIIDigits(raw[idx+1:]) {
			return scopeCodexAccountIdentityValue(account, apiKeyID, codexAccountIdentityKindThread, raw[:idx]) + raw[idx:]
		}
	}
	return scopeCodexAccountIdentityValue(account, apiKeyID, kind, raw)
}

func isASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// codexUpstreamSessionID derives the outbound session-id from a client session
// or prompt cache key. With a credential namespace it matches the scoped body
// prompt_cache_key, as official Codex sends the same value in both places;
// otherwise it keeps the per-API-key isolation. Both forms are UUID-shaped like
// the thread ids the official client sends.
func codexUpstreamSessionID(apiKeyID int64, account *Account, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if codexAccountIdentityNamespace(account) != "" {
		return scopeCodexAccountIdentityValue(account, apiKeyID, codexAccountIdentityKindThread, raw)
	}
	return deriveStableUUIDv4("sub2api:codex-session-id:" + isolateOpenAISessionID(apiKeyID, raw))
}

// codexClientSessionHeaders are the client-supplied session headers that
// applyCodexSessionHeaders projects; harvest-pinned requests drop them.
var codexClientSessionHeaders = []string{"session-id", "thread-id", "x-client-request-id", openAISubagentHeader, codexParentThreadIDHeader}

func deleteCodexClientSessionHeaders(h http.Header) {
	for _, name := range codexClientSessionHeaders {
		h.Del(name)
	}
}

// applyCodexSessionHeaders writes the session header set of current official
// Codex (session-id, thread-id, x-client-request-id). The legacy underscore
// session_id / conversation_id headers are no longer sent by the official client
// and are removed. Values already present (client headers after account scoping
// or fingerprint convergence) win; sessionID only fills a missing session-id,
// and a root turn uses its session as thread and request id.
func applyCodexSessionHeaders(h http.Header, sessionID string) {
	if h == nil {
		return
	}
	h.Del("session_id")
	h.Del("conversation_id")
	if strings.TrimSpace(h.Get("session-id")) == "" && strings.TrimSpace(sessionID) != "" {
		h.Set("session-id", strings.TrimSpace(sessionID))
	}
	if strings.TrimSpace(h.Get("thread-id")) == "" {
		if session := strings.TrimSpace(h.Get("session-id")); session != "" {
			h.Set("thread-id", session)
		}
	}
	if strings.TrimSpace(h.Get("x-client-request-id")) == "" {
		if thread := strings.TrimSpace(h.Get("thread-id")); thread != "" {
			h.Set("x-client-request-id", thread)
		}
	}
}

func applyCodexAccountIdentityFields(values map[string]any, account *Account, apiKeyID int64) bool {
	if values == nil || codexAccountIdentityNamespace(account) == "" {
		return false
	}
	changed := false
	for _, field := range codexAccountIdentityFields {
		raw, ok := values[field.name].(string)
		if !ok || strings.TrimSpace(raw) == "" {
			continue
		}
		next := scopeCodexAccountIdentityField(account, apiKeyID, field.kind, raw)
		if next != raw {
			values[field.name] = next
			changed = true
		}
	}
	return changed
}

func applyCodexAccountIdentityEmbeddedMetadata(values map[string]any, account *Account, apiKeyID int64) bool {
	raw, ok := values[openAIWSTurnMetadataHeader].(string)
	if !ok || strings.TrimSpace(raw) == "" {
		return false
	}
	metadata := map[string]any{}
	if err := decodeOpenAIJSONUseNumber([]byte(raw), &metadata); err != nil || metadata == nil {
		return false
	}
	if !applyCodexAccountIdentityFields(metadata, account, apiKeyID) {
		return false
	}
	rebuilt, err := marshalCodexTurnMetadata(metadata)
	if err != nil {
		return false
	}
	values[openAIWSTurnMetadataHeader] = string(rebuilt)
	return true
}

// codexPromptCacheKeyKind scopes a prompt_cache_key that names the client's
// session in the session namespace, so it stays equal to the scoped session.
// Codex derives the key from its session-id header, which matches
// client_metadata.session_id except on an ephemeral fork such as thread/sample:
// the fork names itself in the metadata but keeps its parent's header and key.
func codexPromptCacheKeyKind(promptCacheKey, bodySessionID string, clientSessionIDs ...string) string {
	for _, sessionID := range append([]string{bodySessionID}, clientSessionIDs...) {
		if strings.TrimSpace(sessionID) != "" && promptCacheKey == sessionID {
			return codexAccountIdentityKindThread
		}
	}
	return "prompt-cache"
}

func applyCodexAccountIdentityClientMetadataMap(requestBody map[string]any, account *Account, apiKeyID int64, clientSessionIDs ...string) bool {
	if requestBody == nil || codexAccountIdentityNamespace(account) == "" {
		return false
	}
	changed := applyCodexAccountIdentitySectionMap(requestBody, account, apiKeyID, clientSessionIDs...)
	if response, ok := requestBody["response"].(map[string]any); ok {
		if applyCodexAccountIdentitySectionMap(response, account, apiKeyID, clientSessionIDs...) {
			changed = true
		}
	}
	return changed
}

func applyCodexAccountIdentitySectionMap(requestBody map[string]any, account *Account, apiKeyID int64, clientSessionIDs ...string) bool {
	if requestBody == nil || codexAccountIdentityNamespace(account) == "" {
		return false
	}
	changed := false
	clientMetadata, _ := requestBody["client_metadata"].(map[string]any)
	originalBodySessionID := ""
	if clientMetadata != nil {
		originalBodySessionID, _ = clientMetadata["session_id"].(string)
		if applyCodexAccountIdentityFields(clientMetadata, account, apiKeyID) {
			changed = true
		}
		if applyCodexAccountIdentityEmbeddedMetadata(clientMetadata, account, apiKeyID) {
			changed = true
		}
	}
	if raw, ok := requestBody["prompt_cache_key"].(string); ok && strings.TrimSpace(raw) != "" {
		kind := codexPromptCacheKeyKind(raw, originalBodySessionID, clientSessionIDs...)
		next := scopeCodexAccountIdentityValue(account, apiKeyID, kind, raw)
		if next != raw {
			requestBody["prompt_cache_key"] = next
			changed = true
		}
	}
	return changed
}

// applyCodexAccountIdentityClientMetadataRaw scopes only the small identity
// subobjects with gjson/sjson. The passthrough hot path never unmarshals the
// potentially multi-megabyte request body.
func applyCodexAccountIdentityClientMetadataRaw(body []byte, account *Account, apiKeyID int64, clientSessionIDs ...string) ([]byte, bool, error) {
	if len(body) == 0 || codexAccountIdentityNamespace(account) == "" {
		return body, false, nil
	}
	root := parseRawJSONView(body)
	if !root.IsObject() {
		return body, false, nil
	}

	next := body
	changed := false
	for _, prefix := range []string{"", "response."} {
		originalBodySessionID := ""
		if cm := root.Get(prefix + "client_metadata"); cm.IsObject() {
			clientMetadata := map[string]any{}
			if err := decodeOpenAIJSONUseNumber([]byte(cm.Raw), &clientMetadata); err != nil {
				return body, false, fmt.Errorf("decode client_metadata for account identity: %w", err)
			}
			originalBodySessionID, _ = clientMetadata["session_id"].(string)
			metadataChanged := applyCodexAccountIdentityFields(clientMetadata, account, apiKeyID)
			if applyCodexAccountIdentityEmbeddedMetadata(clientMetadata, account, apiKeyID) {
				metadataChanged = true
			}
			if metadataChanged {
				raw, err := json.Marshal(clientMetadata)
				if err != nil {
					return body, false, fmt.Errorf("encode account-scoped client_metadata: %w", err)
				}
				var setErr error
				next, setErr = sjson.SetRawBytes(next, prefix+"client_metadata", raw)
				if setErr != nil {
					return body, false, fmt.Errorf("splice account-scoped client_metadata: %w", setErr)
				}
				changed = true
			}
		}
		if promptCacheKey := root.Get(prefix + "prompt_cache_key"); promptCacheKey.Type == gjson.String && strings.TrimSpace(promptCacheKey.String()) != "" {
			raw := promptCacheKey.String()
			kind := codexPromptCacheKeyKind(raw, originalBodySessionID, clientSessionIDs...)
			scoped := scopeCodexAccountIdentityValue(account, apiKeyID, kind, raw)
			if scoped != raw {
				rewritten, err := sjson.SetBytes(next, prefix+"prompt_cache_key", scoped)
				if err != nil {
					return body, false, fmt.Errorf("splice account-scoped prompt_cache_key: %w", err)
				}
				next = rewritten
				changed = true
			}
		}
	}
	return next, changed, nil
}

func applyCodexAccountIdentityHeaders(headers http.Header, account *Account, apiKeyID int64) {
	if headers == nil || codexAccountIdentityNamespace(account) == "" {
		return
	}
	for _, field := range codexAccountIdentityFields {
		// Underscore session/conversation headers are rebuilt separately from the
		// prompt cache key by each request builder.
		if field.name == "session_id" {
			continue
		}
		raw := strings.TrimSpace(headers.Get(field.name))
		if raw != "" {
			headers.Set(field.name, scopeCodexAccountIdentityField(account, apiKeyID, field.kind, raw))
		}
	}
	if raw := strings.TrimSpace(headers.Get(openAIWSTurnMetadataHeader)); raw != "" {
		metadata := map[string]any{}
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&metadata); err == nil && metadata != nil && applyCodexAccountIdentityFields(metadata, account, apiKeyID) {
			if rebuilt, err := marshalCodexTurnMetadata(metadata); err == nil {
				headers.Set(openAIWSTurnMetadataHeader, string(rebuilt))
			}
		}
	}
}
