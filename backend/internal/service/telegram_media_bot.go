package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const (
	SettingKeyTelegramMediaBotConfig = "telegram_media_bot_config"
	tgDeliveryPreview                = "preview"
	tgDeliveryDocument               = "document"
	tgDeliveryBoth                   = "both"
	tgMaxCachedMsgAssets             = 2000
	tgMaxTrackedSessions             = 50
	tgMaxListSessions                = 100
	tgGridPageSize                   = 6
	tgHistoryPageSize                = 5
	tgAlbumDebounce                  = 900 * time.Millisecond
	tgJumpTimeout                    = 5 * time.Minute
)

type TelegramMediaBotConfig struct {
	Enabled             bool     `json:"enabled"`
	BotTokenEncrypted   string   `json:"bot_token_encrypted,omitempty"`
	BotToken            string   `json:"-"`
	ProxyURL            string   `json:"proxy_url,omitempty"`
	PublicBaseURL       string   `json:"public_base_url,omitempty"`
	ActorUserID         int64    `json:"actor_user_id,omitempty"`
	AdminUserIDs        []int64  `json:"admin_user_ids"`
	AllowedUserIDs      []int64  `json:"allowed_user_ids"`
	AllowedChatIDs      []int64  `json:"allowed_chat_ids"`
	AllowedGroupIDs     []int64  `json:"allowed_group_ids"`
	AllowedModels       []string `json:"allowed_models"`
	DefaultGroupID      *int64   `json:"default_group_id,omitempty"`
	DefaultModel        string   `json:"default_model,omitempty"`
	DefaultVideoGroupID *int64   `json:"default_video_group_id,omitempty"`
	DefaultVideoModel   string   `json:"default_video_model,omitempty"`
	AllowUserPresets    bool     `json:"allow_user_presets"`
}

type TelegramMediaBotConfigView struct {
	Enabled             bool     `json:"enabled"`
	HasBotToken         bool     `json:"has_bot_token"`
	BotTokenMasked      string   `json:"bot_token_masked"`
	ProxyURL            string   `json:"proxy_url"`
	PublicBaseURL       string   `json:"public_base_url"`
	AdminUserIDs        []int64  `json:"admin_user_ids"`
	AllowedUserIDs      []int64  `json:"allowed_user_ids"`
	AllowedChatIDs      []int64  `json:"allowed_chat_ids"`
	AllowedGroupIDs     []int64  `json:"allowed_group_ids"`
	AllowedModels       []string `json:"allowed_models"`
	DefaultGroupID      *int64   `json:"default_group_id,omitempty"`
	DefaultModel        string   `json:"default_model"`
	DefaultVideoGroupID *int64   `json:"default_video_group_id,omitempty"`
	DefaultVideoModel   string   `json:"default_video_model"`
	AllowUserPresets    bool     `json:"allow_user_presets"`
	Running             bool     `json:"running"`
	BotUsername         string   `json:"bot_username"`
	BotFirstName        string   `json:"bot_first_name"`
	LastError           string   `json:"last_error"`
}

type TelegramMediaBotUpdateInput struct {
	Enabled             *bool     `json:"enabled"`
	BotToken            *string   `json:"bot_token"`
	ClearBotToken       bool      `json:"clear_bot_token"`
	ProxyURL            *string   `json:"proxy_url"`
	PublicBaseURL       *string   `json:"public_base_url"`
	AdminUserIDs        *[]int64  `json:"admin_user_ids"`
	AllowedUserIDs      *[]int64  `json:"allowed_user_ids"`
	AllowedChatIDs      *[]int64  `json:"allowed_chat_ids"`
	AllowedGroupIDs     *[]int64  `json:"allowed_group_ids"`
	AllowedModels       *[]string `json:"allowed_models"`
	DefaultGroupID      *int64    `json:"default_group_id"`
	DefaultModel        *string   `json:"default_model"`
	DefaultVideoGroupID *int64    `json:"default_video_group_id"`
	DefaultVideoModel   *string   `json:"default_video_model"`
	AllowUserPresets    *bool     `json:"allow_user_presets"`
}

type TelegramMediaBotTestResult struct {
	OK        bool   `json:"ok"`
	Username  string `json:"username,omitempty"`
	FirstName string `json:"first_name,omitempty"`
	BotID     int64  `json:"bot_id,omitempty"`
	Error     string `json:"error,omitempty"`
}

