package usagetrace

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCollectorMultipartAndOpenAIImageResponseSanitization(t *testing.T) {
	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x01, 0x02, 0x03}
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	require.NoError(t, mw.WriteField("model", "gpt-image-2.6-sunburst"))
	require.NoError(t, mw.WriteField("prompt", "保持万圣节机能外套敞开"))
	require.NoError(t, mw.WriteField("input_fidelity", "high"))
	hdr := textproto.MIMEHeader{}
	hdr.Set("Content-Disposition", `form-data; name="image"; filename="ref_1.png"`)
	hdr.Set("Content-Type", "image/png")
	part, err := mw.CreatePart(hdr)
	require.NoError(t, err)
	_, err = part.Write(pngBytes)
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	inReq, err := http.NewRequest(http.MethodPost, "http://localhost/v1/images/edits", bytes.NewReader(mp.Bytes()))
	require.NoError(t, err)
	inReq.Header.Set("Content-Type", mw.FormDataContentType())

	collector := NewCollector()
	collector.ObserveInboundHTTP(inReq)
	_, err = io.ReadAll(inReq.Body)
	require.NoError(t, err)
	require.NoError(t, inReq.Body.Close())

	upReq, err := http.NewRequest(http.MethodPost, "https://upstream.example/v1/images/edits?key=secret-123", bytes.NewReader(mp.Bytes()))
	require.NoError(t, err)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	observeResp := collector.ObserveUpstreamRequest(upReq)
	_, err = io.ReadAll(upReq.Body)
	require.NoError(t, err)
	require.NoError(t, upReq.Body.Close())

	bigB64 := base64.StdEncoding.EncodeToString(bytes.Repeat(pngBytes, 30))
	respJSON, err := json.Marshal(map[string]any{
		"data": []map[string]any{
			{
				"b64_json":       bigB64,
				"revised_prompt": "Keep the Halloween jacket open",
			},
		},
		"api_key": "should-be-redacted",
	})
	require.NoError(t, err)
	upResp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(respJSON)),
	}
	observeResp(upResp, nil)
	_, err = io.ReadAll(upResp.Body)
	require.NoError(t, err)
	require.NoError(t, upResp.Body.Close())

	rec := collector.BuildRecord(UsageLogMeta{
		UsageLogID:    88,
		RequestID:     "req-88",
		Model:         "gpt-image-2.6-sunburst",
		UpstreamModel: "gpt-image-2.6-sunburst",
	})
	require.NotNil(t, rec)
	require.Equal(t, int64(88), rec.UsageLogID)
	require.Equal(t, "保持万圣节机能外套敞开", rec.Prompt)
	require.Equal(t, "Keep the Halloween jacket open", rec.ResponseText)
	require.Contains(t, rec.UpstreamURL, "key=%5Bredacted%5D")
	require.NotContains(t, rec.UpstreamURL, "secret-123")
	require.NotContains(t, string(rec.UpstreamResponse), bigB64)
	require.Contains(t, string(rec.UpstreamResponse), "[base64 image/png omitted")
	require.Contains(t, string(rec.UpstreamResponse), `"[redacted]"`)
	require.Len(t, rec.MediaAssets, 2)
	require.Equal(t, "reference", rec.MediaAssets[0].Role)
	require.Equal(t, "output", rec.MediaAssets[1].Role)
	require.Nil(t, collector.BuildRecord(UsageLogMeta{UsageLogID: 88}), "second build must be deduplicated")
}

