package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"mime"
	"mime/multipart"
	"net/url"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestAdminUnlimitedBalanceAndBillingCommand(t *testing.T) {
	cfg := &config.Config{}
	billing := NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	defer billing.Stop()

	adminUser := &User{ID: 1, Role: RoleAdmin, Status: StatusActive, Balance: 0}
	apiKey := &APIKey{ID: 10, UserID: 1, Status: StatusActive, Quota: 50, User: adminUser}
	group := &Group{ID: 2, Name: "pro", Platform: PlatformOpenAI, Status: StatusActive, RateMultiplier: 1}

	err := billing.CheckBillingEligibility(context.Background(), adminUser, apiKey, group, nil, PlatformOpenAI)
	require.NoError(t, err)

	subGroup := &Group{ID: 3, Name: "sub", Platform: PlatformAnthropic, Status: StatusActive, SubscriptionType: SubscriptionTypeSubscription}
	err = billing.CheckBillingEligibility(context.Background(), adminUser, apiKey, subGroup, nil, PlatformAnthropic)
	require.NoError(t, err)

	cmd := buildUsageBillingCommand("req-admin-1", &UsageLog{Model: "gpt-image-1.5"}, &postUsageBillingParams{
		Cost:                  &CostBreakdown{TotalCost: 0.4, ActualCost: 0.4},
		User:                  adminUser,
		APIKey:                apiKey,
		Account:               &Account{ID: 5, Type: AccountTypeAPIKey},
		Platform:              PlatformOpenAI,
		AccountRateMultiplier: 1,
		APIKeyService:         noopQuotaUpdater{},
	})
	require.NotNil(t, cmd)
	require.Equal(t, 0.0, cmd.BalanceCost)
	require.Equal(t, 0.0, cmd.SubscriptionCost)
	require.Equal(t, 0.0, cmd.PlatformQuotaCost)
	require.Equal(t, 0.4, cmd.APIKeyQuotaCost)
}

type noopQuotaUpdater struct{}

func (noopQuotaUpdater) UpdateQuotaUsed(context.Context, int64, float64) error     { return nil }
func (noopQuotaUpdater) UpdateRateLimitUsage(context.Context, int64, float64) error { return nil }

func TestAdminImageStudioAssetLifecycleAndGeminiPayload(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{}
	cfg.Pricing.DataDir = dir
	cfg.JWT.Secret = "unit-test-secret"

	svc := NewAdminImageStudioService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, cfg)
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

	asset, err := svc.saveAsset(context.Background(), "image/png", "#1", "clean prompt", pngHeader)
	require.NoError(t, err)
	require.NotEmpty(t, asset.LocalKey)
	require.Contains(t, asset.URL, "/api/v1/image-studio-assets?")

	parsedURL, err := url.Parse(asset.URL)
	require.NoError(t, err)
	exp, err := strconv.ParseInt(parsedURL.Query().Get("exp"), 10, 64)
	require.NoError(t, err)

	resolvedPath, mimeType, err := svc.VerifyAndResolveAsset(parsedURL.Query().Get("key"), exp, parsedURL.Query().Get("sig"))
	require.NoError(t, err)
	require.Equal(t, "image/png", mimeType)
	require.FileExists(t, resolvedPath)

	_, _, err = svc.VerifyAndResolveAsset("../outside.png", exp, parsedURL.Query().Get("sig"))
	require.ErrorIs(t, err, ErrImageStudioAssetForbidden)

	payload3, err := buildStudioGeminiPayload("gemini-3-pro-image", "add lantern", "16:9", "2K", []studioBinaryRef{
		{Asset: asset, MimeType: "image/png", Data: pngHeader},
	}, []studioTurnText{{UserPrompt: "street scene", ResponseText: "Generated"}}, false)
	require.NoError(t, err)
	require.Contains(t, string(payload3), `"aspectRatio":"16:9"`)
	require.Contains(t, string(payload3), `"imageSize":"2K"`)
	require.Contains(t, string(payload3), `"inlineData"`)

	payload25, err := buildStudioGeminiPayload("gemini-2.5-flash-image", "cat", "1:1", "2K", nil, nil, false)
	require.NoError(t, err)
	require.NotContains(t, string(payload25), `"imageSize"`)
}