type tgStagedRef struct {
	Label       string `json:"label"`
	LocalKey    string `json:"local_key,omitempty"`
	FileID      string `json:"file_id,omitempty"`
	ThumbFileID string `json:"thumb_file_id,omitempty"`
}

type tgChatState struct {
	ActiveSessionID int64         `json:"active_session_id,omitempty"`
	SessionIDs      []int64       `json:"session_ids,omitempty"`
	MediaType       string        `json:"media_type"`
	RouteMode       string        `json:"route_mode"`
	GroupID         *int64        `json:"group_id,omitempty"`
	AccountID       *int64        `json:"account_id,omitempty"`
	Model           string        `json:"model,omitempty"`
	CustomModel     string        `json:"custom_model,omitempty"`
	AspectRatio     string        `json:"aspect_ratio"`
	ImageSize       string        `json:"image_size"`
	VideoDuration   int           `json:"video_duration"`
	ImageCount      int           `json:"image_count"`
	InputFidelity   string        `json:"input_fidelity"`
	MultiTurn       bool          `json:"multi_turn"`
	DeliveryMode    string        `json:"delivery_mode"`
	PresetKeys      []string      `json:"preset_keys,omitempty"`
	StagedRefs      []tgStagedRef `json:"staged_refs,omitempty"`
}

type tgAlbumBuffer struct {
	chatID   int64
	chatType string
	userID   int64
	firstMsg *tgMessage
	caption  string
	fileIDs  []string
	thumbIDs []string
	timer    *time.Timer
}

type tgMsgAssetEntry struct {
	chatID    int64
	localKeys []string
}

type tgJumpKey struct {
	chatID int64
	userID int64
}

type tgPendingJump struct {
	Target       string
	Mode         string
	Total        int
	PanelMsgID   int64
	PanelIsMedia bool
	PromptMsgID  int64
	ExpiresAt    time.Time
}

type TelegramMediaBotService struct {
	db          *sql.DB
	settingRepo SettingRepository
	encryptor   SecretEncryptor
	userRepo    UserRepository
	studioSvc   *AdminImageStudioService
	cfg         *config.Config

	mu          sync.RWMutex
	botCfg      TelegramMediaBotConfig
	botUsername string
	botName     string
	botID       int64
	running     bool
	lastError   string
	runCancel   context.CancelFunc
	runWG       sync.WaitGroup
	stopped     bool
	// reloadMu keeps concurrent config saves from starting two poll loops.
	reloadMu sync.Mutex

	queueMu    sync.Mutex
	chatQueues map[int64][]tgUpdate

	stateMu      sync.Mutex
	chatStates   map[int64]*tgChatState
	pendingJumps map[tgJumpKey]tgPendingJump
	watchedTurns map[int64]bool
	albumMu      sync.Mutex
	albums       map[string]*tgAlbumBuffer
	msgAssetMu   sync.Mutex
	msgAssets    map[int64]tgMsgAssetEntry
	msgAssetSeq  []int64
	replayMu     sync.Mutex
	replaying    map[int64]bool
	replayDelay  time.Duration
}

func NewTelegramMediaBotService(
	db *sql.DB,
	settingRepo SettingRepository,
	encryptor SecretEncryptor,
	userRepo UserRepository,
	studioSvc *AdminImageStudioService,
	cfg *config.Config,
) *TelegramMediaBotService {
	return &TelegramMediaBotService{
		db:           db,
		settingRepo:  settingRepo,
		encryptor:    encryptor,
		userRepo:     userRepo,
		studioSvc:    studioSvc,
		cfg:          cfg,
		botCfg:       defaultTelegramMediaBotConfig(),
		chatStates:   make(map[int64]*tgChatState),
		pendingJumps: make(map[tgJumpKey]tgPendingJump),
		watchedTurns: make(map[int64]bool),
		albums:       make(map[string]*tgAlbumBuffer),
		msgAssets:    make(map[int64]tgMsgAssetEntry),
		replaying:    make(map[int64]bool),
		replayDelay:  120 * time.Millisecond,
	}
}

