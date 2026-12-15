//go:build unit

package service

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type tgVisualStubRepo struct {
	*stubStudioRepo
}

func (r *tgVisualStubRepo) ListSessions(ctx context.Context, search string, limit int) ([]*ImageStudioSession, error) {
	items, err := r.stubStudioRepo.ListSessions(ctx, search, limit)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range items {
		var latest *ImageStudioTurn
		for _, t := range r.turns {
			if t.SessionID != s.ID {
				continue
			}
			s.TurnCount++
			if len(t.OutputAssets) > 0 && (latest == nil || t.ID > latest.ID) {
				latest = t
			}
		}
		if latest != nil {
			a := latest.OutputAssets[0]
			s.CoverAsset = &a
			s.LastModel = latest.Model
		}
	}
	slices.SortFunc(items, func(a, b *ImageStudioSession) int {
		if c := b.UpdatedAt.Compare(a.UpdatedAt); c != 0 {
			return c
		}
		return cmp.Compare(b.ID, a.ID)
	})
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

func (r *tgVisualStubRepo) ListGalleryTurns(_ context.Context, _ string, offset, limit int) ([]*ImageStudioGalleryTurnRow, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var rows []*ImageStudioGalleryTurnRow
	for _, t := range r.turns {
		if t.Status != imageStudioStatusSucceeded || len(t.OutputAssets) == 0 {
			continue
		}
		title := ""
		if s, ok := r.sessions[t.SessionID]; ok {
			title = s.Title
		}
		rows = append(rows, &ImageStudioGalleryTurnRow{SessionTitle: title, Turn: *t})
	}
	slices.SortFunc(rows, func(a, b *ImageStudioGalleryTurnRow) int {
		if c := b.Turn.CreatedAt.Compare(a.Turn.CreatedAt); c != 0 {
			return c
		}
		return cmp.Compare(b.Turn.ID, a.Turn.ID)
	})
	total := int64(len(rows))
	if offset >= len(rows) {
		return nil, total, nil
	}
	end := min(offset+limit, len(rows))
	return rows[offset:end], total, nil
}

func (r *tgVisualStubRepo) ListPresets(ctx context.Context) ([]*ImageStudioPreset, error) {
	items, err := r.stubStudioRepo.ListPresets(ctx)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(items, func(a, b *ImageStudioPreset) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return items, nil
}

type recordedTGCall struct {
	Method  string
	JSON    map[string]any
	Fields  map[string]string
	FileLen map[string]int
}

func (c recordedTGCall) caption() string {
	if v, ok := c.Fields["caption"]; ok && v != "" {
		return v
	}
	if v, ok := c.JSON["caption"].(string); ok && v != "" {
		return v
	}
	if raw, ok := c.Fields["media"]; ok && raw != "" {
		var m map[string]any
		if json.Unmarshal([]byte(raw), &m) == nil {
			if capStr, ok := m["caption"].(string); ok {
				return capStr
			}
		}
	}
	return ""
}

func (c recordedTGCall) text() string {
	if v, ok := c.JSON["text"].(string); ok {
		return v
	}
	return ""
}

func (c recordedTGCall) keyboard() [][]tgInlineButton {
	var raw []byte
	if s, ok := c.Fields["reply_markup"]; ok && s != "" {
		raw = []byte(s)
	} else if rm, ok := c.JSON["reply_markup"]; ok && rm != nil {
		raw, _ = json.Marshal(rm)
	}
	if len(raw) == 0 {
		return nil
	}
	var kb tgInlineKeyboard
	if json.Unmarshal(raw, &kb) != nil {
		return nil
	}
	return kb.InlineKeyboard
}

type fakeTGServer struct {
	server *httptest.Server
	client *tgClient
	mu     sync.Mutex
	calls  []recordedTGCall
	nextID atomic.Int64
}

func newFakeTGServer(t *testing.T, thumbBytes []byte) *fakeTGServer {
	t.Helper()
	f := &fakeTGServer{}
	f.nextID.Store(100)
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/file/botTEST/") {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(thumbBytes)
			return
		}
		method := strings.TrimPrefix(r.URL.Path, "/botTEST/")
		rec := recordedTGCall{
			Method:  method,
			JSON:    make(map[string]any),
			Fields:  make(map[string]string),
			FileLen: make(map[string]int),
		}
		ct := r.Header.Get("Content-Type")
		if strings.HasPrefix(ct, "multipart/form-data") {
			require.NoError(t, r.ParseMultipartForm(32<<20))
			for k, vals := range r.MultipartForm.Value {
				if len(vals) > 0 {
					rec.Fields[k] = vals[0]
				}
			}
			for k, fhs := range r.MultipartForm.File {
				if len(fhs) > 0 {
					fh, err := fhs[0].Open()
					if err == nil {
						data, _ := io.ReadAll(fh)
						_ = fh.Close()
						rec.FileLen[k] = len(data)
					}
				}
			}
		} else {
			body, _ := io.ReadAll(r.Body)
			if len(body) > 0 {
				_ = json.Unmarshal(body, &rec.JSON)
			}
		}
		f.mu.Lock()
		f.calls = append(f.calls, rec)
		f.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch method {
		case "getFile":
			_, _ = fmt.Fprintf(w, `{"ok":true,"result":{"file_id":"tid","file_size":%d,"file_path":"photos/thumb.png"}}`, len(thumbBytes))
		case "sendMediaGroup":
			var items []any
			_ = json.Unmarshal([]byte(rec.Fields["media"]), &items)
			msgs := make([]map[string]any, 0, len(items))
			for range items {
				msgs = append(msgs, map[string]any{"message_id": f.nextID.Add(1), "chat": map[string]any{"id": 100}})
			}
			raw, _ := json.Marshal(msgs)
			_, _ = fmt.Fprintf(w, `{"ok":true,"result":%s}`, raw)
		default:
			_, _ = fmt.Fprintf(w, `{"ok":true,"result":{"message_id":%d,"chat":{"id":100}}}`, f.nextID.Add(1))
		}
	}))
	t.Cleanup(f.server.Close)
	c, err := newTGClient("TEST", "")
	require.NoError(t, err)
	c.apiBase = f.server.URL
	f.client = c
	return f
}