type stubStudioRepo struct {
	mu           sync.Mutex
	nextSessID   int64
	nextTurnID   int64
	nextPresetID int64
	sessions     map[int64]*ImageStudioSession
	turns        map[int64]*ImageStudioTurn
	presets      map[int64]*ImageStudioPreset
	failCalls    int
}

func newStubStudioRepo() *stubStudioRepo {
	return &stubStudioRepo{
		sessions: make(map[int64]*ImageStudioSession),
		turns:    make(map[int64]*ImageStudioTurn),
		presets:  make(map[int64]*ImageStudioPreset),
	}
}

func (r *stubStudioRepo) CreateSession(_ context.Context, s *ImageStudioSession) (*ImageStudioSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextSessID++
	cp := *s
	cp.ID = r.nextSessID
	now := time.Now()
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.sessions[cp.ID] = &cp
	out := cp
	return &out, nil
}

func (r *stubStudioRepo) GetSession(_ context.Context, id int64) (*ImageStudioSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[id]
	if !ok {
		return nil, nil
	}
	cp := *s
	cp.TurnCount = 0
	cp.RunningCount = 0
	for _, t := range r.turns {
		if t.SessionID == id {
			cp.TurnCount++
			if t.Status == imageStudioStatusRunning {
				cp.RunningCount++
			}
		}
	}
	return &cp, nil
}

func (r *stubStudioRepo) ListSessions(_ context.Context, _ string, _ int) ([]*ImageStudioSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*ImageStudioSession, 0, len(r.sessions))
	for _, s := range r.sessions {
		cp := *s
		out = append(out, &cp)
	}
	return out, nil
}

func (r *stubStudioRepo) UpdateSession(_ context.Context, s *ImageStudioSession) (*ImageStudioSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *s
	cp.UpdatedAt = time.Now()
	r.sessions[cp.ID] = &cp
	out := cp
	return &out, nil
}

func (r *stubStudioRepo) DeleteSession(_ context.Context, id int64) ([]ImageStudioAsset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, id)
	for tid, t := range r.turns {
		if t.SessionID == id {
			delete(r.turns, tid)
		}
	}
	return nil, nil
}

func (r *stubStudioRepo) CreateTurn(_ context.Context, t *ImageStudioTurn) (*ImageStudioTurn, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextTurnID++
	cp := *t
	cp.ID = r.nextTurnID
	cp.CreatedAt = time.Now()
	r.turns[cp.ID] = &cp
	out := cp
	return &out, nil
}

func (r *stubStudioRepo) GetTurn(_ context.Context, turnID int64) (*ImageStudioTurn, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.turns[turnID]
	if !ok {
		return nil, nil
	}
	cp := *t
	return &cp, nil
}

func (r *stubStudioRepo) UpdateTurn(_ context.Context, t *ImageStudioTurn) (*ImageStudioTurn, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.turns[t.ID]
	if !ok || existing.Status != imageStudioStatusRunning {
		return nil, nil
	}
	cp := *existing
	cp.UpstreamModel = t.UpstreamModel
	cp.GroupID = t.GroupID
	cp.GroupName = t.GroupName
	cp.AccountID = t.AccountID
	cp.AccountName = t.AccountName
	cp.Platform = t.Platform
	cp.Status = t.Status
	cp.ResponseText = t.ResponseText
	cp.ErrorMessage = t.ErrorMessage
	cp.LatencyMs = t.LatencyMs
	cp.OutputAssets = append([]ImageStudioAsset(nil), t.OutputAssets...)
	r.turns[t.ID] = &cp
	out := cp
	return &out, nil
}