func defaultTelegramMediaBotConfig() TelegramMediaBotConfig {
	return TelegramMediaBotConfig{
		AdminUserIDs:     []int64{},
		AllowedUserIDs:   []int64{},
		AllowedChatIDs:   []int64{},
		AllowedGroupIDs:  []int64{},
		AllowedModels:    []string{},
		AllowUserPresets: true,
	}
}

func normalizeTelegramBotConfig(c TelegramMediaBotConfig) TelegramMediaBotConfig {
	c.ProxyURL = strings.TrimSpace(c.ProxyURL)
	c.PublicBaseURL = strings.TrimRight(strings.TrimSpace(c.PublicBaseURL), "/")
	c.DefaultModel = strings.TrimSpace(c.DefaultModel)
	c.DefaultVideoModel = strings.TrimSpace(c.DefaultVideoModel)
	c.AdminUserIDs = dedupeInt64(c.AdminUserIDs, false)
	c.AllowedUserIDs = dedupeInt64(c.AllowedUserIDs, false)
	c.AllowedChatIDs = dedupeInt64(c.AllowedChatIDs, true)
	c.AllowedGroupIDs = dedupeInt64(c.AllowedGroupIDs, false)
	c.AllowedModels = dedupeTGStrings(c.AllowedModels)
	if c.DefaultGroupID != nil && *c.DefaultGroupID <= 0 {
		c.DefaultGroupID = nil
	}
	if c.DefaultVideoGroupID != nil && *c.DefaultVideoGroupID <= 0 {
		c.DefaultVideoGroupID = nil
	}
	return c
}

func dedupeInt64(in []int64, allowNegative bool) []int64 {
	out := make([]int64, 0, len(in))
	seen := make(map[int64]bool, len(in))
	for _, v := range in {
		if v == 0 || (!allowNegative && v < 0) || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func dedupeTGStrings(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, raw := range in {
		v := strings.TrimSpace(raw)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func maskTelegramToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	if len(token) <= 10 {
		return "****"
	}
	return token[:6] + "..." + token[len(token)-4:]
}

func (s *TelegramMediaBotService) loadConfigFromRepo(ctx context.Context) (TelegramMediaBotConfig, error) {
	cfg := defaultTelegramMediaBotConfig()
	if s.settingRepo == nil {
		return cfg, nil
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyTelegramMediaBotConfig)
	if err != nil || strings.TrimSpace(raw) == "" {
		return cfg, nil
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return defaultTelegramMediaBotConfig(), err
	}
	if cfg.BotTokenEncrypted != "" {
		if s.encryptor != nil {
			if dec, dErr := s.encryptor.Decrypt(cfg.BotTokenEncrypted); dErr == nil {
				cfg.BotToken = strings.TrimSpace(dec)
			} else {
				cfg.BotToken = ""
			}
		} else {
			cfg.BotToken = strings.TrimSpace(cfg.BotTokenEncrypted)
		}
	}
	return normalizeTelegramBotConfig(cfg), nil
}

func (s *TelegramMediaBotService) saveConfigToRepo(ctx context.Context, cfg TelegramMediaBotConfig) error {
	if s.settingRepo == nil {
		return errors.New("setting repository is not configured")
	}
	toStore := normalizeTelegramBotConfig(cfg)
	if strings.TrimSpace(cfg.BotToken) != "" {
		if s.encryptor != nil {
			enc, err := s.encryptor.Encrypt(strings.TrimSpace(cfg.BotToken))
			if err != nil {
				return fmt.Errorf("encrypt telegram bot token: %w", err)
			}
			toStore.BotTokenEncrypted = enc
		} else {
			toStore.BotTokenEncrypted = strings.TrimSpace(cfg.BotToken)
		}
	} else {
		toStore.BotTokenEncrypted = ""
	}
	raw, err := json.Marshal(toStore)
	if err != nil {
		return err
	}
	return s.settingRepo.Set(ctx, SettingKeyTelegramMediaBotConfig, string(raw))
}

func (s *TelegramMediaBotService) Start() {
	if s == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	loaded, err := s.loadConfigFromRepo(ctx)
	if err != nil {
		logger.LegacyPrintf("service.telegram_media_bot", "load config failed: %v", err)
	}
	s.mu.Lock()
	s.botCfg = loaded
	s.mu.Unlock()
	s.Reload()
}

func (s *TelegramMediaBotService) Stop() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.stopped = true
	cancel := s.runCancel
	s.runCancel = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.runWG.Wait()
}

func (s *TelegramMediaBotService) Reload() {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	prevCancel := s.runCancel
	s.runCancel = nil
	cfg := s.botCfg
	s.mu.Unlock()

	if prevCancel != nil {
		prevCancel()
	}
	s.runWG.Wait()

	if !cfg.Enabled || strings.TrimSpace(cfg.BotToken) == "" {
		s.mu.Lock()
		s.running = false
		s.botUsername = ""
		s.botName = ""
		s.botID = 0
		if cfg.Enabled && strings.TrimSpace(cfg.BotToken) == "" {
			s.lastError = "Bot Token 未配置"
		} else {
			s.lastError = ""
		}
		s.mu.Unlock()
		return
	}

	client, err := newTGClient(cfg.BotToken, cfg.ProxyURL)
	if err != nil {
		s.mu.Lock()
		s.running = false
		s.lastError = err.Error()
		s.mu.Unlock()
		return
	}

	runCtx, runCancel := context.WithCancel(context.Background())
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		runCancel()
		return
	}
	s.runCancel = runCancel
	s.running = true
	s.lastError = ""
	s.mu.Unlock()

	s.runWG.Add(1)
	go s.pollLoop(runCtx, client)
}

func (s *TelegramMediaBotService) pollLoop(ctx context.Context, client *tgClient) {
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
		s.runWG.Done()
	}()

	identified := s.identifyBot(ctx, client)
	var offset int64
	backoff := 2 * time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		updates, err := client.getUpdates(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			s.setLastError(err.Error())
			logger.LegacyPrintf("service.telegram_media_bot", "getUpdates error: %v", err)
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
		}
		backoff = 2 * time.Second
		s.setLastError("")
		if !identified {
			// Mentions and replies in groups only match once the identity is known.
			identified = s.identifyBot(ctx, client)
		}
		for i := range updates {
			u := updates[i]
			if u.UpdateID >= offset {
				offset = u.UpdateID + 1
			}
			s.dispatchUpdate(ctx, client, u)
		}
	}
}