func TestCollectorSSEChatStreamSummary(t *testing.T) {
	inBody := `{"model":"gpt-5.4","stream":true,"messages":[{"role":"user","content":"Hello world"}]}`
	inReq, err := http.NewRequest(http.MethodPost, "http://localhost/v1/chat/completions", strings.NewReader(inBody))
	require.NoError(t, err)
	inReq.Header.Set("Content-Type", "application/json")

	collector := NewCollector()
	collector.ObserveInboundHTTP(inReq)
	_, _ = io.ReadAll(inReq.Body)
	_ = inReq.Body.Close()

	upReq, err := http.NewRequest(http.MethodPost, "https://api.openai.com/v1/chat/completions", strings.NewReader(inBody))
	require.NoError(t, err)
	upReq.Header.Set("Content-Type", "application/json")
	observeResp := collector.ObserveUpstreamRequest(upReq)
	_, _ = io.ReadAll(upReq.Body)
	_ = upReq.Body.Close()

	ssePayload := strings.Join([]string{
		`data: {"id":"1","model":"gpt-5.4","choices":[{"delta":{"content":"Hi "}}]}`,
		`data: {"id":"1","model":"gpt-5.4","choices":[{"delta":{"content":"there!"}}]}`,
		`data: {"id":"1","model":"gpt-5.4","choices":[],"usage":{"prompt_tokens":10,"completion_tokens":2}}`,
		`data: [DONE]`,
		"",
	}, "\n")
	upResp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(strings.NewReader(ssePayload)),
	}
	observeResp(upResp, nil)
	_, _ = io.ReadAll(upResp.Body)
	_ = upResp.Body.Close()

	rec := collector.BuildRecord(UsageLogMeta{UsageLogID: 99, RequestID: "req-99", Model: "gpt-5.4"})
	require.NotNil(t, rec)
	require.Equal(t, "Hello world", rec.Prompt)
	require.Equal(t, "Hi there!", rec.ResponseText)
	require.Contains(t, string(rec.UpstreamResponse), `"stream":true`)
	require.Contains(t, string(rec.UpstreamResponse), `"assembled_text":"Hi there!"`)
}

func TestCollectorDecodedInboundAndReplayableGetBodyForGrokResponses(t *testing.T) {
	// Simulate compressed client inbound bytes on req.Body followed by decoded body callback,
	// plus an upstream request whose Body is closed unread (as upstreamRequestCompressionTransport does).
	rawCompressed := []byte{0x1f, 0x8b, 0x08, 0x00, 0xde, 0xad, 0xbe, 0xef}
	decodedInbound := []byte(`{"model":"grok-4.5","stream":true,"input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"Explain quantum tunneling briefly"}]}]}`)
	rewrittenInbound := []byte(`{"model":"rewritten-model","input":"should not overwrite original"}`)

	inReq, err := http.NewRequest(http.MethodPost, "http://localhost/v1/responses", bytes.NewReader(rawCompressed))
	require.NoError(t, err)
	inReq.Header.Set("Content-Type", "application/json")
	inReq.Header.Set("Content-Encoding", "gzip")

	collector := NewCollector()
	collector.ObserveInboundHTTP(inReq)
	_, _ = io.ReadAll(inReq.Body)
	_ = inReq.Body.Close()
	collector.ObserveDecodedInbound(decodedInbound, "application/json")
	collector.ObserveDecodedInbound(rewrittenInbound, "application/json")

	upstreamJSON := []byte(`{"model":"grok-4.5","stream":true,"input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"Explain quantum tunneling briefly"}]}]}`)
	upReq, err := http.NewRequest(http.MethodPost, "https://api.x.ai/v1/responses", bytes.NewReader(upstreamJSON))
	require.NoError(t, err)
	upReq.Header.Set("Content-Type", "application/json")
	require.NotNil(t, upReq.GetBody)
	observeResp := collector.ObserveUpstreamRequest(upReq)
	// Deliberately close upReq.Body without reading it (mimics zstd compression transport).
	_ = upReq.Body.Close()

	ssePayload := strings.Join([]string{
		`event: response.completed`,
		`data: {"type":"response.completed","response":{"model":"grok-4.5","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Particles can pass through energy barriers."}]}],"usage":{"input_tokens":12,"output_tokens":9}}}`,
		"",
	}, "\n")
	upResp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream; charset=utf-8"}},
		Body:       io.NopCloser(strings.NewReader(ssePayload)),
	}
	observeResp(upResp, nil)
	_, _ = io.ReadAll(upResp.Body)
	_ = upResp.Body.Close()

	rec := collector.BuildRecord(UsageLogMeta{
		RequestID:       "req-grok-1",
		APIKeyID:        7,
		Model:           "grok-4.5",
		UpstreamModel:   "grok-4.5",
		InboundEndpoint: "/v1/responses",
	})
	require.NotNil(t, rec)
	require.Equal(t, "Explain quantum tunneling briefly", rec.Prompt)
	require.Equal(t, "Particles can pass through energy barriers.", rec.ResponseText)
	require.Contains(t, string(rec.InboundPayload), `"grok-4.5"`)
	require.NotContains(t, string(rec.InboundPayload), `"rewritten-model"`)
	require.Contains(t, string(rec.UpstreamRequest), `"Explain quantum tunneling briefly"`)
	require.Contains(t, string(rec.UpstreamResponse), `"input_tokens":12`)
}