func (r *stubStudioRepo) ListTurnsBySession(_ context.Context, sessionID int64) ([]*ImageStudioTurn, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*ImageStudioTurn
	for _, t := range r.turns {
		if t.SessionID == sessionID {
			cp := *t
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *stubStudioRepo) DeleteTurn(_ context.Context, turnID int64) ([]ImageStudioAsset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.turns[turnID]
	if !ok {
		return nil, ErrImageStudioTurnNotFound
	}
	delete(r.turns, turnID)
	assets := make([]ImageStudioAsset, 0, len(t.ReferenceAssets)+len(t.OutputAssets))
	assets = append(assets, t.ReferenceAssets...)
	assets = append(assets, t.OutputAssets...)
	return assets, nil
}

func (r *stubStudioRepo) FailRunningTurns(_ context.Context, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failCalls++
	for _, t := range r.turns {
		if t.Status == imageStudioStatusRunning {
			t.Status = imageStudioStatusFailed
			t.ErrorMessage = reason
		}
	}
	return nil
}

func (r *stubStudioRepo) ListGalleryTurns(_ context.Context, _ string, _, _ int) ([]*ImageStudioGalleryTurnRow, int64, error) {
	return nil, 0, nil
}

func (r *stubStudioRepo) ListPresets(_ context.Context) ([]*ImageStudioPreset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*ImageStudioPreset, 0, len(r.presets))
	for _, p := range r.presets {
		cp := *p
		out = append(out, &cp)
	}
	return out, nil
}

func (r *stubStudioRepo) CreatePreset(_ context.Context, p *ImageStudioPreset) (*ImageStudioPreset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextPresetID++
	cp := *p
	cp.ID = r.nextPresetID
	now := time.Now()
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.presets[cp.ID] = &cp
	out := cp
	return &out, nil
}

func (r *stubStudioRepo) UpdatePresetName(_ context.Context, id int64, name string) (*ImageStudioPreset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.presets[id]
	if !ok {
		return nil, ErrImageStudioPresetNotFound
	}
	p.Name = name
	p.UpdatedAt = time.Now()
	cp := *p
	return &cp, nil
}

func (r *stubStudioRepo) DeletePreset(_ context.Context, id int64) (*ImageStudioPreset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.presets[id]
	if !ok {
		return nil, ErrImageStudioPresetNotFound
	}
	cp := *p
	delete(r.presets, id)
	return &cp, nil
}

func (r *stubStudioRepo) FindPresetByLocalKey(_ context.Context, localKey string) (*ImageStudioPreset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.presets {
		if p.LocalKey == localKey {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *stubStudioRepo) FindPresetBySHA256(_ context.Context, sum string) (*ImageStudioPreset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.presets {
		if p.SHA256 == sum {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *stubStudioRepo) ListReferencedLocalKeys(_ context.Context, keys []string) (map[string]struct{}, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	wanted := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		wanted[k] = struct{}{}
	}
	refs := make(map[string]struct{})
	for _, p := range r.presets {
		if _, ok := wanted[p.LocalKey]; ok {
			refs[p.LocalKey] = struct{}{}
		}
	}
	for _, t := range r.turns {
		for _, a := range t.ReferenceAssets {
			if _, ok := wanted[a.LocalKey]; ok {
				refs[a.LocalKey] = struct{}{}
			}
		}
		for _, a := range t.OutputAssets {
			if _, ok := wanted[a.LocalKey]; ok {
				refs[a.LocalKey] = struct{}{}
			}
		}
	}
	return refs, nil
}

type stubStudioAccountRepo struct {
	AccountRepository
	acc         *Account
	schedulable []Account
}

func (r stubStudioAccountRepo) GetByID(_ context.Context, id int64) (*Account, error) {
	if r.acc != nil && r.acc.ID == id {
		cp := *r.acc
		return &cp, nil
	}
	return nil, nil
}

func (r stubStudioAccountRepo) ListSchedulableByGroupID(_ context.Context, _ int64) ([]Account, error) {
	return append([]Account(nil), r.schedulable...), nil
}

func TestAdminImageStudioAsyncGenerateCancelAndRecovery(t *testing.T) {
	cfg := &config.Config{}
	cfg.Pricing.DataDir = t.TempDir()
	cfg.JWT.Secret = "unit-test-secret"

	repo := newStubStudioRepo()
	staleSess, err := repo.CreateSession(context.Background(), &ImageStudioSession{UserID: 1, Title: "old"})
	require.NoError(t, err)
	staleTurn, err := repo.CreateTurn(context.Background(), &ImageStudioTurn{
		SessionID: staleSess.ID,
		UserID:    1,
		Prompt:    "interrupted",
		Model:     "gpt-image-1.5",
		Status:    imageStudioStatusRunning,
	})
	require.NoError(t, err)

	accID := int64(42)
	svc := NewAdminImageStudioService(
		repo,
		nil,
		stubStudioAccountRepo{acc: &Account{ID: accID, Name: "relay-1", Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive}},
		nil, nil, nil, nil, nil, nil, nil, cfg,
	)

	releaseSuccess := make(chan struct{})
	cancelObserved := make(chan struct{})
	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

	svc.batchRunner = func(ctx context.Context, _ *Group, _ *Account, model, prompt, _, _, _ string, _ int, _ []studioBinaryRef, _ []studioTurnText) (*studioAccountRunResult, error) {
		if prompt == "wait-cancel" {
			<-ctx.Done()
			close(cancelObserved)
			return nil, ctx.Err()
		}
		<-releaseSuccess
		require.NoError(t, ctx.Err())
		return &studioAccountRunResult{
			UpstreamModel: model,
			ResponseText:  "done",
			Outputs:       []studioRawOutput{{MimeType: "image/png", Data: pngBytes}},
		}, nil
	}

	reqCtx, reqCancel := context.WithCancel(context.Background())
	res, err := svc.Generate(reqCtx, 1, ImageStudioGenerateInput{
		Prompt:    "slow sunset",
		RouteMode: imageStudioRouteAccount,
		AccountID: &accID,
		Model:     "gpt-image-1.5",
		Count:     1,
	})
	reqCancel()
	require.NoError(t, err)
	require.Equal(t, imageStudioStatusRunning, res.Turn.Status)
	require.Equal(t, 1, res.Session.RunningCount)

	recovered, err := svc.GetTurn(context.Background(), staleTurn.ID)
	require.NoError(t, err)
	require.Equal(t, imageStudioStatusFailed, recovered.Status)
	require.Equal(t, imageStudioRestartReason, recovered.ErrorMessage)
	require.Equal(t, 1, repo.failCalls)

	close(releaseSuccess)
	require.Eventually(t, func() bool {
		got, getErr := svc.GetTurn(context.Background(), res.Turn.ID)
		return getErr == nil && got.Status == imageStudioStatusSucceeded && len(got.OutputAssets) == 1
	}, 2*time.Second, 10*time.Millisecond)

	cancelRes, err := svc.Generate(context.Background(), 1, ImageStudioGenerateInput{
		SessionID: res.Session.ID,
		Prompt:    "wait-cancel",
		RouteMode: imageStudioRouteAccount,
		AccountID: &accID,
		Model:     "gpt-image-1.5",
		Count:     1,
	})
	require.NoError(t, err)
	require.Equal(t, imageStudioStatusRunning, cancelRes.Turn.Status)

	cancelled, err := svc.CancelTurn(context.Background(), cancelRes.Turn.ID)
	require.NoError(t, err)
	require.Equal(t, imageStudioStatusFailed, cancelled.Status)
	require.Equal(t, imageStudioCancelReason, cancelled.ErrorMessage)

	select {
	case <-cancelObserved:
	case <-time.After(2 * time.Second):
		t.Fatal("expected background task context to be cancelled")
	}
}

func TestAdminImageStudioPresetsDedupAndSafeCleanup(t *testing.T) {
	cfg := &config.Config{}
	cfg.Pricing.DataDir = t.TempDir()
	cfg.JWT.Secret = "unit-test-secret"

	repo := newStubStudioRepo()
	accID := int64(42)
	svc := NewAdminImageStudioService(
		repo,
		nil,
		stubStudioAccountRepo{acc: &Account{ID: accID, Name: "relay-1", Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive}},
		nil, nil, nil, nil, nil, nil, nil, cfg,
	)

	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x01, 0x02}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)

	preset1, err := svc.CreatePreset(context.Background(), 1, ImageStudioCreatePresetInput{
		Name:    "固定主角",
		DataURL: dataURL,
	})
	require.NoError(t, err)
	require.NotEmpty(t, preset1.LocalKey)
	require.NotEmpty(t, preset1.URL)

	presetPath, err := svc.resolveSafeLocalPath(preset1.LocalKey)
	require.NoError(t, err)
	require.FileExists(t, presetPath)

	presetDup, err := svc.CreatePreset(context.Background(), 1, ImageStudioCreatePresetInput{
		Name:    "固定主角",
		DataURL: dataURL,
	})
	require.NoError(t, err)
	require.Equal(t, preset1.ID, presetDup.ID)
	require.Equal(t, preset1.LocalKey, presetDup.LocalKey)

	renamed, err := svc.UpdatePreset(context.Background(), preset1.ID, "女主正视图")
	require.NoError(t, err)
	require.Equal(t, "女主正视图", renamed.Name)

	refsByKey, _, err := svc.prepareReferenceImages(context.Background(), nil, ImageStudioGenerateInput{
		ReferenceAssetKeys: []string{preset1.LocalKey},
	})
	require.NoError(t, err)
	require.Len(t, refsByKey, 1)
	require.Equal(t, "女主正视图", refsByKey[0].Asset.Label)
	require.Equal(t, preset1.LocalKey, refsByKey[0].Asset.LocalKey)

	refsByUpload, _, err := svc.prepareReferenceImages(context.Background(), nil, ImageStudioGenerateInput{
		ReferenceUploads: []ImageStudioUploadInput{{Label: "重复上传", DataURL: dataURL}},
	})
	require.NoError(t, err)
	require.Len(t, refsByUpload, 1)
	require.Equal(t, preset1.LocalKey, refsByUpload[0].Asset.LocalKey)

	sess, err := repo.CreateSession(context.Background(), &ImageStudioSession{UserID: 1, Title: "test"})
	require.NoError(t, err)
	turn1, err := repo.CreateTurn(context.Background(), &ImageStudioTurn{
		SessionID:       sess.ID,
		UserID:          1,
		Prompt:          "use preset 1",
		Model:           "gpt-image-1.5",
		Status:          imageStudioStatusSucceeded,
		ReferenceAssets: []ImageStudioAsset{{LocalKey: preset1.LocalKey, Label: renamed.Name}},
	})
	require.NoError(t, err)
	turn2, err := repo.CreateTurn(context.Background(), &ImageStudioTurn{
		SessionID:       sess.ID,
		UserID:          1,
		Prompt:          "use preset 2",
		Model:           "gpt-image-1.5",
		Status:          imageStudioStatusSucceeded,
		ReferenceAssets: []ImageStudioAsset{{LocalKey: preset1.LocalKey, Label: renamed.Name}},
	})
	require.NoError(t, err)

	require.NoError(t, svc.DeleteTurn(context.Background(), turn1.ID))
	require.FileExists(t, presetPath)

	require.NoError(t, svc.DeletePreset(context.Background(), preset1.ID))
	require.FileExists(t, presetPath)

	require.NoError(t, svc.DeleteTurn(context.Background(), turn2.ID))
	_, statErr := os.Stat(presetPath)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

func TestAdminImageStudioGroupRoutingAndOpenAIEditFidelity(t *testing.T) {
	grp := &Group{ID: 7, Name: "image-group", Platform: PlatformOpenAI, Status: StatusActive}
	svc := NewAdminImageStudioService(
		nil, nil,
		stubStudioAccountRepo{
			schedulable: []Account{
				{
					ID: 1, Name: "only-2.5", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
					Status: StatusActive, Schedulable: true, Priority: 1,
					Credentials: map[string]any{"model_mapping": map[string]any{"gpt-image-2.5-sunburst": "gpt-image-2.5-sunburst"}},
				},
				{
					ID: 2, Name: "paused-2.6", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
					Status: StatusActive, Schedulable: false, Priority: 1,
					Credentials: map[string]any{"model_mapping": map[string]any{"gpt-image-2.6-sunburst": "gpt-image-2.6-sunburst"}},
				},
				{
					ID: 3, Name: "ok-2.6", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
					Status: StatusActive, Schedulable: true, Priority: 5,
					Credentials: map[string]any{"model_mapping": map[string]any{"gpt-image-2.6-sunburst": "gpt-image-2.6-sunburst"}},
				},
			},
		},
		nil, nil, nil, nil, nil, nil, nil, &config.Config{},
	)

	cands, err := svc.selectGroupCandidates(context.Background(), grp, "gpt-image-2.6-sunburst")
	require.NoError(t, err)
	require.Len(t, cands, 1)
	require.Equal(t, int64(3), cands[0].ID)

	_, err = svc.selectGroupCandidates(context.Background(), grp, "gpt-image-9.9")
	require.Error(t, err)

	refs := []studioBinaryRef{{MimeType: "image/png", Data: []byte{0x89, 0x50, 0x4E, 0x47}}}
	history := []studioTurnText{
		{UserPrompt: "黑紫万圣节南瓜机能外套角色自拍"},
	}
	composed := composeStudioPromptWithHistory("跪在地上双手叉腰，胸肌轮廓在内衣下明显", refs, history)
	require.Contains(t, composed, "黑紫万圣节南瓜机能外套角色自拍")
	require.Contains(t, composed, "跪在地上双手叉腰，胸肌轮廓在内衣下明显")
	require.Equal(t, "裸提示词", composeStudioPromptWithHistory("裸提示词", refs, nil))

	body, contentType, err := buildStudioOpenAIMultipartBody("gpt-image-2.6-sunburst", composed, 1, "1024x1536", "high", "high", refs)
	require.NoError(t, err)
	_, params, err := mime.ParseMediaType(contentType)
	require.NoError(t, err)
	form, err := multipart.NewReader(bytes.NewReader(body), params["boundary"]).ReadForm(1 << 20)
	require.NoError(t, err)
	defer func() { _ = form.RemoveAll() }()
	require.Equal(t, []string{"high"}, form.Value["input_fidelity"])
	require.Equal(t, []string{"high"}, form.Value["quality"])

	bodyAuto, contentTypeAuto, err := buildStudioOpenAIMultipartBody("gpt-image-2.6-sunburst", "edit", 1, "auto", "auto", "", refs)
	require.NoError(t, err)
	_, paramsAuto, err := mime.ParseMediaType(contentTypeAuto)
	require.NoError(t, err)
	formAuto, err := multipart.NewReader(bytes.NewReader(bodyAuto), paramsAuto["boundary"]).ReadForm(1 << 20)
	require.NoError(t, err)
	defer func() { _ = formAuto.RemoveAll() }()
	require.Empty(t, formAuto.Value["input_fidelity"])

	echoed := &studioAccountRunResult{
		ResponseText: composed,
		Outputs:      []studioRawOutput{{RevisedPrompt: composed}},
	}
	stripEchoedStudioResponseText(echoed, "跪在地上双手叉腰", composed)
	require.Empty(t, echoed.ResponseText)
	require.Empty(t, echoed.Outputs[0].RevisedPrompt)

	genuine := &studioAccountRunResult{
		ResponseText: "Adjusted outerwear to stay open",
		Outputs:      []studioRawOutput{{RevisedPrompt: "Adjusted outerwear to stay open"}},
	}
	stripEchoedStudioResponseText(genuine, "跪在地上双手叉腰", composed)
	require.Equal(t, "Adjusted outerwear to stay open", genuine.ResponseText)
	require.Equal(t, "Adjusted outerwear to stay open", genuine.Outputs[0].RevisedPrompt)
}

func TestAdminImageStudioThumbnailGenerationAndCleanup(t *testing.T) {
	cfg := &config.Config{}
	cfg.Pricing.DataDir = t.TempDir()
	cfg.JWT.Secret = "thumb-test-secret"

	svc := NewAdminImageStudioService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, cfg)
	largeImg := image.NewRGBA(image.Rect(0, 0, 1200, 800))
	for y := 0; y < 800; y += 10 {
		for x := 0; x < 1200; x += 10 {
			largeImg.Set(x, y, color.RGBA{R: 120, G: 80, B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, largeImg))

	asset, err := svc.saveAsset(context.Background(), "image/png", "#1", "", buf.Bytes())
	require.NoError(t, err)
	srcPath, err := svc.resolveSafeLocalPath(asset.LocalKey)
	require.NoError(t, err)

	mdPath, mdMime := svc.ResolveAssetThumbnail(asset.LocalKey, srcPath, "md")
	require.Equal(t, "image/jpeg", mdMime)
	require.FileExists(t, mdPath)
	f, err := os.Open(mdPath)
	require.NoError(t, err)
	mdCfg, _, err := image.DecodeConfig(f)
	_ = f.Close()
	require.NoError(t, err)
	require.Equal(t, 640, mdCfg.Width)
	require.LessOrEqual(t, mdCfg.Height, 640)

	smPath, smMime := svc.ResolveAssetThumbnail(asset.LocalKey, srcPath, "sm")
	require.Equal(t, "image/jpeg", smMime)
	require.FileExists(t, smPath)

	svc.cleanupLocalFiles([]ImageStudioAsset{asset})
	_, err = os.Stat(mdPath)
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = os.Stat(smPath)
	require.ErrorIs(t, err, os.ErrNotExist)
}