func (s *TelegramMediaBotService) identifyBot(ctx context.Context, client *tgClient) bool {
	meCtx, meCancel := context.WithTimeout(ctx, 15*time.Second)
	me, err := client.getMe(meCtx)
	meCancel()
	if err != nil {
		s.setLastError(fmt.Sprintf("getMe failed: %v", err))
		logger.LegacyPrintf("service.telegram_media_bot", "getMe failed: %v", err)
		return false
	}
	s.mu.Lock()
	s.botUsername = me.Username
	s.botName = me.FirstName
	s.botID = me.ID
	s.lastError = ""
	s.mu.Unlock()
	cmdCtx, cmdCancel := context.WithTimeout(ctx, 15*time.Second)
	_ = client.setMyCommands(cmdCtx, defaultTelegramBotCommands())
	cmdCancel()
	logger.LegacyPrintf("service.telegram_media_bot", "started polling as @%s (id=%d)", me.Username, me.ID)
	return true
}

// dispatchUpdate handles messages of one chat strictly in arrival order, since
// the order photos arrive in is the order prompts number them. Chats do not
// wait for each other, and button presses never wait behind a message.
func (s *TelegramMediaBotService) dispatchUpdate(ctx context.Context, client *tgClient, u tgUpdate) {
	if u.CallbackQuery != nil || u.Message == nil {
		go s.handleUpdate(ctx, client, u)
		return
	}
	chatID := u.Message.Chat.ID
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	if s.chatQueues == nil {
		s.chatQueues = make(map[int64][]tgUpdate)
	}
	pending, busy := s.chatQueues[chatID]
	s.chatQueues[chatID] = append(pending, u)
	if !busy {
		go s.drainChatQueue(ctx, client, chatID)
	}
}

func (s *TelegramMediaBotService) drainChatQueue(ctx context.Context, client *tgClient, chatID int64) {
	for {
		s.queueMu.Lock()
		pending := s.chatQueues[chatID]
		if len(pending) == 0 {
			delete(s.chatQueues, chatID)
			s.queueMu.Unlock()
			return
		}
		s.chatQueues[chatID] = pending[1:]
		s.queueMu.Unlock()
		s.handleUpdate(ctx, client, pending[0])
	}
}

