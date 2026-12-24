//go:build unit

package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func orderTestPNG(t *testing.T, shade uint8) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 2, 2))
	img.SetGray(0, 0, color.Gray{Y: shade})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func orderTestDataURL(data []byte) string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
}

func TestStudioReferencesKeepUserOrder(t *testing.T) {
	svc := &AdminImageStudioService{cfg: &config.Config{Pricing: config.PricingConfig{DataDir: t.TempDir()}}}
	stored, uploadA, uploadB := orderTestPNG(t, 1), orderTestPNG(t, 2), orderTestPNG(t, 3)
	asset, err := svc.saveAsset(context.Background(), "image/png", "library", "", stored)
	require.NoError(t, err)

	refs, saved, err := svc.prepareReferenceImages(context.Background(), nil, ImageStudioGenerateInput{References: []ImageStudioReferenceInput{
		{Label: "first", DataURL: orderTestDataURL(uploadA)},
		{AssetKey: asset.LocalKey},
		{DataURL: orderTestDataURL(uploadB)},
	}})
	require.NoError(t, err)
	require.Len(t, saved, 2)
	require.Equal(t, [][]byte{uploadA, stored, uploadB}, [][]byte{refs[0].Data, refs[1].Data, refs[2].Data})
	require.Equal(t, "first", refs[0].Asset.Label)
	require.Equal(t, "参考图 3", refs[2].Asset.Label)

	legacy, _, err := svc.prepareReferenceImages(context.Background(), nil, ImageStudioGenerateInput{
		ReferenceAssetKeys: []string{asset.LocalKey},
		ReferenceUploads:   []ImageStudioUploadInput{{DataURL: orderTestDataURL(uploadA)}},
	})
	require.NoError(t, err)
	require.Equal(t, [][]byte{stored, uploadA}, [][]byte{legacy[0].Data, legacy[1].Data})
}

func TestStudioInvalidReferenceWritesNothing(t *testing.T) {
	dir := t.TempDir()
	svc := &AdminImageStudioService{cfg: &config.Config{Pricing: config.PricingConfig{DataDir: dir}}}
	_, _, err := svc.prepareReferenceImages(context.Background(), nil, ImageStudioGenerateInput{References: []ImageStudioReferenceInput{
		{DataURL: orderTestDataURL(orderTestPNG(t, 1))}, {DataURL: "data:image/png;base64,!!"},
	}})
	require.Error(t, err)
	files, err := filepath.Glob(filepath.Join(dir, "admin-image-studio", "*", "*"))
	require.NoError(t, err)
	require.Empty(t, files)
}

func TestStudioReferencesAreNumberedForTheModel(t *testing.T) {
	refs := []studioBinaryRef{{MimeType: "image/png", Data: []byte("a")}, {MimeType: "image/png", Data: []byte("b")}}
	require.Equal(t, "Image 11 (图11/图十一)", studioReferenceName(11))

	payload, err := buildStudioGeminiPayload("gemini-3-pro-image", "把图一的衣服换到图二", "1:1", "1K", refs, nil, false)
	require.NoError(t, err)
	parts := gjson.GetBytes(payload, "contents.0.parts").Array()
	require.Len(t, parts, 5)
	require.Contains(t, parts[0].Get("text").String(), "图一")
	require.Equal(t, base64.StdEncoding.EncodeToString([]byte("a")), parts[1].Get("inlineData.data").String())
	require.Contains(t, parts[2].Get("text").String(), "图二")
	require.Equal(t, base64.StdEncoding.EncodeToString([]byte("b")), parts[3].Get("inlineData.data").String())
	require.Equal(t, "把图一的衣服换到图二", parts[4].Get("text").String())

	prompt := composeStudioPromptWithHistory("把图一的衣服换到图二", refs, nil)
	require.Contains(t, prompt, "Image 1 (图1/图一), Image 2 (图2/图二)")
	require.True(t, strings.HasSuffix(prompt, "把图一的衣服换到图二"))
	require.Equal(t, "p", composeStudioPromptWithHistory("p", refs[:1], nil), "one image needs no number")

	body, contentType, err := buildStudioOpenAIMultipartBody("gpt-image-1.5", prompt, 1, "", "", "", refs)
	require.NoError(t, err)
	_, params, err := mime.ParseMediaType(contentType)
	require.NoError(t, err)
	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	var images []string
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		if part.FormName() == "image[]" {
			data, err := io.ReadAll(part)
			require.NoError(t, err)
			images = append(images, string(data))
		}
	}
	require.Equal(t, []string{"a", "b"}, images)
}

func TestTelegramStagedPhotosKeepArrivalOrder(t *testing.T) {
	var mu sync.Mutex
	var replies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Text string `json:"text"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		replies = append(replies, body.Text)
		mu.Unlock()
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":1}}`))
	}))
	defer server.Close()
	client, err := newTGClient("test", "")
	require.NoError(t, err)
	client.apiBase = server.URL

	bot := NewTelegramMediaBotService(nil, nil, nil, nil, nil, &config.Config{})
	bot.botCfg.AllowedUserIDs = []int64{9}
	const photos = 8
	want := make([]string, photos)
	for i := range photos {
		want[i] = string(rune('a' + i))
		bot.dispatchUpdate(context.Background(), client, tgUpdate{UpdateID: int64(i), Message: &tgMessage{
			MessageID: int64(i + 1), From: &tgUser{ID: 9}, Chat: tgChat{ID: 9, Type: "private"},
			Photo: []tgPhotoSize{{FileID: want[i], Width: 640, Height: 640}},
		}})
	}
	require.Eventually(t, func() bool {
		bot.queueMu.Lock()
		defer bot.queueMu.Unlock()
		return len(bot.chatQueues) == 0
	}, 5*time.Second, 5*time.Millisecond)
	staged := bot.getChatState(context.Background(), 9).StagedRefs
	got := make([]string, len(staged))
	for i, ref := range staged {
		got[i] = ref.FileID
	}
	require.Equal(t, want, got)
	mu.Lock()
	defer mu.Unlock()
	require.Contains(t, replies[0], "图1")
	require.Contains(t, replies[photos-1], "图8")
}

func TestWaitActiveTasksWaitsForRunningGenerations(t *testing.T) {
	svc := &AdminImageStudioService{}
	require.NoError(t, svc.WaitActiveTasks(context.Background()))

	svc.registerActiveTask(1, 1, func() {})
	expired, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	require.ErrorIs(t, svc.WaitActiveTasks(expired), context.DeadlineExceeded)

	time.AfterFunc(20*time.Millisecond, func() { svc.unregisterActiveTask(1) })
	require.NoError(t, svc.WaitActiveTasks(context.Background()))
}