func TestSanitizeDepthLimitRawTextAndURLSafety(t *testing.T) {
	// Deeply nested JSON (>16 levels) must be truncated with a placeholder instead of leaking secrets.
	nested := map[string]any{"api_key": "sk-super-secret-deep-value"}
	for i := 0; i < 20; i++ {
		nested = map[string]any{"wrap": nested}
	}
	rawNested, err := json.Marshal(nested)
	require.NoError(t, err)
	sanitized, _ := parseAndSanitizeBody("application/json", rawNested, false, "inbound", false)
	outBytes, err := json.Marshal(sanitized)
	require.NoError(t, err)
	require.NotContains(t, string(outBytes), "sk-super-secret-deep-value")
	require.Contains(t, string(outBytes), "[max depth omitted]")

	// Non-JSON raw text must still redact bearer tokens and API keys.
	rawSecretText := []byte("Authorization: Bearer top-secret-bearer-token-999 and key sk-ant-api03-1234567890abcdef123456")
	sanitizedRaw, _ := parseAndSanitizeBody("text/plain", rawSecretText, false, "inbound", false)
	rawOut, err := json.Marshal(sanitizedRaw)
	require.NoError(t, err)
	require.NotContains(t, string(rawOut), "top-secret-bearer-token-999")
	require.NotContains(t, string(rawOut), "sk-ant-api03-1234567890abcdef123456")

	// SanitizeURL strips userinfo, secret query params, and malformed URL query strings.
	require.NotContains(t, SanitizeURL("https://user:pass@example.com/v1?api_key=secret123&ok=1"), "pass")
	require.NotContains(t, SanitizeURL("https://user:pass@example.com/v1?api_key=secret123&ok=1"), "secret123")
	require.Equal(t, "http://[::1]:badport?[redacted]", SanitizeURL("http://[::1]:badport?key=leak-me"))
	require.Equal(t, "[invalid-url-redacted]", SanitizeURL("http://[::1]:badport"))
}

func TestCollectorExtractsVideoURLsRedirectAndPresetPrompt(t *testing.T) {
	// 1. Async /v1/videos status poll with direct video URL, thumbnail URL (must be ignored),
	//    error docs URL (must be ignored), and preset create-time prompt/reference image.
	inReq, err := http.NewRequest(http.MethodGet, "http://localhost/v1/videos/video_proxy_123", nil)
	require.NoError(t, err)
	collector := NewCollector()
	collector.ObserveInboundHTTP(inReq)
	collector.SetPresetPrompt("赛博朋克雨夜霓虹街道慢镜头")
	collector.AddPresetMedia(MediaAsset{
		Role:      "reference",
		MimeType:  "image/png",
		RemoteURL: "https://cdn.example.com/ref/first-frame.png",
	})

	upReq, err := http.NewRequest(http.MethodGet, "https://relay.example.com/v1/videos/vid_abc", nil)
	require.NoError(t, err)
	observeResp := collector.ObserveUpstreamRequest(upReq)
	statusJSON := `{
		"id": "vid_abc",
		"object": "video",
		"status": "completed",
		"url": "https://cdn.example.com/media/final-clip.mp4?sig=keepme",
		"video_url": "https://cdn.example.com/media/final-clip.mp4?sig=keepme",
		"thumbnail_url": "https://cdn.example.com/media/thumb.jpg",
		"metadata": {"status_url": "https://relay.example.com/v1/videos/vid_abc"}
	}`
	upResp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(statusJSON)),
	}
	observeResp(upResp, nil)
	_, _ = io.ReadAll(upResp.Body)
	_ = upResp.Body.Close()

	rec := collector.BuildRecord(UsageLogMeta{
		UsageLogID:      701,
		RequestID:       "video:video_proxy_123",
		Model:           "sora-2",
		InboundEndpoint: "/v1/videos",
	})
	require.NotNil(t, rec)
	require.Equal(t, "赛博朋克雨夜霓虹街道慢镜头", rec.Prompt)
	require.Len(t, rec.MediaAssets, 2)
	require.Equal(t, "reference", rec.MediaAssets[0].Role)
	require.Equal(t, "https://cdn.example.com/ref/first-frame.png", rec.MediaAssets[0].RemoteURL)
	require.Equal(t, "output", rec.MediaAssets[1].Role)
	require.Equal(t, "video/mp4", rec.MediaAssets[1].MimeType)
	require.Equal(t, "https://cdn.example.com/media/final-clip.mp4?sig=keepme", rec.MediaAssets[1].RemoteURL)
	require.Equal(t, "final-clip.mp4", rec.MediaAssets[1].Label)

	// 2. 302 redirect on /v1/videos/:id/content with tiny HTML body preserves Location as video output.
	redirCollector := NewCollector()
	redirReq, err := http.NewRequest(http.MethodGet, "https://relay.example.com/v1/videos/vid_abc/content", nil)
	require.NoError(t, err)
	observeRedir := redirCollector.ObserveUpstreamRequest(redirReq)
	redirResp := &http.Response{
		StatusCode: http.StatusFound,
		Header: http.Header{
			"Content-Type": []string{"text/html"},
			"Location":     []string{"https://storage.example.com/out/render.webm?token=abc"},
		},
		Body: io.NopCloser(strings.NewReader(`<a href="https://storage.example.com/out/render.webm?token=abc">Found</a>`)),
	}
	observeRedir(redirResp, nil)
	_, _ = io.ReadAll(redirResp.Body)
	_ = redirResp.Body.Close()

	redirRec := redirCollector.BuildRecord(UsageLogMeta{
		UsageLogID:      702,
		RequestID:       "video:redir-1",
		InboundEndpoint: "/v1/videos",
	})
	require.NotNil(t, redirRec)
	require.Len(t, redirRec.MediaAssets, 1)
	require.Equal(t, "video/webm", redirRec.MediaAssets[0].MimeType)
	require.Equal(t, "https://storage.example.com/out/render.webm?token=abc", redirRec.MediaAssets[0].RemoteURL)

	// 3. Chat relay returning HTML <video> or Markdown .mp4 link in response text.
	extracted := ExtractRemoteMediaAssets(
		"/v1/chat/completions",
		"https://relay.example.com/v1/chat/completions",
		nil,
		"视频已生成：[点击下载](https://media.example.com/v/demo.mp4?exp=123)。",
		nil,
	)
	require.Len(t, extracted, 1)
	require.Equal(t, "video/mp4", extracted[0].MimeType)
	require.Equal(t, "https://media.example.com/v/demo.mp4?exp=123", extracted[0].RemoteURL)
}