func (s *TelegramMediaBotService) setLastError(msg string) {
	s.mu.Lock()
	s.lastError = strings.TrimSpace(msg)
	s.mu.Unlock()
}

func (s *TelegramMediaBotService) GetConfigView(ctx context.Context) (*TelegramMediaBotConfigView, error) {
	s.mu.RLock()
	cfg := s.botCfg
	running := s.running
	username := s.botUsername
	name := s.botName
	lastErr := s.lastError
	s.mu.RUnlock()

	if cfg.BotToken == "" && cfg.BotTokenEncrypted == "" && s.settingRepo != nil {
		if loaded, err := s.loadConfigFromRepo(ctx); err == nil {
			s.mu.Lock()
			s.botCfg = loaded
			cfg = loaded
			s.mu.Unlock()
		}
	}
	return &TelegramMediaBotConfigView{
		Enabled:             cfg.Enabled,
		HasBotToken:         strings.TrimSpace(cfg.BotToken) != "",
		BotTokenMasked:      maskTelegramToken(cfg.BotToken),
		ProxyURL:            cfg.ProxyURL,
		PublicBaseURL:       cfg.PublicBaseURL,
		AdminUserIDs:        nonNilInt64(cfg.AdminUserIDs),
		AllowedUserIDs:      nonNilInt64(cfg.AllowedUserIDs),
		AllowedChatIDs:      nonNilInt64(cfg.AllowedChatIDs),
		AllowedGroupIDs:     nonNilStringsOrInt64(cfg.AllowedGroupIDs),
		AllowedModels:       nonNilStrings(cfg.AllowedModels),
		DefaultGroupID:      cfg.DefaultGroupID,
		DefaultModel:        cfg.DefaultModel,
		DefaultVideoGroupID: cfg.DefaultVideoGroupID,
		DefaultVideoModel:   cfg.DefaultVideoModel,
		AllowUserPresets:    cfg.AllowUserPresets,
		Running:             running,
		BotUsername:         username,
		BotFirstName:        name,
		LastError:           lastErr,
	}, nil
}

func (s *TelegramMediaBotService) UpdateConfig(ctx context.Context, actorUserID int64, in TelegramMediaBotUpdateInput) (*TelegramMediaBotConfigView, error) {
	s.mu.Lock()
	cfg := s.botCfg
	s.mu.Unlock()

	if in.Enabled != nil {
		cfg.Enabled = *in.Enabled
	}
	if in.ClearBotToken {
		cfg.BotToken = ""
		cfg.BotTokenEncrypted = ""
	} else if in.BotToken != nil && strings.TrimSpace(*in.BotToken) != "" {
		cfg.BotToken = strings.TrimSpace(*in.BotToken)
	}
	if in.ProxyURL != nil {
		cfg.ProxyURL = strings.TrimSpace(*in.ProxyURL)
	}
	if in.PublicBaseURL != nil {
		cfg.PublicBaseURL = strings.TrimSpace(*in.PublicBaseURL)
	}
	if in.AdminUserIDs != nil {
		cfg.AdminUserIDs = *in.AdminUserIDs
	}
	if in.AllowedUserIDs != nil {
		cfg.AllowedUserIDs = *in.AllowedUserIDs
	}
	if in.AllowedChatIDs != nil {
		cfg.AllowedChatIDs = *in.AllowedChatIDs
	}
	if in.AllowedGroupIDs != nil {
		cfg.AllowedGroupIDs = *in.AllowedGroupIDs
	}
	if in.AllowedModels != nil {
		cfg.AllowedModels = *in.AllowedModels
	}
	if in.DefaultGroupID != nil {
		cfg.DefaultGroupID = in.DefaultGroupID
	}
	if in.DefaultModel != nil {
		cfg.DefaultModel = *in.DefaultModel
	}
	if in.DefaultVideoGroupID != nil {
		cfg.DefaultVideoGroupID = in.DefaultVideoGroupID
	}
	if in.DefaultVideoModel != nil {
		cfg.DefaultVideoModel = *in.DefaultVideoModel
	}
	if in.AllowUserPresets != nil {
		cfg.AllowUserPresets = *in.AllowUserPresets
	}
	if actorUserID > 0 {
		cfg.ActorUserID = actorUserID
	}
	cfg = normalizeTelegramBotConfig(cfg)
	if cfg.ProxyURL != "" {
		if _, err := newTGClient("test", cfg.ProxyURL); err != nil {
			return nil, err
		}
	}
	if err := s.saveConfigToRepo(ctx, cfg); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.botCfg = cfg
	s.mu.Unlock()
	s.Reload()
	return s.GetConfigView(ctx)
}