func (f *fakeTGServer) reset() {
	f.mu.Lock()
	f.calls = nil
	f.mu.Unlock()
}

func (f *fakeTGServer) snapshot() []recordedTGCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

func writeTestPNG(t *testing.T, path string, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	if path != "" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o600))
	}
	return buf.Bytes()
}

func TestRenderTGCollageLayouts(t *testing.T) {
	dir := t.TempDir()
	img1 := filepath.Join(dir, "a.png")
	img2 := filepath.Join(dir, "b.png")
	writeTestPNG(t, img1, 160, 90, color.RGBA{R: 220, G: 80, B: 60, A: 255})
	writeTestPNG(t, img2, 90, 160, color.RGBA{R: 40, G: 160, B: 220, A: 255})

	cases := []struct {
		name     string
		tiles    []tgCollageTile
		wantCols int
		wantRows int
		tileSize int
	}{
		{"single", []tgCollageTile{{Label: "1", ImagePath: img1}}, 1, 1, 560},
		{"pair", []tgCollageTile{{Label: "1", ImagePath: img1}, {Label: "2", ImagePath: img2}}, 2, 1, 380},
		{"quad", []tgCollageTile{
			{Label: "1", ImagePath: img1},
			{Label: "2", IsVideo: true, Duration: 8},
			{Label: "3", ImagePath: filepath.Join(dir, "missing.png")},
			{Label: "4", ImagePath: img2},
		}, 2, 2, 380},
		{"six", []tgCollageTile{
			{ImagePath: img1}, {ImagePath: img2}, {ImagePath: img1},
			{ImagePath: img2}, {IsVideo: true}, {ImagePath: ""},
		}, 3, 2, 360},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := renderTGCollage(tc.tiles)
			require.NoError(t, err)
			decoded, err := jpeg.Decode(bytes.NewReader(data))
			require.NoError(t, err)
			wantW := tgCollageGap + tc.wantCols*(tc.tileSize+tgCollageGap)
			wantH := tgCollageGap + tc.wantRows*(tc.tileSize+tgCollageGap)
			require.Equal(t, image.Rect(0, 0, wantW, wantH), decoded.Bounds())
		})
	}

	_, err := renderTGCollage(nil)
	require.Error(t, err)
}