func TestSSEFastPathMatchesFullDecode(t *testing.T) {
	stream := "data: {\"type\":\"response.created\",\"response\":{\"id\":\"r1\",\"api_key\":\"hidden\"}}\n\n" +
		"data: {\"type\":\"response.output_text.delta\",\"delta\":\"你\\n\"}\n\n" +
		"data: {\"type\":\"response.function_call_arguments.delta\",\"delta\":\"ignored\"}\n\n" +
		"data: {\"type\":\"response.output_text.delta\",\"delta\":\"好\"}\r\n\r\ndata: [DONE]\n\n"
	for _, size := range []int{1, 7, len(stream)} {
		acc := newSSEAccumulator()
		for rest := []byte(stream); len(rest) > 0; {
			n := min(size, len(rest))
			acc.Write(rest[:n])
			rest = rest[n:]
		}
		out, text, media := acc.summarize(true)
		if text != "你\n好" || out["event_count"] != 4 || len(media) != 0 {
			t.Fatalf("chunk %d: text=%q out=%v", size, text, out)
		}
		first, _ := out["final_event"].(map[string]any)
		response, _ := first["response"].(map[string]any)
		if first["type"] != "response.created" || response["api_key"] != "[redacted]" {
			t.Fatalf("chunk %d: first event not kept and sanitized: %v", size, first)
		}
	}
}

func TestSSEFastPathKeepsUsageAndErrors(t *testing.T) {
	acc := newSSEAccumulator()
	acc.Write([]byte("data: {\"model\":\"m\",\"usage\":null,\"choices\":[{\"delta\":{\"content\":\"a\"}},{\"delta\":{\"content\":null}}]}\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\"b\"}}],\"usage\":{\"total_tokens\":3}}\n" +
		"data: {\"error\":{\"message\":\"late\"}}\n"))
	out, text, _ := acc.summarize(true)
	usage, _ := out["usage"].(map[string]any)
	if text != "ab" || out["model"] != "m" || usage["total_tokens"] != float64(3) || out["error"] == nil {
		t.Fatalf("unexpected summary text=%q out=%v", text, out)
	}
}