func (s *TelegramMediaBotService) TestConnection(ctx context.Context, overrideToken, overrideProxy string) (*TelegramMediaBotTestResult, error) {
	s.mu.RLock()
	token := s.botCfg.BotToken
	proxy := s.botCfg.ProxyURL
	s.mu.RUnlock()
	if strings.TrimSpace(overrideToken) != "" {
		token = strings.TrimSpace(overrideToken)
	}
	if strings.TrimSpace(overrideProxy) != "" {
		proxy = strings.TrimSpace(overrideProxy)
	}
	if strings.TrimSpace(token) == "" {
		return &TelegramMediaBotTestResult{OK: false, Error: "请先填写 Bot Token"}, nil
	}
	client, err := newTGClient(token, proxy)
	if err != nil {
		return &TelegramMediaBotTestResult{OK: false, Error: err.Error()}, nil
	}
	tCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	me, err := client.getMe(tCtx)
	if err != nil {
		return &TelegramMediaBotTestResult{OK: false, Error: err.Error()}, nil
	}
	return &TelegramMediaBotTestResult{OK: true, Username: me.Username, FirstName: me.FirstName, BotID: me.ID}, nil
}

func (s *TelegramMediaBotService) currentConfig() TelegramMediaBotConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.botCfg
}

func (s *TelegramMediaBotService) resolveActorUserID(ctx context.Context) int64 {
	cfg := s.currentConfig()
	if cfg.ActorUserID > 0 {
		return cfg.ActorUserID
	}
	if s.userRepo != nil {
		if admin, err := s.userRepo.GetFirstAdmin(ctx); err == nil && admin != nil && admin.ID > 0 {
			return admin.ID
		}
	}
	return 1
}

func (s *TelegramMediaBotService) isAdminUser(cfg TelegramMediaBotConfig, userID int64) bool {
	return userID > 0 && slices.Contains(cfg.AdminUserIDs, userID)
}

func (s *TelegramMediaBotService) isAuthorized(cfg TelegramMediaBotConfig, chatID int64, chatType string, userID int64) bool {
	if s.isAdminUser(cfg, userID) {
		return true
	}
	if chatType == "private" {
		return userID > 0 && slices.Contains(cfg.AllowedUserIDs, userID)
	}
	return slices.Contains(cfg.AllowedChatIDs, chatID)
}

func cloneTGChatState(st *tgChatState) *tgChatState {
	cp := *st
	if st.GroupID != nil {
		v := *st.GroupID
		cp.GroupID = &v
	}
	if st.AccountID != nil {
		v := *st.AccountID
		cp.AccountID = &v
	}
	cp.SessionIDs = slices.Clone(st.SessionIDs)
	cp.PresetKeys = slices.Clone(st.PresetKeys)
	cp.StagedRefs = slices.Clone(st.StagedRefs)
	return &cp
}

func (s *TelegramMediaBotService) getChatState(ctx context.Context, chatID int64) *tgChatState {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	return cloneTGChatState(s.chatStateLocked(ctx, chatID))
}

// updateChatState applies a change to the latest state. Use it instead of
// getChatState followed by saveChatState whenever something slow happens in
// between, or when the change adds to the state rather than replacing it.
func (s *TelegramMediaBotService) updateChatState(ctx context.Context, chatID int64, change func(st *tgChatState)) *tgChatState {
	s.stateMu.Lock()
	st := cloneTGChatState(s.chatStateLocked(ctx, chatID))
	change(st)
	normalizeTGChatState(st)
	s.chatStates[chatID] = st
	result := cloneTGChatState(st)
	s.stateMu.Unlock()
	s.persistChatState(ctx, chatID, result)
	return result
}