func setupTelegramVisualBot(t *testing.T) (*TelegramMediaBotService, *tgVisualStubRepo, *fakeTGServer, string) {
	t.Helper()
	dataDir := t.TempDir()
	studioDir := filepath.Join(dataDir, "admin-image-studio")
	repo := &tgVisualStubRepo{stubStudioRepo: newStubStudioRepo()}
	cfg := &config.Config{Pricing: config.PricingConfig{DataDir: dataDir}}
	studioSvc := NewAdminImageStudioService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, cfg)
	svc := NewTelegramMediaBotService(nil, nil, nil, nil, studioSvc, cfg)
	svc.botCfg = TelegramMediaBotConfig{
		Enabled:          true,
		AdminUserIDs:     []int64{100},
		AllowedUserIDs:   []int64{200},
		AllowUserPresets: true,
	}
	svc.replayDelay = time.Millisecond

	thumbBytes := writeTestPNG(t, "", 64, 64, color.RGBA{R: 120, G: 180, B: 90, A: 255})
	fake := newFakeTGServer(t, thumbBytes)
	return svc, repo, fake, studioDir
}

func TestTelegramBotVisualGallerySessionsPresetsAndRefs(t *testing.T) {
	svc, repo, fake, studioDir := setupTelegramVisualBot(t)
	ctx := context.Background()

	// Seed local asset files.
	writeTestPNG(t, filepath.Join(studioDir, "out1.png"), 120, 120, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	writeTestPNG(t, filepath.Join(studioDir, "out2.png"), 120, 120, color.RGBA{R: 0, G: 255, B: 0, A: 255})
	writeTestPNG(t, filepath.Join(studioDir, "ref1.png"), 120, 120, color.RGBA{R: 0, G: 0, B: 255, A: 255})
	writeTestPNG(t, filepath.Join(studioDir, "preset1.png"), 120, 120, color.RGBA{R: 200, G: 100, B: 50, A: 255})

	// Seed session with 6 turns to exercise pagination and chronological replay.
	sess, err := repo.CreateSession(ctx, &ImageStudioSession{
		Title:     "原创熊系拟人机能冲锋衣完整标题测试",
		MediaType: imageStudioMediaImage,
		Model:     "gpt-image-1.5",
	})
	require.NoError(t, err)
	for i := 1; i <= 6; i++ {
		outs := []ImageStudioAsset{{LocalKey: "out1.png", MimeType: "image/png"}}
		var refs []ImageStudioAsset
		if i == 6 {
			outs = append(outs, ImageStudioAsset{LocalKey: "out2.png", MimeType: "image/png"})
			refs = []ImageStudioAsset{{LocalKey: "ref1.png", MimeType: "image/png"}}
		}
		_, err = repo.CreateTurn(ctx, &ImageStudioTurn{
			SessionID:       sess.ID,
			MediaType:       imageStudioMediaImage,
			Prompt:          fmt.Sprintf("提示词第%d轮", i),
			Model:           "gpt-image-1.5",
			AspectRatio:     "1:1",
			ImageSize:       "1K",
			Status:          imageStudioStatusSucceeded,
			ReferenceAssets: refs,
			OutputAssets:    outs,
		})
		require.NoError(t, err)
	}

	preset, err := repo.CreatePreset(ctx, &ImageStudioPreset{
		Name:     "主角三视图",
		LocalKey: "preset1.png",
		MimeType: "image/png",
	})
	require.NoError(t, err)

	adminMsg := func(text string) tgUpdate {
		return tgUpdate{Message: &tgMessage{
			MessageID: 10,
			From:      &tgUser{ID: 100},
			Chat:      tgChat{ID: 100, Type: "private"},
			Text:      text,
		}}
	}
	adminCB := func(data string, msgID int64, isPhoto bool) tgUpdate {
		m := &tgMessage{MessageID: msgID, Chat: tgChat{ID: 100, Type: "private"}}
		if isPhoto {
			m.Photo = []tgPhotoSize{{FileID: "p", Width: 100, Height: 100}}
		}
		return tgUpdate{CallbackQuery: &tgCallbackQuery{ID: "cb1", From: tgUser{ID: 100}, Message: m, Data: data}}
	}

	// 1. /gallery sends a numbered collage photo (6 items on page 1 of 2, total 7 assets).
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminMsg("/gallery"))
	calls := fake.snapshot()
	var galleryPhoto recordedTGCall
	for _, c := range calls {
		if c.Method == "sendPhoto" {
			galleryPhoto = c
		}
	}
	require.Equal(t, "sendPhoto", galleryPhoto.Method)
	require.Greater(t, galleryPhoto.FileLen["photo"], 100)
	require.Contains(t, galleryPhoto.caption(), "媒体画廊")
	require.Contains(t, galleryPhoto.caption(), "1/2")
	require.Contains(t, galleryPhoto.caption(), "共 7 条")
	require.Len(t, galleryPhoto.keyboard()[0], 3)
	require.Equal(t, "tg:gi:1", galleryPhoto.keyboard()[0][1].CallbackData)

	// 2. Clicking the 2nd image of the multi-image turn (pos=1) calls editMessageMedia with assetIdx=1 (not 0).
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB("tg:gi:1", 101, true))
	calls = fake.snapshot()
	var editMedia recordedTGCall
	for _, c := range calls {
		if c.Method == "editMessageMedia" {
			editMedia = c
		}
	}
	require.Equal(t, "editMessageMedia", editMedia.Method)
	require.Contains(t, editMedia.caption(), "#2 / 7")
	require.Contains(t, editMedia.caption(), "提示词第6轮")
	require.Equal(t, "tg:o:6:1", editMedia.keyboard()[1][0].CallbackData)

	// 3. /sessions sends cover collage with readable full title and compact buttons (no 50/50 trash row).
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminMsg("/sessions"))
	var sessPhoto recordedTGCall
	for _, c := range fake.snapshot() {
		if c.Method == "sendPhoto" {
			sessPhoto = c
		}
	}
	require.Equal(t, "sendPhoto", sessPhoto.Method)
	require.Contains(t, sessPhoto.caption(), "原创熊系拟人机能冲锋衣完整标题测试")
	require.Equal(t, []tgInlineButton{{Text: "🖼️ 1", CallbackData: fmt.Sprintf("tg:su:%d", sess.ID)}}, sessPhoto.keyboard()[0])

	// 4. Toggling delete mode on same page uses editMessageCaption without re-uploading collage.
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB("tg:ss:0:d:c", 102, true))
	var editCap recordedTGCall
	for _, c := range fake.snapshot() {
		if c.Method == "editMessageCaption" {
			editCap = c
		}
		require.NotEqual(t, "sendPhoto", c.Method)
	}
	require.Equal(t, "editMessageCaption", editCap.Method)
	require.Contains(t, editCap.caption(), "删除模式")
	require.Equal(t, fmt.Sprintf("tg:sd:%d:0", sess.ID), editCap.keyboard()[0][0].CallbackData)

	// 5. Clicking session switches active session, deletes picker, and replays latest 5 turns with dividers + refs + prompt.
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB(fmt.Sprintf("tg:su:%d", sess.ID), 102, true))
	require.Eventually(t, func() bool {
		for _, c := range fake.snapshot() {
			if c.Method == "sendMessage" && strings.Contains(c.text(), "以上为历史记录") {
				return true
			}
		}
		return false
	}, 3*time.Second, 10*time.Millisecond)
	calls = fake.snapshot()
	var sawDeletePicker, sawHeader, sawLoadEarlier, sawRef, sawTurn2, sawFooter bool
	turnOrder := []string{}
	for _, c := range calls {
		if c.Method == "deleteMessage" && c.JSON["message_id"] == float64(102) {
			sawDeletePicker = true
		}
		if c.Method == "sendMessage" && strings.Contains(c.text(), "════════ 历史记录 ════════") {
			sawHeader = true
			if kb := c.keyboard(); len(kb) > 0 && len(kb[0]) > 0 && kb[0][0].CallbackData == fmt.Sprintf("tg:sh:%d:5", sess.ID) {
				sawLoadEarlier = true
			}
		}
		if c.Method == "sendPhoto" && strings.Contains(c.caption(), "#6 参考图") {
			sawRef = true
		}
		if c.Method == "sendPhoto" && strings.Contains(c.caption(), "提示词第2轮") {
			sawTurn2 = true
			turnOrder = append(turnOrder, "2")
		}
		if c.Method == "sendPhoto" && strings.Contains(c.caption(), "提示词第5轮") {
			turnOrder = append(turnOrder, "5")
		}
		if c.Method == "sendMediaGroup" {
			turnOrder = append(turnOrder, "6")
		}
		if c.Method == "sendMessage" && strings.Contains(c.text(), "════════ 以上为历史记录 ════════") {
			sawFooter = true
		}
	}
	require.True(t, sawDeletePicker)
	require.True(t, sawHeader)
	require.True(t, sawLoadEarlier)
	require.True(t, sawRef)
	require.True(t, sawTurn2)
	require.True(t, sawFooter)
	require.Equal(t, []string{"2", "5", "6"}, turnOrder)

	// 6. Loading earlier turns sends turn 1 with 更早历史记录 divider.
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB(fmt.Sprintf("tg:sh:%d:5", sess.ID), 105, false))
	require.Eventually(t, func() bool {
		for _, c := range fake.snapshot() {
			if c.Method == "sendMessage" && strings.Contains(c.text(), "以上为更早记录") {
				return true
			}
		}
		return false
	}, 3*time.Second, 10*time.Millisecond)
	var sawTurn1 bool
	for _, c := range fake.snapshot() {
		if c.Method == "sendPhoto" && strings.Contains(c.caption(), "提示词第1轮") {
			sawTurn1 = true
		}
	}
	require.True(t, sawTurn1)

	// 7. /presets sends collage; toggling updates via editMessageCaption; /refs shows both preset and staged ref; remove works.
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminMsg("/presets"))
	var prPhoto recordedTGCall
	for _, c := range fake.snapshot() {
		if c.Method == "sendPhoto" {
			prPhoto = c
		}
	}
	require.Equal(t, "sendPhoto", prPhoto.Method)
	require.Contains(t, prPhoto.caption(), "主角三视图")

	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB(fmt.Sprintf("tg:pt:%d:0", preset.ID), 120, true))
	var ptCap recordedTGCall
	for _, c := range fake.snapshot() {
		if c.Method == "editMessageCaption" {
			ptCap = c
		}
	}
	require.Equal(t, "editMessageCaption", ptCap.Method)
	require.Contains(t, ptCap.caption(), "✓ 主角三视图")

	// Stage a Telegram photo without caption and verify /refs renders both preset + staged ref collage.
	fake.reset()
	svc.handleUpdate(ctx, fake.client, tgUpdate{Message: &tgMessage{
		MessageID: 20,
		From:      &tgUser{ID: 100},
		Chat:      tgChat{ID: 100, Type: "private"},
		Photo: []tgPhotoSize{
			{FileID: "small", Width: 90, Height: 90},
			{FileID: "med320", Width: 320, Height: 320},
			{FileID: "full1280", Width: 1280, Height: 1280},
		},
	}})
	st := svc.getChatState(ctx, 100)
	require.Len(t, st.StagedRefs, 1)
	require.Equal(t, "med320", st.StagedRefs[0].ThumbFileID)

	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminMsg("/refs"))
	var refsPhoto recordedTGCall
	for _, c := range fake.snapshot() {
		if c.Method == "sendPhoto" {
			refsPhoto = c
		}
	}
	require.Equal(t, "sendPhoto", refsPhoto.Method)
	require.Contains(t, refsPhoto.caption(), "共 2 / 14 张")
	require.Contains(t, refsPhoto.caption(), "⭐ 预设 · 主角三视图")
	require.Contains(t, refsPhoto.caption(), "📎 暂存 · photo_20.jpg")

	// Remove only the staged ref (index 0) and keep preset.
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB("tg:rfd:s:0:0", 125, true))
	st = svc.getChatState(ctx, 100)
	require.Empty(t, st.StagedRefs)
	require.Equal(t, []string{"preset1.png"}, st.PresetKeys)

	// 8. Returning from a media message to a text picker sends text + deletes media (never editMessageText on photo).
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB("tg:s:ar", 130, true))
	var sentText, deletedOld bool
	for _, c := range fake.snapshot() {
		require.NotEqual(t, "editMessageText", c.Method)
		if c.Method == "sendMessage" && strings.Contains(c.text(), "选择画幅比例") {
			sentText = true
		}
		if c.Method == "deleteMessage" && c.JSON["message_id"] == float64(130) {
			deletedOld = true
		}
	}
	require.True(t, sentText)
	require.True(t, deletedOld)

	// 9. /new emits the divider and resets active session while keeping selected presets.
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminMsg("/new"))
	var sawNewDivider bool
	for _, c := range fake.snapshot() {
		if c.Method == "sendMessage" && strings.Contains(c.text(), "════════ 新建会话 ════════") {
			sawNewDivider = true
		}
	}
	require.True(t, sawNewDivider)
	require.Zero(t, svc.getChatState(ctx, 100).ActiveSessionID)

	// 10. Non-admin cannot view admin's session or gallery or delete preset.
	fake.reset()
	svc.handleUpdate(ctx, fake.client, tgUpdate{CallbackQuery: &tgCallbackQuery{
		ID:      "cb_unauth",
		From:    tgUser{ID: 200},
		Message: &tgMessage{MessageID: 200, Chat: tgChat{ID: 200, Type: "private"}},
		Data:    fmt.Sprintf("tg:su:%d", sess.ID),
	}})
	for _, c := range fake.snapshot() {
		if c.Method == "answerCallbackQuery" {
			require.Equal(t, "无权访问该会话", c.JSON["text"])
		}
	}
	require.Zero(t, svc.getChatState(ctx, 200).ActiveSessionID)
}