func (s *TelegramMediaBotService) chatStateLocked(ctx context.Context, chatID int64) *tgChatState {
	if st, ok := s.chatStates[chatID]; ok {
		return st
	}
	st := s.defaultChatState()
	if s.db != nil {
		var raw []byte
		err := s.db.QueryRowContext(ctx, `SELECT state FROM telegram_media_bot_states WHERE chat_id = $1`, chatID).Scan(&raw)
		if err == nil && len(raw) > 0 {
			_ = json.Unmarshal(raw, st)
		}
	}
	normalizeTGChatState(st)
	s.chatStates[chatID] = st
	return st
}

func (s *TelegramMediaBotService) saveChatState(ctx context.Context, chatID int64, st *tgChatState) {
	normalizeTGChatState(st)
	cp := cloneTGChatState(st)
	s.stateMu.Lock()
	s.chatStates[chatID] = cp
	s.stateMu.Unlock()
	s.persistChatState(ctx, chatID, cp)
}

func (s *TelegramMediaBotService) persistChatState(ctx context.Context, chatID int64, st *tgChatState) {
	if s.db == nil {
		return
	}
	raw, err := json.Marshal(st)
	if err != nil {
		return
	}
	_, _ = s.db.ExecContext(ctx, `
		INSERT INTO telegram_media_bot_states (chat_id, state, updated_at)
		VALUES ($1, $2::jsonb, NOW())
		ON CONFLICT (chat_id) DO UPDATE SET state = EXCLUDED.state, updated_at = NOW()
	`, chatID, string(raw))
}

func (s *TelegramMediaBotService) defaultChatState() *tgChatState {
	cfg := s.currentConfig()
	return &tgChatState{
		MediaType:     imageStudioMediaImage,
		RouteMode:     imageStudioRouteGroup,
		GroupID:       cfg.DefaultGroupID,
		Model:         cfg.DefaultModel,
		AspectRatio:   "1:1",
		ImageSize:     "1K",
		VideoDuration: 5,
		ImageCount:    1,
		InputFidelity: "auto",
		MultiTurn:     true,
		DeliveryMode:  tgDeliveryPreview,
	}
}

func normalizeTGChatState(st *tgChatState) {
	st.MediaType = normalizeStudioMediaType(st.MediaType)
	st.RouteMode = normalizeStudioRouteMode(st.RouteMode)
	st.AspectRatio = normalizeStudioAspectRatio(st.AspectRatio)
	if st.MediaType == imageStudioMediaVideo {
		st.ImageSize = normalizeStudioVideoResolution(st.ImageSize)
	} else {
		st.ImageSize = normalizeStudioImageSize(st.ImageSize)
	}
	st.VideoDuration = normalizeStudioVideoDuration(st.VideoDuration)
	if st.ImageCount < 1 || st.ImageCount > 4 {
		st.ImageCount = 1
	}
	switch st.DeliveryMode {
	case tgDeliveryPreview, tgDeliveryDocument, tgDeliveryBoth:
	default:
		st.DeliveryMode = tgDeliveryPreview
	}
	switch st.InputFidelity {
	case "auto", "low", "high":
	default:
		st.InputFidelity = "auto"
	}
	if len(st.SessionIDs) > tgMaxTrackedSessions {
		st.SessionIDs = st.SessionIDs[:tgMaxTrackedSessions]
	}
	if len(st.StagedRefs) > imageStudioMaxRefs {
		st.StagedRefs = st.StagedRefs[:imageStudioMaxRefs]
	}
}

func (s *TelegramMediaBotService) trackSession(st *tgChatState, sessionID int64) {
	if sessionID <= 0 {
		return
	}
	st.ActiveSessionID = sessionID
	next := []int64{sessionID}
	for _, id := range st.SessionIDs {
		if id != sessionID {
			next = append(next, id)
		}
		if len(next) >= tgMaxTrackedSessions {
			break
		}
	}
	st.SessionIDs = next
}

func (s *TelegramMediaBotService) recordMsgAssets(chatID, msgID int64, keys []string) {
	if msgID <= 0 || len(keys) == 0 {
		return
	}
	s.msgAssetMu.Lock()
	defer s.msgAssetMu.Unlock()
	if _, exists := s.msgAssets[msgID]; !exists {
		s.msgAssetSeq = append(s.msgAssetSeq, msgID)
		if len(s.msgAssetSeq) > tgMaxCachedMsgAssets {
			evict := s.msgAssetSeq[0]
			s.msgAssetSeq = s.msgAssetSeq[1:]
			delete(s.msgAssets, evict)
		}
	}
	s.msgAssets[msgID] = tgMsgAssetEntry{chatID: chatID, localKeys: slices.Clone(keys)}
}

func (s *TelegramMediaBotService) lookupMsgAssets(chatID, msgID int64) []string {
	s.msgAssetMu.Lock()
	defer s.msgAssetMu.Unlock()
	entry, ok := s.msgAssets[msgID]
	if !ok || entry.chatID != chatID {
		return nil
	}
	return slices.Clone(entry.localKeys)
}

func (s *TelegramMediaBotService) tryBeginReplay(chatID int64) bool {
	s.replayMu.Lock()
	defer s.replayMu.Unlock()
	if s.replaying == nil {
		s.replaying = make(map[int64]bool)
	}
	if s.replaying[chatID] {
		return false
	}
	s.replaying[chatID] = true
	return true
}

func (s *TelegramMediaBotService) endReplay(chatID int64) {
	s.replayMu.Lock()
	delete(s.replaying, chatID)
	s.replayMu.Unlock()
}

func (s *TelegramMediaBotService) setPendingJump(chatID, userID int64, p tgPendingJump) {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	if s.pendingJumps == nil {
		s.pendingJumps = make(map[tgJumpKey]tgPendingJump)
	}
	if len(s.pendingJumps) >= 256 {
		now := time.Now()
		for k, v := range s.pendingJumps {
			if now.After(v.ExpiresAt) {
				delete(s.pendingJumps, k)
			}
		}
	}
	s.pendingJumps[tgJumpKey{chatID: chatID, userID: userID}] = p
}

func (s *TelegramMediaBotService) peekPendingJump(chatID, userID int64) (tgPendingJump, bool) {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	key := tgJumpKey{chatID: chatID, userID: userID}
	p, ok := s.pendingJumps[key]
	if !ok {
		return tgPendingJump{}, false
	}
	if time.Now().After(p.ExpiresAt) {
		delete(s.pendingJumps, key)
		return tgPendingJump{}, false
	}
	return p, true
}

func (s *TelegramMediaBotService) isPendingJumpPrompt(chatID, userID, promptMsgID int64) bool {
	if promptMsgID <= 0 {
		return false
	}
	p, ok := s.peekPendingJump(chatID, userID)
	return ok && p.PromptMsgID == promptMsgID
}

func (s *TelegramMediaBotService) clearPendingJump(ctx context.Context, client *tgClient, chatID, userID int64) {
	s.stateMu.Lock()
	key := tgJumpKey{chatID: chatID, userID: userID}
	p, ok := s.pendingJumps[key]
	if ok {
		delete(s.pendingJumps, key)
	}
	s.stateMu.Unlock()
	if ok && client != nil && p.PromptMsgID > 0 {
		client.deleteMessage(ctx, chatID, p.PromptMsgID)
	}
}

func (s *TelegramMediaBotService) beginWatchTurn(turnID int64) {
	s.stateMu.Lock()
	if s.watchedTurns == nil {
		s.watchedTurns = make(map[int64]bool)
	}
	s.watchedTurns[turnID] = false
	s.stateMu.Unlock()
}

func (s *TelegramMediaBotService) markWatchTurnCancelAcked(turnID int64) {
	s.stateMu.Lock()
	if _, ok := s.watchedTurns[turnID]; ok {
		s.watchedTurns[turnID] = true
	}
	s.stateMu.Unlock()
}

func (s *TelegramMediaBotService) endWatchTurn(turnID int64) bool {
	s.stateMu.Lock()
	acked := s.watchedTurns[turnID]
	delete(s.watchedTurns, turnID)
	s.stateMu.Unlock()
	return acked
}

func tgEsc(s string) string { return html.EscapeString(s) }

func nonNilInt64(in []int64) []int64 {
	if in == nil {
		return []int64{}
	}
	return in
}

func nonNilStringsOrInt64(in []int64) []int64 { return nonNilInt64(in) }

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