func TestTelegramBotPageJumpCopyPromptAndCancel(t *testing.T) {
	svc, repo, fake, studioDir := setupTelegramVisualBot(t)
	ctx := context.Background()
	writeTestPNG(t, filepath.Join(studioDir, "p.png"), 64, 64, color.RGBA{R: 20, G: 180, B: 90, A: 255})

	sess, err := repo.CreateSession(ctx, &ImageStudioSession{
		Title:     "分页与复制测试",
		MediaType: imageStudioMediaImage,
		Model:     "gpt-image-1.5",
	})
	require.NoError(t, err)

	longPrompt := strings.Repeat("高精细<测试>&🎨", 35) // >256 UTF-16 units with HTML chars and emoji
	for i := 1; i <= 13; i++ {
		prompt := fmt.Sprintf("短提示词 #%d", i)
		if i == 13 {
			prompt = longPrompt
		}
		_, err = repo.CreateTurn(ctx, &ImageStudioTurn{
			SessionID:    sess.ID,
			MediaType:    imageStudioMediaImage,
			Prompt:       prompt,
			Model:        "gpt-image-1.5",
			AspectRatio:  "1:1",
			ImageSize:    "1K",
			Status:       imageStudioStatusSucceeded,
			OutputAssets: []ImageStudioAsset{{LocalKey: "p.png", MimeType: "image/png"}},
		})
		require.NoError(t, err)
	}

	adminMsg := func(id int64, text string, replyTo *tgMessage) tgUpdate {
		return tgUpdate{Message: &tgMessage{
			MessageID:      id,
			From:           &tgUser{ID: 100, FirstName: "Admin"},
			Chat:           tgChat{ID: 100, Type: "private"},
			Text:           text,
			ReplyToMessage: replyTo,
		}}
	}
	adminCB := func(data string, msgID int64, isPhoto bool) tgUpdate {
		m := &tgMessage{MessageID: msgID, Chat: tgChat{ID: 100, Type: "private"}}
		if isPhoto {
			m.Photo = []tgPhotoSize{{FileID: "p", Width: 64, Height: 64}}
		}
		return tgUpdate{CallbackQuery: &tgCallbackQuery{ID: "cb", From: tgUser{ID: 100, FirstName: "Admin"}, Message: m, Data: data}}
	}

	// 1. /gallery 2 jumps straight to page 2/3, and 3-page indicator is clickable (tg:jp:g:3).
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminMsg(1, "/gallery 2", nil))
	var gCall recordedTGCall
	for _, c := range fake.snapshot() {
		if c.Method == "sendPhoto" {
			gCall = c
		}
	}
	require.Contains(t, gCall.caption(), "2/3")
	var jumpBtn tgInlineButton
	for _, row := range gCall.keyboard() {
		for _, btn := range row {
			if strings.HasPrefix(btn.CallbackData, "tg:jp:g:") {
				jumpBtn = btn
			}
		}
	}
	require.Equal(t, "tg:jp:g:3", jumpBtn.CallbackData)
	require.Equal(t, "2/3 ↩", jumpBtn.Text)

	// 2. Clicking indicator sends force_reply; out-of-range keeps pending; valid number updates panel in place.
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB("tg:jp:g:3", 200, true))
	var promptCall recordedTGCall
	for _, c := range fake.snapshot() {
		if c.Method == "sendMessage" {
			promptCall = c
		}
	}
	rm, ok := promptCall.JSON["reply_markup"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, true, rm["force_reply"])
	pendingJump, ok := svc.peekPendingJump(100, 100)
	require.True(t, ok)
	promptID := pendingJump.PromptMsgID
	require.Greater(t, promptID, int64(0))

	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminMsg(2, "9", &tgMessage{MessageID: promptID}))
	require.Contains(t, fake.snapshot()[0].text(), "超出范围")
	_, stillPending := svc.peekPendingJump(100, 100)
	require.True(t, stillPending)

	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminMsg(3, "3", &tgMessage{MessageID: promptID}))
	var jumped, deletedPrompt bool
	for _, c := range fake.snapshot() {
		if c.Method == "editMessageMedia" && strings.Contains(c.caption(), "3/3") {
			jumped = true
		}
		if c.Method == "deleteMessage" && c.JSON["message_id"] == float64(promptID) {
			deletedPrompt = true
		}
	}
	require.True(t, jumped)
	require.True(t, deletedPrompt)

	// 3. Clicking indicator then sending "取消" aborts jump cleanly.
	svc.handleUpdate(ctx, fake.client, adminCB("tg:jp:g:3", 200, true))
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminMsg(4, "取消", nil))
	var sawCancelJump bool
	for _, c := range fake.snapshot() {
		if c.Method == "sendMessage" && strings.Contains(c.text(), "已取消跳转") {
			sawCancelJump = true
		}
	}
	require.True(t, sawCancelJump)
	_, stillPending = svc.peekPendingJump(100, 100)
	require.False(t, stillPending)

	// 4. Short prompt uses copy_text (no callback_data); long prompt uses tg:cp and sends escaped <pre>.
	shortBtn, ok := tgCopyPromptButton(1, "短提示词 #1")
	require.True(t, ok)
	require.NotNil(t, shortBtn.CopyText)
	require.Equal(t, "短提示词 #1", shortBtn.CopyText.Text)
	require.Empty(t, shortBtn.CallbackData)

	longBtn, ok := tgCopyPromptButton(13, longPrompt)
	require.True(t, ok)
	require.Nil(t, longBtn.CopyText)
	require.Equal(t, "tg:cp:13", longBtn.CallbackData)

	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB("tg:cp:13", 205, true))
	var preText string
	for _, c := range fake.snapshot() {
		if c.Method == "sendMessage" {
			preText = c.text()
		}
	}
	require.True(t, strings.HasPrefix(preText, "<pre>"))
	require.True(t, strings.HasSuffix(preText, "</pre>"))
	require.Contains(t, preText, "&lt;测试&gt;&amp;🎨")

	chunks := splitTGPreChunks(strings.Repeat("<>&🎨", 60), 100)
	require.Greater(t, len(chunks), 1)
	for _, ch := range chunks {
		require.LessOrEqual(t, tgUTF16Len(ch), 100)
	}
	require.Equal(t, tgEsc(strings.Repeat("<>&🎨", 60)), strings.Join(chunks, ""))

	// 5. Cancel while running shows 🛑 已取消生成。 and watcher does not overwrite it.
	runningTurn, err := repo.CreateTurn(ctx, &ImageStudioTurn{
		SessionID: sess.ID, MediaType: imageStudioMediaImage, Prompt: "运行中提示词",
		Model: "gpt-image-1.5", Status: imageStudioStatusRunning,
	})
	require.NoError(t, err)
	svc.beginWatchTurn(runningTurn.ID)
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB(fmt.Sprintf("tg:c:%d", runningTurn.ID), 300, false))
	var cancelEdit recordedTGCall
	for _, c := range fake.snapshot() {
		if c.Method == "editMessageText" {
			cancelEdit = c
		}
	}
	require.Equal(t, "🛑 已取消生成。", cancelEdit.text())
	fake.reset()
	svc.watchTurnAndDeliver(ctx, fake.client, 100, 10, 300, runningTurn.ID, tgDeliveryPreview, true)
	require.Empty(t, fake.snapshot())

	// 6. External cancel (e.g. from web UI) renders 🛑 已取消生成。 instead of ❌ generation cancelled.
	extCancelled, err := repo.CreateTurn(ctx, &ImageStudioTurn{
		SessionID: sess.ID, MediaType: imageStudioMediaImage, Prompt: "网页取消",
		Model: "gpt-image-1.5", Status: imageStudioStatusFailed, ErrorMessage: imageStudioCancelReason,
	})
	require.NoError(t, err)
	svc.beginWatchTurn(extCancelled.ID)
	fake.reset()
	svc.watchTurnAndDeliver(ctx, fake.client, 100, 10, 301, extCancelled.ID, tgDeliveryPreview, true)
	require.Len(t, fake.snapshot(), 1)
	require.Equal(t, "🛑 已取消生成。", fake.snapshot()[0].text())

	// 7. Cancel on a turn that already failed with 502 explains it clearly and watcher skips overwriting.
	failed502, err := repo.CreateTurn(ctx, &ImageStudioTurn{
		SessionID: sess.ID, MediaType: imageStudioMediaImage, Prompt: "502 提示词",
		Model: "gpt-image-1.5", Status: imageStudioStatusFailed, ErrorMessage: "upstream returned 502: error code: 502",
	})
	require.NoError(t, err)
	svc.beginWatchTurn(failed502.ID)
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB(fmt.Sprintf("tg:c:%d", failed502.ID), 302, false))
	var edit502 recordedTGCall
	for _, c := range fake.snapshot() {
		if c.Method == "editMessageText" {
			edit502 = c
		}
	}
	require.Contains(t, edit502.text(), "取消前上游已返回错误")
	require.Contains(t, edit502.text(), "502")
	fake.reset()
	svc.watchTurnAndDeliver(ctx, fake.client, 100, 10, 302, failed502.ID, tgDeliveryPreview, true)
	require.Empty(t, fake.snapshot())

	// 8. Cancel on an already-succeeded turn does not overwrite the status message.
	doneTurn, err := repo.CreateTurn(ctx, &ImageStudioTurn{
		SessionID: sess.ID, MediaType: imageStudioMediaImage, Prompt: "已完成",
		Model: "gpt-image-1.5", Status: imageStudioStatusSucceeded,
		OutputAssets: []ImageStudioAsset{{LocalKey: "p.png", MimeType: "image/png"}},
	})
	require.NoError(t, err)
	fake.reset()
	svc.handleUpdate(ctx, fake.client, adminCB(fmt.Sprintf("tg:c:%d", doneTurn.ID), 303, false))
	for _, c := range fake.snapshot() {
		require.NotEqual(t, "editMessageText", c.Method)
		if c.Method == "answerCallbackQuery" {
			require.Equal(t, "该任务已生成完成", c.JSON["text"])
		}
	}

	// 9. History replay renders cancelled turns with 🛑 instead of ❌.
	fake.reset()
	svc.sendHistoryTurn(ctx, fake.client, 100, extCancelled, 1, true)
	require.Len(t, fake.snapshot(), 1)
	require.Contains(t, fake.snapshot()[0].text(), "🛑 <b>#1 已取消</b>")
	require.NotContains(t, fake.snapshot()[0].text(), "generation cancelled")
}
