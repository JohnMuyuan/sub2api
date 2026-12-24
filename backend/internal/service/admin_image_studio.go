package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagetrace"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	"golang.org/x/sync/singleflight"
)

const (
	imageStudioRouteGroup       = "group"
	imageStudioRouteAccount     = "account"
	imageStudioInternalKey      = "Image Studio"
	imageStudioStatusRunning    = "running"
	imageStudioStatusSucceeded  = "succeeded"
	imageStudioStatusFailed     = "failed"
	imageStudioAssetURLTTL      = 24 * time.Hour
	imageStudioAssetURLBucket   = 6 * time.Hour
	imageStudioTaskTimeout      = 30 * time.Minute
	imageStudioMaxRefBytes      = 20 << 20
	imageStudioMaxRefs          = 14
	imageStudioMaxThumbPixels   = 64_000_000
	imageStudioThumbConcurrency = 4
	imageStudioMaxFailovers     = 3
	imageStudioCancelReason     = "generation cancelled"
	imageStudioTimeoutReason    = "generation timed out"
	// ImageStudioRestartReason marks turns whose process is gone; see UpdateTurn.
	ImageStudioRestartReason = "server restarted while generating"
)

var (
	ErrImageStudioSessionNotFound = infraerrors.NotFound("IMAGE_STUDIO_SESSION_NOT_FOUND", "image studio session not found")
	ErrImageStudioTurnNotFound    = infraerrors.NotFound("IMAGE_STUDIO_TURN_NOT_FOUND", "image studio turn not found")
	ErrImageStudioPresetNotFound  = infraerrors.NotFound("IMAGE_STUDIO_PRESET_NOT_FOUND", "image studio preset not found")
	ErrImageStudioAssetForbidden  = infraerrors.Forbidden("IMAGE_STUDIO_ASSET_FORBIDDEN", "invalid or expired image asset signature")
	ErrImageStudioAssetNotFound   = infraerrors.NotFound("IMAGE_STUDIO_ASSET_NOT_FOUND", "image studio asset not found")
)

type ImageStudioAsset struct {
	AssetID       string `json:"asset_id"`
	MimeType      string `json:"mime_type"`
	Label         string `json:"label,omitempty"`
	SizeBytes     int64  `json:"size_bytes"`
	LocalKey      string `json:"local_key"`
	RemoteURL     string `json:"remote_url,omitempty"`
	RevisedPrompt string `json:"revised_prompt,omitempty"`
	URL           string `json:"url,omitempty"`
}

type ImageStudioPreset struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	AssetID   string    `json:"asset_id"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	LocalKey  string    `json:"local_key"`
	RemoteURL string    `json:"remote_url,omitempty"`
	SHA256    string    `json:"-"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ImageStudioCreatePresetInput struct {
	Name     string `json:"name"`
	DataURL  string `json:"data_url"`
	LocalKey string `json:"local_key"`
}

type ImageStudioSession struct {
	ID            int64             `json:"id"`
	UserID        int64             `json:"user_id"`
	Title         string            `json:"title"`
	MediaType     string            `json:"media_type"`
	RouteMode     string            `json:"route_mode"`
	GroupID       *int64            `json:"group_id,omitempty"`
	AccountID     *int64            `json:"account_id,omitempty"`
	Model         string            `json:"model"`
	AspectRatio   string            `json:"aspect_ratio"`
	ImageSize     string            `json:"image_size"`
	Duration      int               `json:"duration,omitempty"`
	ImageCount    int               `json:"image_count"`
	MultiTurn     bool              `json:"multi_turn"`
	TurnCount     int               `json:"turn_count"`
	RunningCount  int               `json:"running_count"`
	LastModel     string            `json:"last_model,omitempty"`
	CoverURL      string            `json:"cover_url,omitempty"`
	CoverMimeType string            `json:"cover_mime_type,omitempty"`
	CoverAsset    *ImageStudioAsset `json:"-"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

type ImageStudioTurn struct {
	ID              int64              `json:"id"`
	SessionID       int64              `json:"session_id"`
	UserID          int64              `json:"user_id"`
	MediaType       string             `json:"media_type"`
	Prompt          string             `json:"prompt"`
	Model           string             `json:"model"`
	UpstreamModel   string             `json:"upstream_model,omitempty"`
	RouteMode       string             `json:"route_mode"`
	GroupID         *int64             `json:"group_id,omitempty"`
	GroupName       string             `json:"group_name,omitempty"`
	AccountID       *int64             `json:"account_id,omitempty"`
	AccountName     string             `json:"account_name,omitempty"`
	Platform        string             `json:"platform,omitempty"`
	AspectRatio     string             `json:"aspect_ratio"`
	ImageSize       string             `json:"image_size"`
	Duration        int                `json:"duration,omitempty"`
	RequestedCount  int                `json:"requested_count"`
	Status          string             `json:"status"`
	ResponseText    string             `json:"response_text,omitempty"`
	ErrorMessage    string             `json:"error_message,omitempty"`
	LatencyMs       int64              `json:"latency_ms"`
	ReferenceAssets []ImageStudioAsset `json:"reference_assets"`
	OutputAssets    []ImageStudioAsset `json:"output_assets"`
	CreatedAt       time.Time          `json:"created_at"`
}

type ImageStudioSessionDetail struct {
	Session *ImageStudioSession `json:"session"`
	Turns   []*ImageStudioTurn  `json:"turns"`
}

type ImageStudioGalleryTurnRow struct {
	SessionTitle string
	Turn         ImageStudioTurn
}

type ImageStudioGalleryItem struct {
	Asset         ImageStudioAsset `json:"asset"`
	TurnID        int64            `json:"turn_id"`
	SessionID     int64            `json:"session_id"`
	SessionTitle  string           `json:"session_title"`
	MediaType     string           `json:"media_type"`
	Prompt        string           `json:"prompt"`
	Model         string           `json:"model"`
	UpstreamModel string           `json:"upstream_model,omitempty"`
	RouteMode     string           `json:"route_mode"`
	GroupName     string           `json:"group_name,omitempty"`
	AccountName   string           `json:"account_name,omitempty"`
	Platform      string           `json:"platform,omitempty"`
	AspectRatio   string           `json:"aspect_ratio"`
	ImageSize     string           `json:"image_size"`
	Duration      int              `json:"duration,omitempty"`
	LatencyMs     int64            `json:"latency_ms"`
	CreatedAt     time.Time        `json:"created_at"`
}

type ImageStudioCatalogGroup struct {
	ID                   int64    `json:"id"`
	Name                 string   `json:"name"`
	Platform             string   `json:"platform"`
	AllowImageGeneration bool     `json:"allow_image_generation"`
	SupportsVideo        bool     `json:"supports_video"`
	AccountCount         int      `json:"account_count"`
	Models               []string `json:"models"`
	VideoModels          []string `json:"video_models,omitempty"`
}

type ImageStudioCatalogAccount struct {
	ID            int64    `json:"id"`
	Name          string   `json:"name"`
	Platform      string   `json:"platform"`
	Type          string   `json:"type"`
	SupportsVideo bool     `json:"supports_video"`
	GroupIDs      []int64  `json:"group_ids"`
	Models        []string `json:"models"`
	VideoModels   []string `json:"video_models,omitempty"`
}

type ImageStudioCatalog struct {
	Groups   []ImageStudioCatalogGroup   `json:"groups"`
	Accounts []ImageStudioCatalogAccount `json:"accounts"`
	Storage  struct {
		S3Enabled bool   `json:"s3_enabled"`
		LocalDir  string `json:"local_dir"`
	} `json:"storage"`
}

type ImageStudioUploadInput struct {
	Label   string `json:"label"`
	DataURL string `json:"data_url"`
}

type ImageStudioGenerateInput struct {
	SessionID     int64  `json:"session_id"`
	MediaType     string `json:"media_type"`
	Prompt        string `json:"prompt"`
	RouteMode     string `json:"route_mode"`
	GroupID       *int64 `json:"group_id"`
	AccountID     *int64 `json:"account_id"`
	Model         string `json:"model"`
	AspectRatio   string `json:"aspect_ratio"`
	ImageSize     string `json:"image_size"`
	Duration      int    `json:"duration"`
	InputFidelity string `json:"input_fidelity"`
	Count         int    `json:"count"`
	MultiTurn     bool   `json:"multi_turn"`
	// References is the ordered list: its first entry is "image 1". When set, the
	// two unordered legacy lists below are ignored.
	References         []ImageStudioReferenceInput `json:"references"`
	ReferenceAssetKeys []string                    `json:"reference_asset_keys"`
	ReferenceUploads   []ImageStudioUploadInput    `json:"reference_uploads"`
}

// ImageStudioReferenceInput is either a stored asset or an uploaded data URL.
type ImageStudioReferenceInput struct {
	AssetKey string `json:"asset_key"`
	Label    string `json:"label"`
	DataURL  string `json:"data_url"`
}

type ImageStudioGenerateResult struct {
	Session *ImageStudioSession `json:"session"`
	Turn    *ImageStudioTurn    `json:"turn"`
}

type AdminImageStudioRepository interface {
	CreateSession(ctx context.Context, session *ImageStudioSession) (*ImageStudioSession, error)
	GetSession(ctx context.Context, id int64) (*ImageStudioSession, error)
	ListSessions(ctx context.Context, search string, limit int) ([]*ImageStudioSession, error)
	UpdateSession(ctx context.Context, session *ImageStudioSession) (*ImageStudioSession, error)
	DeleteSession(ctx context.Context, id int64) ([]ImageStudioAsset, error)
	CreateTurn(ctx context.Context, turn *ImageStudioTurn) (*ImageStudioTurn, error)
	GetTurn(ctx context.Context, turnID int64) (*ImageStudioTurn, error)
	UpdateTurn(ctx context.Context, turn *ImageStudioTurn) (*ImageStudioTurn, error)
	ListTurnsBySession(ctx context.Context, sessionID int64) ([]*ImageStudioTurn, error)
	DeleteTurn(ctx context.Context, turnID int64) ([]ImageStudioAsset, error)
	FailRunningTurns(ctx context.Context, reason string) error
	ListGalleryTurns(ctx context.Context, search string, offset, limit int) ([]*ImageStudioGalleryTurnRow, int64, error)
	ListPresets(ctx context.Context) ([]*ImageStudioPreset, error)
	CreatePreset(ctx context.Context, preset *ImageStudioPreset) (*ImageStudioPreset, error)
	UpdatePresetName(ctx context.Context, id int64, name string) (*ImageStudioPreset, error)
	DeletePreset(ctx context.Context, id int64) (*ImageStudioPreset, error)
	FindPresetByLocalKey(ctx context.Context, localKey string) (*ImageStudioPreset, error)
	FindPresetBySHA256(ctx context.Context, sum string) (*ImageStudioPreset, error)
	ListReferencedLocalKeys(ctx context.Context, keys []string) (map[string]struct{}, error)
}

type activeStudioTask struct {
	sessionID int64
	cancel    context.CancelFunc
}

type AdminImageStudioService struct {
	repo            AdminImageStudioRepository
	groupRepo       GroupRepository
	accountRepo     AccountRepository
	apiKeyRepo      APIKeyRepository
	usageLogRepo    UsageLogRepository
	billingService  *BillingService
	accountTestSvc  *AccountTestService
	openAIGateway   *OpenAIGatewayService
	antigravitySvc  *AntigravityGatewayService
	storageSettings *ImageStorageSettingService
	cfg             *config.Config

	internalKeyMu   sync.Mutex
	recoverMu       sync.Mutex
	recovered       bool
	bootTime        time.Time
	ephemeralSecret []byte
	thumbGroup      singleflight.Group
	thumbSem        chan struct{}
	activeMu        sync.Mutex
	activeTasks     map[int64]activeStudioTask
	batchRunner     func(ctx context.Context, group *Group, account *Account, model, prompt, aspectRatio, imageSize, inputFidelity string, count int, refs []studioBinaryRef, history []studioTurnText) (*studioAccountRunResult, error)
}

func NewAdminImageStudioService(
	repo AdminImageStudioRepository,
	groupRepo GroupRepository,
	accountRepo AccountRepository,
	apiKeyRepo APIKeyRepository,
	usageLogRepo UsageLogRepository,
	billingService *BillingService,
	accountTestSvc *AccountTestService,
	openAIGateway *OpenAIGatewayService,
	antigravitySvc *AntigravityGatewayService,
	storageSettings *ImageStorageSettingService,
	cfg *config.Config,
) *AdminImageStudioService {
	ephemeral := make([]byte, 32)
	_, _ = rand.Read(ephemeral)
	return &AdminImageStudioService{
		repo:            repo,
		groupRepo:       groupRepo,
		accountRepo:     accountRepo,
		apiKeyRepo:      apiKeyRepo,
		usageLogRepo:    usageLogRepo,
		billingService:  billingService,
		accountTestSvc:  accountTestSvc,
		openAIGateway:   openAIGateway,
		antigravitySvc:  antigravitySvc,
		storageSettings: storageSettings,
		cfg:             cfg,
		bootTime:        time.Now(),
		ephemeralSecret: ephemeral,
		thumbSem:        make(chan struct{}, imageStudioThumbConcurrency),
		activeTasks:     make(map[int64]activeStudioTask),
	}
}

func (s *AdminImageStudioService) studioBaseDir() string {
	base := "./data"
	if s.cfg != nil && strings.TrimSpace(s.cfg.Pricing.DataDir) != "" {
		base = strings.TrimSpace(s.cfg.Pricing.DataDir)
	}
	return filepath.Join(base, "admin-image-studio")
}

func (s *AdminImageStudioService) signingSecret() []byte {
	if s.cfg != nil && strings.TrimSpace(s.cfg.JWT.Secret) != "" {
		mac := hmac.New(sha256.New, []byte(strings.TrimSpace(s.cfg.JWT.Secret)))
		_, _ = mac.Write([]byte("image-studio-asset-v1"))
		return mac.Sum(nil)
	}
	if len(s.ephemeralSecret) > 0 {
		return s.ephemeralSecret
	}
	fallback := make([]byte, 32)
	_, _ = rand.Read(fallback)
	s.ephemeralSecret = fallback
	return fallback
}

func (s *AdminImageStudioService) signAssetURL(localKey string) string {
	localKey = strings.TrimSpace(localKey)
	if localKey == "" {
		return ""
	}
	// Quantize expiry to 6h buckets while guaranteeing >= 24h validity so browser
	// Cache-Control works across polls and page refreshes.
	exp := time.Now().UTC().Truncate(imageStudioAssetURLBucket).Add(imageStudioAssetURLTTL + imageStudioAssetURLBucket).Unix()
	mac := hmac.New(sha256.New, s.signingSecret())
	_, _ = mac.Write([]byte(localKey))
	_, _ = mac.Write([]byte("|"))
	_, _ = mac.Write([]byte(strconv.FormatInt(exp, 10)))
	sig := hex.EncodeToString(mac.Sum(nil))
	q := url.Values{}
	q.Set("key", localKey)
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", sig)
	return "/api/v1/image-studio-assets?" + q.Encode()
}

func (s *AdminImageStudioService) VerifyAndResolveAsset(localKey string, exp int64, sig string) (string, string, error) {
	localKey = strings.TrimSpace(localKey)
	if localKey == "" || exp < time.Now().Unix() || strings.TrimSpace(sig) == "" {
		return "", "", ErrImageStudioAssetForbidden
	}
	mac := hmac.New(sha256.New, s.signingSecret())
	_, _ = mac.Write([]byte(localKey))
	_, _ = mac.Write([]byte("|"))
	_, _ = mac.Write([]byte(strconv.FormatInt(exp, 10)))
	expected := mac.Sum(nil)
	provided, err := hex.DecodeString(strings.TrimSpace(sig))
	if err != nil || !hmac.Equal(expected, provided) {
		return "", "", ErrImageStudioAssetForbidden
	}
	fullPath, err := s.resolveSafeLocalPath(localKey)
	if err != nil {
		return "", "", ErrImageStudioAssetForbidden
	}
	info, statErr := os.Stat(fullPath)
	if statErr != nil || info.IsDir() {
		return "", "", ErrImageStudioAssetNotFound
	}
	mimeType := studioMimeFromPath(fullPath)
	if mimeType == "application/octet-stream" {
		mimeType = "image/png"
	}
	return fullPath, mimeType, nil
}

func normalizeStudioThumbPreset(raw string) (string, int) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "sm", "small":
		return "sm", 240
	case "1", "true", "md", "medium":
		return "md", 640
	case "lg", "large":
		return "lg", 1280
	default:
		return "", 0
	}
}

func (s *AdminImageStudioService) thumbnailCachePath(localKey, preset string) string {
	return filepath.Join(s.studioBaseDir(), ".thumbs", preset, studioSHA256Hex([]byte(localKey))+".jpg")
}

func (s *AdminImageStudioService) removeCachedThumbnails(localKey string) {
	for _, preset := range []string{"sm", "md"} {
		_ = os.Remove(s.thumbnailCachePath(localKey, preset))
	}
}

// ResolveAssetThumbnail returns a cached JPEG thumbnail for supported images,
// falling back to the original file if resizing is unnecessary or unsupported.
func (s *AdminImageStudioService) ResolveAssetThumbnail(localKey, fullPath, thumbMode string) (string, string) {
	preset, maxEdge := normalizeStudioThumbPreset(thumbMode)
	if preset == "" || maxEdge <= 0 {
		return fullPath, ""
	}
	srcInfo, err := os.Stat(fullPath)
	if err != nil {
		return fullPath, ""
	}
	thumbPath := s.thumbnailCachePath(localKey, preset)
	if thumbInfo, statErr := os.Stat(thumbPath); statErr == nil && !thumbInfo.IsDir() && !thumbInfo.ModTime().Before(srcInfo.ModTime()) {
		return thumbPath, "image/jpeg"
	}

	sfKey := preset + "|" + localKey
	res, _, _ := s.thumbGroup.Do(sfKey, func() (any, error) {
		if thumbInfo, statErr := os.Stat(thumbPath); statErr == nil && !thumbInfo.IsDir() && !thumbInfo.ModTime().Before(srcInfo.ModTime()) {
			return thumbPath, nil
		}
		if s.thumbSem != nil {
			s.thumbSem <- struct{}{}
			defer func() { <-s.thumbSem }()
		}
		// Guard against decompression bombs before allocating full pixel buffers.
		cf, err := os.Open(fullPath)
		if err != nil {
			return "", err
		}
		cfgImg, _, cfgErr := image.DecodeConfig(cf)
		_ = cf.Close()
		if cfgErr != nil || cfgImg.Width <= 0 || cfgImg.Height <= 0 || int64(cfgImg.Width)*int64(cfgImg.Height) > imageStudioMaxThumbPixels {
			return "", errors.New("image dimensions unsupported for thumbnail")
		}
		if cfgImg.Width <= maxEdge && cfgImg.Height <= maxEdge && srcInfo.Size() <= 120*1024 {
			return "", nil
		}

		f, err := os.Open(fullPath)
		if err != nil {
			return "", err
		}
		srcImg, _, decodeErr := image.Decode(f)
		_ = f.Close()
		if decodeErr != nil {
			return "", decodeErr
		}

		bounds := srcImg.Bounds()
		srcW, srcH := bounds.Dx(), bounds.Dy()
		if srcW <= 0 || srcH <= 0 {
			return "", nil
		}

		dstW, dstH := srcW, srcH
		if srcW >= srcH && srcW > maxEdge {
			dstW = maxEdge
			dstH = max(1, int(int64(srcH)*int64(maxEdge)/int64(srcW)))
		} else if srcH > srcW && srcH > maxEdge {
			dstH = maxEdge
			dstW = max(1, int(int64(srcW)*int64(maxEdge)/int64(srcH)))
		}

		dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
		xdraw.Draw(dst, dst.Bounds(), image.NewUniform(color.RGBA{R: 255, G: 255, B: 255, A: 255}), image.Point{}, xdraw.Src)
		xdraw.BiLinear.Scale(dst, dst.Bounds(), srcImg, bounds, xdraw.Over, nil)

		if err := os.MkdirAll(filepath.Dir(thumbPath), 0o755); err != nil {
			return "", err
		}
		tmpPath := thumbPath + "." + uuid.NewString() + ".tmp"
		outFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return "", err
		}
		encErr := jpeg.Encode(outFile, dst, &jpeg.Options{Quality: 82})
		closeErr := outFile.Close()
		if encErr != nil || closeErr != nil {
			_ = os.Remove(tmpPath)
			return "", errors.New("thumbnail encode failed")
		}
		if err := os.Rename(tmpPath, thumbPath); err != nil {
			_ = os.Remove(tmpPath)
			return "", err
		}
		return thumbPath, nil
	})
	if p, ok := res.(string); ok && p != "" {
		return p, "image/jpeg"
	}
	return fullPath, ""
}

func (s *AdminImageStudioService) resolveSafeLocalPathWithKey(localKey string) (string, string, error) {
	cleaned := filepath.Clean(filepath.FromSlash(strings.TrimSpace(localKey)))
	if cleaned == "." || strings.HasPrefix(cleaned, "..") || filepath.IsAbs(cleaned) {
		return "", "", errors.New("invalid asset key")
	}
	canonical := filepath.ToSlash(cleaned)
	for _, seg := range strings.Split(canonical, "/") {
		if seg == "" || strings.HasPrefix(seg, ".") {
			return "", "", errors.New("invalid asset key segment")
		}
	}
	baseAbs, err := filepath.Abs(s.studioBaseDir())
	if err != nil {
		return "", "", err
	}
	targetAbs, err := filepath.Abs(filepath.Join(baseAbs, cleaned))
	if err != nil {
		return "", "", err
	}
	rel, err := filepath.Rel(baseAbs, targetAbs)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return "", "", errors.New("asset path escapes studio directory")
	}
	return targetAbs, filepath.ToSlash(rel), nil
}

func (s *AdminImageStudioService) resolveSafeLocalPath(localKey string) (string, error) {
	fullPath, _, err := s.resolveSafeLocalPathWithKey(localKey)
	return fullPath, err
}

func (s *AdminImageStudioService) decorateSession(sess *ImageStudioSession) *ImageStudioSession {
	if sess == nil {
		return nil
	}
	sess.MediaType = normalizeStudioMediaType(sess.MediaType)
	if sess.CoverAsset != nil {
		sess.CoverURL = s.assetPublicURL(*sess.CoverAsset)
		sess.CoverMimeType = sess.CoverAsset.MimeType
	}
	return sess
}

func (s *AdminImageStudioService) decorateTurn(turn *ImageStudioTurn) *ImageStudioTurn {
	if turn == nil {
		return nil
	}
	turn.MediaType = normalizeStudioMediaType(turn.MediaType)
	for i := range turn.ReferenceAssets {
		turn.ReferenceAssets[i].URL = s.assetPublicURL(turn.ReferenceAssets[i])
	}
	for i := range turn.OutputAssets {
		turn.OutputAssets[i].URL = s.assetPublicURL(turn.OutputAssets[i])
	}
	return turn
}

func (s *AdminImageStudioService) decoratePreset(preset *ImageStudioPreset) *ImageStudioPreset {
	if preset == nil {
		return nil
	}
	preset.URL = s.assetPublicURL(ImageStudioAsset{
		LocalKey:  preset.LocalKey,
		RemoteURL: preset.RemoteURL,
	})
	return preset
}

func (s *AdminImageStudioService) localFileExists(localKey string) bool {
	if strings.TrimSpace(localKey) == "" {
		return false
	}
	fullPath, err := s.resolveSafeLocalPath(localKey)
	if err != nil {
		return false
	}
	info, err := os.Stat(fullPath)
	return err == nil && !info.IsDir()
}

func studioSHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (s *AdminImageStudioService) assetPublicURL(asset ImageStudioAsset) string {
	remoteURL := strings.TrimSpace(asset.RemoteURL)
	if remoteURL == "" {
		return s.signAssetURL(asset.LocalKey)
	}
	if asset.LocalKey != "" {
		if fullPath, err := s.resolveSafeLocalPath(asset.LocalKey); err == nil {
			if _, statErr := os.Stat(fullPath); statErr == nil {
				return s.signAssetURL(asset.LocalKey)
			}
		}
	}
	return remoteURL
}

func (s *AdminImageStudioService) saveAsset(ctx context.Context, mimeType, label, revisedPrompt string, data []byte) (ImageStudioAsset, error) {
	mimeType = normalizeStudioImageMime(mimeType, data)
	ext := studioExtForMime(mimeType)
	assetID := uuid.NewString()
	monthDir := time.Now().UTC().Format("2006-01")
	localKey := monthDir + "/" + assetID + ext

	fullPath, err := s.resolveSafeLocalPath(localKey)
	if err != nil {
		return ImageStudioAsset{}, err
	}
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return ImageStudioAsset{}, fmt.Errorf("create image studio dir: %w", err)
	}
	tmpPath := fullPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return ImageStudioAsset{}, fmt.Errorf("write image studio asset: %w", err)
	}
	if err := os.Rename(tmpPath, fullPath); err != nil {
		_ = os.Remove(tmpPath)
		return ImageStudioAsset{}, fmt.Errorf("commit image studio asset: %w", err)
	}

	remoteURL := ""
	if s.storageSettings != nil {
		if uploader, enabled := s.storageSettings.Resolver()(); enabled && uploader != nil && uploader.storage != nil {
			s3Key := strings.Trim(uploader.prefix, "/")
			if s3Key != "" {
				s3Key += "/admin-studio/" + localKey
			} else {
				s3Key = "admin-studio/" + localKey
			}
			if uploadedURL, uploadErr := uploader.storage.Save(ctx, s3Key, mimeType, data); uploadErr == nil {
				remoteURL = uploadedURL
			} else {
				logger.LegacyPrintf("service.image_studio", "Warning: object storage upload failed for %s: %v", localKey, uploadErr)
			}
		}
	}

	asset := ImageStudioAsset{
		AssetID:       assetID,
		MimeType:      mimeType,
		Label:         strings.TrimSpace(label),
		SizeBytes:     int64(len(data)),
		LocalKey:      localKey,
		RemoteURL:     remoteURL,
		RevisedPrompt: strings.TrimSpace(revisedPrompt),
	}
	asset.URL = s.assetPublicURL(asset)
	return asset, nil
}

func (s *AdminImageStudioService) readAssetBytes(asset ImageStudioAsset) ([]byte, string, error) {
	if asset.LocalKey == "" {
		return nil, "", ErrImageStudioAssetNotFound
	}
	fullPath, err := s.resolveSafeLocalPath(asset.LocalKey)
	if err != nil {
		return nil, "", err
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, "", err
	}
	mimeType := asset.MimeType
	if mimeType == "" {
		mimeType = normalizeStudioImageMime("", data)
	}
	return data, mimeType, nil
}

func (s *AdminImageStudioService) cleanupLocalFiles(assets []ImageStudioAsset) {
	seen := make(map[string]struct{}, len(assets))
	for _, a := range assets {
		if a.LocalKey == "" {
			continue
		}
		if _, ok := seen[a.LocalKey]; ok {
			continue
		}
		seen[a.LocalKey] = struct{}{}
		if fullPath, err := s.resolveSafeLocalPath(a.LocalKey); err == nil {
			_ = os.Remove(fullPath)
		}
		s.removeCachedThumbnails(a.LocalKey)
	}
}

func (s *AdminImageStudioService) cleanupUnreferencedLocalFiles(assets []ImageStudioAsset) {
	keys := make([]string, 0, len(assets))
	seen := make(map[string]struct{}, len(assets))
	for _, a := range assets {
		k := strings.TrimSpace(a.LocalKey)
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return
	}

	var referenced map[string]struct{}
	if s.repo != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		refs, err := s.repo.ListReferencedLocalKeys(ctx, keys)
		if err != nil {
			logger.LegacyPrintf("service.admin_image_studio", "skip asset cleanup due to reference lookup error: %v", err)
			return
		}
		referenced = refs
	}

	for _, k := range keys {
		if _, stillUsed := referenced[k]; stillUsed {
			continue
		}
		if fullPath, err := s.resolveSafeLocalPath(k); err == nil {
			_ = os.Remove(fullPath)
		}
		s.removeCachedThumbnails(k)
	}
}

func (s *AdminImageStudioService) GetCatalog(ctx context.Context) (*ImageStudioCatalog, error) {
	var catalog ImageStudioCatalog
	catalog.Storage.LocalDir = s.studioBaseDir()
	if s.storageSettings != nil {
		_, catalog.Storage.S3Enabled = s.storageSettings.Resolver()()
	}

	var accounts []Account
	if s.accountRepo != nil {
		list, err := s.accountRepo.ListActive(ctx)
		if err != nil {
			return nil, err
		}
		accounts = list
	}

	groupAccounts := make(map[int64][]Account)
	catalog.Accounts = make([]ImageStudioCatalogAccount, 0, len(accounts))
	for _, acc := range accounts {
		supportsImg := studioPlatformSupportsImages(acc.Platform)
		supportsVid := studioAccountSupportsVideo(&acc)
		if !supportsImg && !supportsVid {
			continue
		}
		var models []string
		if supportsImg {
			models = candidateImageModelsForAccount(&acc)
		}
		videoModels := candidateVideoModelsForAccount(&acc)
		gids := slices.Clone(acc.GroupIDs)
		for _, ag := range acc.AccountGroups {
			if !slices.Contains(gids, ag.GroupID) {
				gids = append(gids, ag.GroupID)
			}
		}
		for _, gid := range gids {
			groupAccounts[gid] = append(groupAccounts[gid], acc)
		}
		catalog.Accounts = append(catalog.Accounts, ImageStudioCatalogAccount{
			ID:            acc.ID,
			Name:          acc.Name,
			Platform:      acc.Platform,
			Type:          acc.Type,
			SupportsVideo: supportsVid,
			GroupIDs:      gids,
			Models:        models,
			VideoModels:   videoModels,
		})
	}
	sort.Slice(catalog.Accounts, func(i, j int) bool {
		return catalog.Accounts[i].ID < catalog.Accounts[j].ID
	})

	if s.groupRepo != nil {
		groups, err := s.groupRepo.ListActive(ctx)
		if err != nil {
			return nil, err
		}
		catalog.Groups = make([]ImageStudioCatalogGroup, 0, len(groups))
		for _, g := range groups {
			bound := groupAccounts[g.ID]
			supportsImg := studioGroupSupportsImages(&g, bound)
			supportsVid := studioGroupSupportsVideo(&g, bound)
			if !supportsImg && !supportsVid {
				continue
			}
			var models []string
			if supportsImg {
				models = candidateImageModelsForGroup(&g, bound)
			}
			videoModels := candidateVideoModelsForGroup(&g, bound)
			count := int(g.AccountCount)
			if len(bound) > count {
				count = len(bound)
			}
			catalog.Groups = append(catalog.Groups, ImageStudioCatalogGroup{
				ID:                   g.ID,
				Name:                 g.Name,
				Platform:             g.Platform,
				AllowImageGeneration: g.AllowImageGeneration,
				SupportsVideo:        supportsVid || len(videoModels) > 0,
				AccountCount:         count,
				Models:               models,
				VideoModels:          videoModels,
			})
		}
	}
	return &catalog, nil
}

type studioRunningTurnsBeforeFailer interface {
	FailRunningTurnsBefore(ctx context.Context, reason string, before time.Time) error
}

func (s *AdminImageStudioService) recoverStaleRunningTurns() {
	if s.repo == nil {
		return
	}
	s.recoverMu.Lock()
	defer s.recoverMu.Unlock()
	if s.recovered {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var err error
	if scoped, ok := s.repo.(studioRunningTurnsBeforeFailer); ok && !s.bootTime.IsZero() {
		err = scoped.FailRunningTurnsBefore(ctx, ImageStudioRestartReason, s.bootTime)
	} else {
		err = s.repo.FailRunningTurns(ctx, ImageStudioRestartReason)
	}
	if err != nil {
		logger.LegacyPrintf("service.admin_image_studio", "recover running turns failed: %v", err)
		return
	}
	s.recovered = true
}

func (s *AdminImageStudioService) registerActiveTask(turnID, sessionID int64, cancel context.CancelFunc) {
	s.activeMu.Lock()
	defer s.activeMu.Unlock()
	if s.activeTasks == nil {
		s.activeTasks = make(map[int64]activeStudioTask)
	}
	s.activeTasks[turnID] = activeStudioTask{sessionID: sessionID, cancel: cancel}
}

func (s *AdminImageStudioService) unregisterActiveTask(turnID int64) {
	s.activeMu.Lock()
	defer s.activeMu.Unlock()
	delete(s.activeTasks, turnID)
}

// WaitActiveTasks blocks until every generation this process started has been
// saved, so a draining worker does not discard results that are already billed.
func (s *AdminImageStudioService) WaitActiveTasks(ctx context.Context) error {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		s.activeMu.Lock()
		active := len(s.activeTasks)
		s.activeMu.Unlock()
		if active == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%d media generation tasks still running: %w", active, ctx.Err())
		case <-ticker.C:
		}
	}
}

func (s *AdminImageStudioService) cancelActiveTurn(turnID int64) {
	s.activeMu.Lock()
	task, ok := s.activeTasks[turnID]
	s.activeMu.Unlock()
	if ok && task.cancel != nil {
		task.cancel()
	}
}

func (s *AdminImageStudioService) cancelActiveSessionTurns(sessionID int64) {
	s.activeMu.Lock()
	var cancels []context.CancelFunc
	for _, task := range s.activeTasks {
		if task.sessionID == sessionID && task.cancel != nil {
			cancels = append(cancels, task.cancel)
		}
	}
	s.activeMu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

func (s *AdminImageStudioService) ListSessions(ctx context.Context, search string, limit int) ([]*ImageStudioSession, error) {
	s.recoverStaleRunningTurns()
	sessions, err := s.repo.ListSessions(ctx, search, limit)
	if err != nil {
		return nil, err
	}
	for _, sess := range sessions {
		s.decorateSession(sess)
	}
	return sessions, nil
}

func (s *AdminImageStudioService) CreateSession(ctx context.Context, userID int64, in *ImageStudioSession) (*ImageStudioSession, error) {
	mediaType := normalizeStudioMediaType(in.MediaType)
	imageSize := normalizeStudioImageSize(in.ImageSize)
	duration := 0
	count := clampStudioCount(in.ImageCount)
	if mediaType == imageStudioMediaVideo {
		imageSize = normalizeStudioVideoResolution(in.ImageSize)
		duration = normalizeStudioVideoDuration(in.Duration)
		count = 1
	}
	sess := &ImageStudioSession{
		UserID:      userID,
		Title:       truncateStudioRunes(strings.TrimSpace(in.Title), 120),
		MediaType:   mediaType,
		RouteMode:   normalizeStudioRouteMode(in.RouteMode),
		GroupID:     in.GroupID,
		AccountID:   in.AccountID,
		Model:       strings.TrimSpace(in.Model),
		AspectRatio: normalizeStudioAspectRatio(in.AspectRatio),
		ImageSize:   imageSize,
		Duration:    duration,
		ImageCount:  count,
		MultiTurn:   in.MultiTurn,
	}
	created, err := s.repo.CreateSession(ctx, sess)
	if err != nil {
		return nil, err
	}
	return s.decorateSession(created), nil
}

func (s *AdminImageStudioService) GetSessionDetail(ctx context.Context, sessionID int64) (*ImageStudioSessionDetail, error) {
	s.recoverStaleRunningTurns()
	sess, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if sess == nil {
		return nil, ErrImageStudioSessionNotFound
	}
	turns, err := s.repo.ListTurnsBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	for _, t := range turns {
		s.decorateTurn(t)
	}
	return &ImageStudioSessionDetail{
		Session: s.decorateSession(sess),
		Turns:   turns,
	}, nil
}

func (s *AdminImageStudioService) UpdateSession(ctx context.Context, sessionID int64, title *string, multiTurn *bool) (*ImageStudioSession, error) {
	existing, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrImageStudioSessionNotFound
	}
	if title != nil {
		existing.Title = truncateStudioRunes(strings.TrimSpace(*title), 120)
	}
	if multiTurn != nil {
		existing.MultiTurn = *multiTurn
	}
	updated, err := s.repo.UpdateSession(ctx, existing)
	if err != nil {
		return nil, err
	}
	return s.decorateSession(updated), nil
}

func (s *AdminImageStudioService) DeleteSession(ctx context.Context, sessionID int64) error {
	s.cancelActiveSessionTurns(sessionID)
	assets, err := s.repo.DeleteSession(ctx, sessionID)
	if err != nil {
		return err
	}
	s.cleanupUnreferencedLocalFiles(assets)
	return nil
}

func (s *AdminImageStudioService) GetTurn(ctx context.Context, turnID int64) (*ImageStudioTurn, error) {
	s.recoverStaleRunningTurns()
	turn, err := s.repo.GetTurn(ctx, turnID)
	if err != nil {
		return nil, err
	}
	if turn == nil {
		return nil, ErrImageStudioTurnNotFound
	}
	return s.decorateTurn(turn), nil
}

func isStudioTurnCancelled(turn *ImageStudioTurn) bool {
	return turn != nil && turn.Status == imageStudioStatusFailed && turn.ErrorMessage == imageStudioCancelReason
}

func (s *AdminImageStudioService) CancelTurn(ctx context.Context, turnID int64) (*ImageStudioTurn, error) {
	s.recoverStaleRunningTurns()
	existing, err := s.repo.GetTurn(ctx, turnID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrImageStudioTurnNotFound
	}
	if existing.Status != imageStudioStatusRunning {
		return s.decorateTurn(existing), nil
	}

	s.cancelActiveTurn(turnID)

	latencyMs := time.Since(existing.CreatedAt).Milliseconds()
	if latencyMs < 0 {
		latencyMs = 0
	}
	cancelled := *existing
	cancelled.Status = imageStudioStatusFailed
	cancelled.ErrorMessage = imageStudioCancelReason
	cancelled.LatencyMs = latencyMs
	cancelled.OutputAssets = []ImageStudioAsset{}

	updated, err := s.repo.UpdateTurn(ctx, &cancelled)
	if err != nil {
		return nil, err
	}
	if updated != nil {
		return s.decorateTurn(updated), nil
	}
	latest, err := s.repo.GetTurn(ctx, turnID)
	if err != nil {
		return nil, err
	}
	if latest == nil {
		return nil, ErrImageStudioTurnNotFound
	}
	return s.decorateTurn(latest), nil
}

func (s *AdminImageStudioService) DeleteTurn(ctx context.Context, turnID int64) error {
	s.cancelActiveTurn(turnID)
	assets, err := s.repo.DeleteTurn(ctx, turnID)
	if err != nil {
		return err
	}
	s.cleanupUnreferencedLocalFiles(assets)
	return nil
}

func (s *AdminImageStudioService) ListPresets(ctx context.Context) ([]*ImageStudioPreset, error) {
	presets, err := s.repo.ListPresets(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range presets {
		s.decoratePreset(p)
	}
	return presets, nil
}

func (s *AdminImageStudioService) CreatePreset(ctx context.Context, userID int64, in ImageStudioCreatePresetInput) (*ImageStudioPreset, error) {
	name := truncateStudioRunes(strings.TrimSpace(in.Name), 80)
	localKey := strings.TrimSpace(in.LocalKey)
	dataURL := strings.TrimSpace(in.DataURL)

	if localKey != "" {
		_, canonicalKey, pathErr := s.resolveSafeLocalPathWithKey(localKey)
		if pathErr != nil {
			return nil, infraerrors.BadRequest("INVALID_PRESET_ASSET", "invalid image asset key")
		}
		localKey = canonicalKey
		data, mimeType, err := s.readAssetBytes(ImageStudioAsset{LocalKey: localKey})
		if err != nil {
			return nil, infraerrors.BadRequest("INVALID_PRESET_ASSET", "failed to load image asset")
		}
		if existing, err := s.repo.FindPresetByLocalKey(ctx, localKey); err == nil && existing != nil {
			if name != "" && name != existing.Name {
				if updated, updErr := s.repo.UpdatePresetName(ctx, existing.ID, name); updErr == nil && updated != nil {
					return s.decoratePreset(updated), nil
				}
			}
			return s.decoratePreset(existing), nil
		}
		sum := studioSHA256Hex(data)
		if existing, err := s.repo.FindPresetBySHA256(ctx, sum); err == nil && existing != nil && s.localFileExists(existing.LocalKey) {
			if name != "" && name != existing.Name {
				if updated, updErr := s.repo.UpdatePresetName(ctx, existing.ID, name); updErr == nil && updated != nil {
					return s.decoratePreset(updated), nil
				}
			}
			return s.decoratePreset(existing), nil
		}
		if name == "" {
			base := strings.TrimSuffix(filepath.Base(localKey), filepath.Ext(localKey))
			name = truncateStudioRunes(base, 80)
			if name == "" {
				name = "预设参考图"
			}
		}
		created, err := s.repo.CreatePreset(ctx, &ImageStudioPreset{
			UserID:    userID,
			Name:      name,
			AssetID:   uuid.NewString(),
			MimeType:  mimeType,
			SizeBytes: int64(len(data)),
			LocalKey:  localKey,
			SHA256:    sum,
		})
		if err != nil {
			return nil, err
		}
		return s.decoratePreset(created), nil
	}

	if dataURL == "" {
		return nil, infraerrors.BadRequest("PRESET_IMAGE_REQUIRED", "data_url or local_key is required")
	}
	data, mimeType, err := decodeStudioDataURL(dataURL)
	if err != nil {
		return nil, infraerrors.BadRequest("INVALID_PRESET_UPLOAD", err.Error())
	}
	if len(data) > imageStudioMaxRefBytes {
		return nil, infraerrors.BadRequest("REFERENCE_TOO_LARGE", "reference image exceeds 20MB limit")
	}
	sum := studioSHA256Hex(data)
	if existing, err := s.repo.FindPresetBySHA256(ctx, sum); err == nil && existing != nil && s.localFileExists(existing.LocalKey) {
		if name != "" && name != existing.Name {
			if updated, updErr := s.repo.UpdatePresetName(ctx, existing.ID, name); updErr == nil && updated != nil {
				return s.decoratePreset(updated), nil
			}
		}
		return s.decoratePreset(existing), nil
	}
	if name == "" {
		name = "预设参考图"
	}
	saved, err := s.saveAsset(ctx, mimeType, name, "", data)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreatePreset(ctx, &ImageStudioPreset{
		UserID:    userID,
		Name:      name,
		AssetID:   saved.AssetID,
		MimeType:  saved.MimeType,
		SizeBytes: saved.SizeBytes,
		LocalKey:  saved.LocalKey,
		RemoteURL: saved.RemoteURL,
		SHA256:    sum,
	})
	if err != nil {
		s.cleanupLocalFiles([]ImageStudioAsset{saved})
		return nil, err
	}
	return s.decoratePreset(created), nil
}

func (s *AdminImageStudioService) UpdatePreset(ctx context.Context, id int64, name string) (*ImageStudioPreset, error) {
	clean := truncateStudioRunes(strings.TrimSpace(name), 80)
	if clean == "" {
		return nil, infraerrors.BadRequest("PRESET_NAME_REQUIRED", "preset name is required")
	}
	updated, err := s.repo.UpdatePresetName(ctx, id, clean)
	if err != nil {
		return nil, err
	}
	return s.decoratePreset(updated), nil
}

func (s *AdminImageStudioService) DeletePreset(ctx context.Context, id int64) error {
	deleted, err := s.repo.DeletePreset(ctx, id)
	if err != nil {
		return err
	}
	if deleted != nil && deleted.LocalKey != "" {
		s.cleanupUnreferencedLocalFiles([]ImageStudioAsset{{LocalKey: deleted.LocalKey}})
	}
	return nil
}

func ClampImageStudioGalleryPageSize(pageSize int) int {
	if pageSize <= 0 || pageSize > 100 {
		return 36
	}
	return pageSize
}

func (s *AdminImageStudioService) ListGallery(ctx context.Context, search string, page, pageSize int) ([]ImageStudioGalleryItem, int64, error) {
	if page < 1 {
		page = 1
	}
	pageSize = ClampImageStudioGalleryPageSize(pageSize)
	rows, total, err := s.repo.ListGalleryTurns(ctx, search, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, 0, err
	}
	items := make([]ImageStudioGalleryItem, 0, len(rows))
	for _, row := range rows {
		for _, asset := range row.Turn.OutputAssets {
			asset.URL = s.assetPublicURL(asset)
			items = append(items, ImageStudioGalleryItem{
				Asset:         asset,
				TurnID:        row.Turn.ID,
				SessionID:     row.Turn.SessionID,
				SessionTitle:  row.SessionTitle,
				MediaType:     normalizeStudioMediaType(row.Turn.MediaType),
				Prompt:        row.Turn.Prompt,
				Model:         row.Turn.Model,
				UpstreamModel: row.Turn.UpstreamModel,
				RouteMode:     row.Turn.RouteMode,
				GroupName:     row.Turn.GroupName,
				AccountName:   row.Turn.AccountName,
				Platform:      row.Turn.Platform,
				AspectRatio:   row.Turn.AspectRatio,
				ImageSize:     row.Turn.ImageSize,
				Duration:      row.Turn.Duration,
				LatencyMs:     row.Turn.LatencyMs,
				CreatedAt:     row.Turn.CreatedAt,
			})
		}
	}
	return items, total, nil
}

type studioBinaryRef struct {
	Asset    ImageStudioAsset
	MimeType string
	Data     []byte
}

type studioTurnText struct {
	UserPrompt   string
	ResponseText string
}

type studioRawOutput struct {
	MimeType      string
	Data          []byte
	RevisedPrompt string
}

type studioAccountRunResult struct {
	UpstreamModel string
	ResponseText  string
	Outputs       []studioRawOutput
}

func (s *AdminImageStudioService) Generate(ctx context.Context, userID int64, in ImageStudioGenerateInput) (*ImageStudioGenerateResult, error) {
	s.recoverStaleRunningTurns()

	prompt := strings.TrimSpace(in.Prompt)
	if prompt == "" {
		return nil, infraerrors.BadRequest("PROMPT_REQUIRED", "prompt is required")
	}
	model := strings.TrimSpace(in.Model)
	if model == "" {
		return nil, infraerrors.BadRequest("MODEL_REQUIRED", "model is required")
	}
	mediaType := normalizeStudioMediaType(in.MediaType)
	routeMode := normalizeStudioRouteMode(in.RouteMode)
	aspectRatio := normalizeStudioAspectRatio(in.AspectRatio)
	imageSize := normalizeStudioImageSize(in.ImageSize)
	duration := 0
	inputFidelity := normalizeStudioInputFidelity(in.InputFidelity)
	count := clampStudioCount(in.Count)
	if mediaType == imageStudioMediaVideo {
		imageSize = normalizeStudioVideoResolution(in.ImageSize)
		duration = normalizeStudioVideoDuration(in.Duration)
		count = 1
	}

	var selectedGroup *Group
	var directAccount *Account
	var candidates []Account
	if routeMode == imageStudioRouteAccount {
		if in.AccountID == nil || *in.AccountID <= 0 {
			return nil, infraerrors.BadRequest("ACCOUNT_REQUIRED", "account_id is required")
		}
		acc, err := s.accountRepo.GetByID(ctx, *in.AccountID)
		if err != nil || acc == nil {
			return nil, ErrAccountNotFound
		}
		if !acc.IsActive() {
			return nil, infraerrors.BadRequest("ACCOUNT_INACTIVE", "selected account is not active")
		}
		if mediaType == imageStudioMediaVideo {
			if !studioAccountSupportsVideo(acc) {
				return nil, infraerrors.BadRequest("UNSUPPORTED_VIDEO_PLATFORM", fmt.Sprintf("account %s (%s) does not support video generation", acc.Name, acc.Platform))
			}
		} else if !studioPlatformSupportsImages(acc.Platform) {
			return nil, infraerrors.BadRequest("UNSUPPORTED_IMAGE_PLATFORM", fmt.Sprintf("platform %s does not support image generation", acc.Platform))
		}
		directAccount = acc
	} else {
		if in.GroupID == nil || *in.GroupID <= 0 {
			return nil, infraerrors.BadRequest("GROUP_REQUIRED", "group_id is required")
		}
		grp, err := s.groupRepo.GetByID(ctx, *in.GroupID)
		if err != nil || grp == nil {
			return nil, ErrGroupNotFound
		}
		if !grp.IsActive() {
			return nil, infraerrors.BadRequest("GROUP_INACTIVE", "selected group is not active")
		}
		if grp.ModelAllowlistEnabled() && !grp.ModelAllowlist.Allows(model) {
			return nil, infraerrors.Forbidden("MODEL_NOT_ALLOWED", fmt.Sprintf("model %s is not allowed by group %s", model, grp.Name))
		}
		selectedGroup = grp
		list, candErr := s.selectGroupCandidatesForMedia(ctx, grp, model, mediaType)
		if candErr != nil {
			return nil, candErr
		}
		candidates = list
	}

	if len(in.orderedReferences()) > imageStudioMaxRefs {
		return nil, infraerrors.BadRequest("TOO_MANY_REFERENCES", fmt.Sprintf("at most %d reference images are supported", imageStudioMaxRefs))
	}

	var sess *ImageStudioSession
	var priorTurns []*ImageStudioTurn
	if in.SessionID > 0 {
		loaded, err := s.repo.GetSession(ctx, in.SessionID)
		if err != nil {
			return nil, err
		}
		if loaded == nil {
			return nil, ErrImageStudioSessionNotFound
		}
		sess = loaded
		priorTurns, err = s.repo.ListTurnsBySession(ctx, sess.ID)
		if err != nil {
			return nil, err
		}
	}

	refs, newlySavedAssets, err := s.prepareReferenceImages(ctx, priorTurns, in)
	if err != nil {
		return nil, err
	}
	cleanupNewlySaved := func() {
		if len(newlySavedAssets) > 0 {
			s.cleanupLocalFiles(newlySavedAssets)
		}
	}

	if sess == nil {
		created, err := s.repo.CreateSession(ctx, &ImageStudioSession{
			UserID:      userID,
			Title:       deriveStudioSessionTitle(prompt),
			MediaType:   mediaType,
			RouteMode:   routeMode,
			GroupID:     in.GroupID,
			AccountID:   in.AccountID,
			Model:       model,
			AspectRatio: aspectRatio,
			ImageSize:   imageSize,
			Duration:    duration,
			ImageCount:  count,
			MultiTurn:   in.MultiTurn,
		})
		if err != nil {
			cleanupNewlySaved()
			return nil, err
		}
		sess = created
	}

	if strings.TrimSpace(sess.Title) == "" && len(priorTurns) == 0 {
		sess.Title = deriveStudioSessionTitle(prompt)
		sess.MultiTurn = in.MultiTurn
		if updated, err := s.repo.UpdateSession(ctx, sess); err == nil && updated != nil {
			sess = updated
		}
	}

	var history []studioTurnText
	if in.MultiTurn && len(priorTurns) > 0 {
		for _, pt := range priorTurns {
			if pt.Status == imageStudioStatusSucceeded && strings.TrimSpace(pt.Prompt) != "" {
				history = append(history, studioTurnText{
					UserPrompt:   pt.Prompt,
					ResponseText: pt.ResponseText,
				})
			}
		}
		if len(history) > 4 {
			history = append([]studioTurnText{history[0]}, history[len(history)-3:]...)
		}
	}

	refAssets := make([]ImageStudioAsset, 0, len(refs))
	for _, r := range refs {
		refAssets = append(refAssets, r.Asset)
	}

	turn := &ImageStudioTurn{
		SessionID:       sess.ID,
		UserID:          userID,
		MediaType:       mediaType,
		Prompt:          prompt,
		Model:           model,
		RouteMode:       routeMode,
		AspectRatio:     aspectRatio,
		ImageSize:       imageSize,
		Duration:        duration,
		RequestedCount:  count,
		Status:          imageStudioStatusRunning,
		ReferenceAssets: refAssets,
		OutputAssets:    []ImageStudioAsset{},
	}
	if selectedGroup != nil {
		gid := selectedGroup.ID
		turn.GroupID = &gid
		turn.GroupName = selectedGroup.Name
	}
	if directAccount != nil {
		aid := directAccount.ID
		turn.AccountID = &aid
		turn.AccountName = directAccount.Name
		turn.Platform = directAccount.Platform
	}

	savedTurn, err := s.repo.CreateTurn(ctx, turn)
	if err != nil {
		cleanupNewlySaved()
		return nil, err
	}

	taskCtx, cancel := context.WithTimeout(context.Background(), imageStudioTaskTimeout)
	s.registerActiveTask(savedTurn.ID, sess.ID, cancel)
	turnSnapshot := *savedTurn
	go s.runTurnAsync(taskCtx, cancel, userID, turnSnapshot, selectedGroup, directAccount, candidates, inputFidelity, refs, history, time.Now())

	refreshedSess, _ := s.repo.GetSession(ctx, sess.ID)
	if refreshedSess == nil {
		refreshedSess = sess
	}
	return &ImageStudioGenerateResult{
		Session: s.decorateSession(refreshedSess),
		Turn:    s.decorateTurn(savedTurn),
	}, nil
}

func (s *AdminImageStudioService) runTurnAsync(
	taskCtx context.Context,
	cancel context.CancelFunc,
	userID int64,
	turn ImageStudioTurn,
	selectedGroup *Group,
	directAccount *Account,
	candidates []Account,
	inputFidelity string,
	refs []studioBinaryRef,
	history []studioTurnText,
	started time.Time,
) {
	defer s.unregisterActiveTask(turn.ID)
	defer cancel()
	defer func() {
		if r := recover(); r != nil {
			logger.LegacyPrintf("service.admin_image_studio", "turn=%d panic: %v", turn.ID, r)
			failed := turn
			failed.Status = imageStudioStatusFailed
			failed.ErrorMessage = truncateStudioRunes(fmt.Sprintf("internal error: %v", r), 500)
			failed.LatencyMs = time.Since(started).Milliseconds()
			failed.OutputAssets = []ImageStudioAsset{}
			persistCtx, persistCancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer persistCancel()
			_, _ = s.repo.UpdateTurn(persistCtx, &failed)
		}
	}()

	runBatch := s.executeAccountBatch
	if s.batchRunner != nil {
		runBatch = s.batchRunner
	}

	traceCollector := usagetrace.NewCollector()
	traceCollector.SetInboundStructured(http.MethodPost, "/api/v1/admin/image-studio/generate", map[string]any{
		"session_id":      turn.SessionID,
		"turn_id":         turn.ID,
		"media_type":      turn.MediaType,
		"prompt":          turn.Prompt,
		"model":           turn.Model,
		"route_mode":      turn.RouteMode,
		"aspect_ratio":    turn.AspectRatio,
		"image_size":      turn.ImageSize,
		"duration":        turn.Duration,
		"input_fidelity":  inputFidelity,
		"requested_count": turn.RequestedCount,
		"reference_count": len(refs),
		"history_turns":   len(history),
	}, turn.Prompt)
	taskCtx = usagetrace.WithCollector(taskCtx, traceCollector)

	isVideo := normalizeStudioMediaType(turn.MediaType) == imageStudioMediaVideo
	var usedAccount *Account
	var runRes *studioAccountRunResult
	var execErr error

	if turn.RouteMode == imageStudioRouteAccount {
		usedAccount = directAccount
		if isVideo {
			runRes, execErr = s.executeAccountVideo(taskCtx, nil, directAccount, turn.Model, turn.Prompt, turn.AspectRatio, turn.ImageSize, normalizeStudioVideoDuration(turn.Duration), refs)
		} else {
			runRes, execErr = runBatch(taskCtx, nil, directAccount, turn.Model, turn.Prompt, turn.AspectRatio, turn.ImageSize, inputFidelity, turn.RequestedCount, refs, history)
		}
	} else {
		maxTries := min(len(candidates), imageStudioMaxFailovers)
		if isVideo && maxTries > 1 {
			// Video jobs are billed asynchronously on creation; avoid duplicate submissions.
			maxTries = 1
		}
		for i := 0; i < maxTries; i++ {
			if taskCtx.Err() != nil {
				execErr = taskCtx.Err()
				break
			}
			candidate := candidates[i]
			usedAccount = &candidate
			if isVideo {
				runRes, execErr = s.executeAccountVideo(taskCtx, selectedGroup, &candidate, turn.Model, turn.Prompt, turn.AspectRatio, turn.ImageSize, normalizeStudioVideoDuration(turn.Duration), refs)
			} else {
				runRes, execErr = runBatch(taskCtx, selectedGroup, &candidate, turn.Model, turn.Prompt, turn.AspectRatio, turn.ImageSize, inputFidelity, turn.RequestedCount, refs, history)
			}
			if execErr == nil && runRes != nil && len(runRes.Outputs) > 0 {
				break
			}
		}
	}

	update := turn
	update.LatencyMs = time.Since(started).Milliseconds()
	if usedAccount != nil {
		aid := usedAccount.ID
		update.AccountID = &aid
		update.AccountName = usedAccount.Name
		update.Platform = usedAccount.Platform
	}

	updateTurnWithRetry := func(u *ImageStudioTurn) (*ImageStudioTurn, error) {
		var lastErr error
		backoffs := []time.Duration{0, 300 * time.Millisecond, time.Second}
		for _, wait := range backoffs {
			if wait > 0 {
				time.Sleep(wait)
			}
			persistCtx, persistCancel := context.WithTimeout(context.Background(), 15*time.Second)
			res, err := s.repo.UpdateTurn(persistCtx, u)
			persistCancel()
			if err == nil {
				return res, nil
			}
			lastErr = err
		}
		return nil, lastErr
	}

	persistFailure := func(msg string) {
		if errors.Is(taskCtx.Err(), context.Canceled) {
			msg = imageStudioCancelReason
		}
		update.Status = imageStudioStatusFailed
		update.ErrorMessage = truncateStudioRunes(msg, 500)
		update.OutputAssets = []ImageStudioAsset{}
		if _, err := updateTurnWithRetry(&update); err != nil {
			logger.LegacyPrintf("service.admin_image_studio", "turn=%d persist failure failed: %v", turn.ID, err)
		}
	}

	if errors.Is(taskCtx.Err(), context.Canceled) {
		persistFailure(imageStudioCancelReason)
		return
	}
	if errors.Is(taskCtx.Err(), context.DeadlineExceeded) {
		persistFailure(imageStudioTimeoutReason)
		return
	}
	if execErr != nil || runRes == nil || len(runRes.Outputs) == 0 {
		msg := "upstream returned no images"
		if isVideo {
			msg = "upstream returned no video"
		}
		if execErr != nil {
			msg = execErr.Error()
		}
		persistFailure(msg)
		return
	}

	saveTimeout := 60 * time.Second
	if isVideo {
		saveTimeout = imageStudioVideoSaveTimeout
	}
	saveCtx, saveCancel := context.WithTimeout(context.Background(), saveTimeout)
	outAssets := make([]ImageStudioAsset, 0, len(runRes.Outputs))
	for i, raw := range runRes.Outputs {
		if taskCtx.Err() != nil {
			saveCancel()
			s.cleanupLocalFiles(outAssets)
			if errors.Is(taskCtx.Err(), context.Canceled) {
				persistFailure(imageStudioCancelReason)
			} else {
				persistFailure(imageStudioTimeoutReason)
			}
			return
		}
		label := fmt.Sprintf("#%d", i+1)
		savedAsset, saveErr := s.saveAsset(saveCtx, raw.MimeType, label, raw.RevisedPrompt, raw.Data)
		if saveErr != nil {
			saveCancel()
			s.cleanupLocalFiles(outAssets)
			persistFailure(saveErr.Error())
			return
		}
		outAssets = append(outAssets, savedAsset)
	}
	saveCancel()

	update.Status = imageStudioStatusSucceeded
	update.UpstreamModel = runRes.UpstreamModel
	update.ResponseText = strings.TrimSpace(runRes.ResponseText)
	update.ErrorMessage = ""
	update.OutputAssets = outAssets

	updated, err := updateTurnWithRetry(&update)
	if err != nil || updated == nil {
		s.cleanupLocalFiles(outAssets)
		if err != nil {
			logger.LegacyPrintf("service.admin_image_studio", "turn=%d persist result failed: %v", turn.ID, err)
		}
		return
	}
	refMedia := make([]usagetrace.MediaAsset, 0, len(updated.ReferenceAssets))
	for _, a := range updated.ReferenceAssets {
		refMedia = append(refMedia, usagetrace.MediaAsset{
			Role:      "reference",
			Label:     a.Label,
			MimeType:  a.MimeType,
			SizeBytes: a.SizeBytes,
			LocalKey:  a.LocalKey,
			RemoteURL: a.RemoteURL,
		})
	}
	outMedia := make([]usagetrace.MediaAsset, 0, len(updated.OutputAssets))
	for _, a := range updated.OutputAssets {
		outMedia = append(outMedia, usagetrace.MediaAsset{
			Role:      "output",
			Label:     a.Label,
			MimeType:  a.MimeType,
			SizeBytes: a.SizeBytes,
			LocalKey:  a.LocalKey,
			RemoteURL: a.RemoteURL,
		})
	}
	traceCollector.SetStudioOutcome(updated.ResponseText, refMedia, outMedia)
	s.recordStudioUsageBestEffort(userID, selectedGroup, usedAccount, updated, traceCollector)
}

// orderedReferences returns the reference images in the order the user numbered
// them. Older clients send library keys and uploads separately, which only
// defines an order within each list, so keys keep coming first for them.
func (in ImageStudioGenerateInput) orderedReferences() []ImageStudioReferenceInput {
	source := in.References
	if len(source) == 0 {
		for _, key := range in.ReferenceAssetKeys {
			source = append(source, ImageStudioReferenceInput{AssetKey: key})
		}
		for _, up := range in.ReferenceUploads {
			source = append(source, ImageStudioReferenceInput{Label: up.Label, DataURL: up.DataURL})
		}
	}
	out := make([]ImageStudioReferenceInput, 0, len(source))
	for _, ref := range source {
		ref.AssetKey = strings.TrimSpace(ref.AssetKey)
		if ref.AssetKey != "" || strings.TrimSpace(ref.DataURL) != "" {
			out = append(out, ref)
		}
	}
	return out
}

func studioAssetFromPreset(preset *ImageStudioPreset) ImageStudioAsset {
	return ImageStudioAsset{
		AssetID:   preset.AssetID,
		MimeType:  preset.MimeType,
		Label:     preset.Name,
		SizeBytes: preset.SizeBytes,
		LocalKey:  preset.LocalKey,
		RemoteURL: preset.RemoteURL,
	}
}

func (s *AdminImageStudioService) loadReferenceAsset(ctx context.Context, priorTurns []*ImageStudioTurn, key string) (studioBinaryRef, error) {
	_, key, err := s.resolveSafeLocalPathWithKey(key)
	if err != nil {
		return studioBinaryRef{}, infraerrors.BadRequest("INVALID_REFERENCE_ASSET", "invalid reference image asset")
	}
	asset := ImageStudioAsset{LocalKey: key, Label: "历史参考图"}
	matched := false
	for _, pt := range priorTurns {
		for _, assets := range [][]ImageStudioAsset{pt.OutputAssets, pt.ReferenceAssets} {
			for _, a := range assets {
				if a.LocalKey == key {
					asset = a
					matched = true
					break
				}
			}
		}
	}
	if !matched && s.repo != nil {
		if preset, err := s.repo.FindPresetByLocalKey(ctx, key); err == nil && preset != nil {
			asset = studioAssetFromPreset(preset)
		}
	}
	data, mimeType, err := s.readAssetBytes(asset)
	if err != nil {
		return studioBinaryRef{}, infraerrors.BadRequest("INVALID_REFERENCE_ASSET", "failed to load reference image")
	}
	asset.MimeType = mimeType
	return studioBinaryRef{Asset: asset, MimeType: mimeType, Data: data}, nil
}

func decodeReferenceUpload(input ImageStudioReferenceInput, number int) (studioBinaryRef, error) {
	data, mimeType, err := decodeStudioDataURL(input.DataURL)
	if err != nil {
		return studioBinaryRef{}, infraerrors.BadRequest("INVALID_REFERENCE_UPLOAD", err.Error())
	}
	if len(data) > imageStudioMaxRefBytes {
		return studioBinaryRef{}, infraerrors.BadRequest("REFERENCE_TOO_LARGE", "reference image exceeds 20MB limit")
	}
	label := strings.TrimSpace(input.Label)
	if label == "" {
		label = fmt.Sprintf("参考图 %d", number)
	}
	return studioBinaryRef{Asset: ImageStudioAsset{Label: label}, MimeType: mimeType, Data: data}, nil
}

// studioReferenceName names a reference by position, covering the ways prompts
// refer to it: "Image 1", "图1" and "图一".
func studioReferenceName(number int) string {
	digits := []rune("一二三四五六七八九十")
	name := fmt.Sprintf("Image %d (图%d", number, number)
	switch {
	case number >= 1 && number <= 10:
		name += "/图" + string(digits[number-1])
	case number > 10 && number < 20:
		name += "/图十" + string(digits[number-11])
	}
	return name + ")"
}

// studioReferenceLegend spells out the numbering for upstreams that take the
// images as an unlabeled list. A single image needs no number.
func studioReferenceLegend(refs []studioBinaryRef) string {
	if len(refs) < 2 {
		return ""
	}
	names := make([]string, len(refs))
	for i := range refs {
		names[i] = studioReferenceName(i + 1)
	}
	return "The attached reference images are numbered in upload order: " + strings.Join(names, ", ") + ".\n"
}

func (s *AdminImageStudioService) prepareReferenceImages(
	ctx context.Context,
	priorTurns []*ImageStudioTurn,
	in ImageStudioGenerateInput,
) ([]studioBinaryRef, []ImageStudioAsset, error) {
	inputs := in.orderedReferences()
	refs := make([]studioBinaryRef, len(inputs))
	// Validate everything before writing any upload to disk.
	for i, input := range inputs {
		var err error
		if input.AssetKey != "" {
			refs[i], err = s.loadReferenceAsset(ctx, priorTurns, input.AssetKey)
		} else {
			refs[i], err = decodeReferenceUpload(input, i+1)
		}
		if err != nil {
			return nil, nil, err
		}
	}

	var newlySaved []ImageStudioAsset
	for i, input := range inputs {
		if input.AssetKey != "" {
			continue
		}
		data, label := refs[i].Data, refs[i].Asset.Label
		if s.repo != nil {
			if preset, findErr := s.repo.FindPresetBySHA256(ctx, studioSHA256Hex(data)); findErr == nil && preset != nil && s.localFileExists(preset.LocalKey) {
				reused := studioAssetFromPreset(preset)
				reused.Label = label
				reused.URL = s.assetPublicURL(reused)
				refs[i] = studioBinaryRef{Asset: reused, MimeType: reused.MimeType, Data: data}
				continue
			}
		}
		saved, err := s.saveAsset(ctx, refs[i].MimeType, label, "", data)
		if err != nil {
			s.cleanupLocalFiles(newlySaved)
			return nil, nil, err
		}
		newlySaved = append(newlySaved, saved)
		refs[i] = studioBinaryRef{Asset: saved, MimeType: saved.MimeType, Data: data}
	}

	if len(refs) == 0 && in.MultiTurn && len(priorTurns) > 0 {
		for i := len(priorTurns) - 1; i >= 0; i-- {
			pt := priorTurns[i]
			if pt.Status == "succeeded" && len(pt.OutputAssets) > 0 {
				lastAsset := pt.OutputAssets[len(pt.OutputAssets)-1]
				if isStudioVideoMime(lastAsset.MimeType) {
					continue
				}
				if data, mimeType, err := s.readAssetBytes(lastAsset); err == nil && !isStudioVideoMime(mimeType) {
					if lastAsset.Label == "" {
						lastAsset.Label = "上一轮结果"
					}
					refs = append(refs, studioBinaryRef{Asset: lastAsset, MimeType: mimeType, Data: data})
				}
				break
			}
		}
	}

	return refs, newlySaved, nil
}

func (s *AdminImageStudioService) selectGroupCandidates(ctx context.Context, group *Group, model string) ([]Account, error) {
	return s.selectGroupCandidatesForMedia(ctx, group, model, imageStudioMediaImage)
}

func (s *AdminImageStudioService) selectGroupCandidatesForMedia(ctx context.Context, group *Group, model, mediaType string) ([]Account, error) {
	if s.accountRepo == nil {
		return nil, ErrNoAvailableAccounts
	}
	accounts, err := s.accountRepo.ListSchedulableByGroupID(ctx, group.ID)
	if err != nil {
		return nil, err
	}
	isVideo := normalizeStudioMediaType(mediaType) == imageStudioMediaVideo
	filtered := make([]Account, 0, len(accounts))
	groupID := group.ID
	for _, acc := range accounts {
		if !acc.IsSchedulable() {
			continue
		}
		if isVideo {
			if !studioAccountSupportsVideo(&acc) {
				continue
			}
		} else if !studioPlatformSupportsImages(acc.Platform) {
			continue
		}
		if !acc.IsModelSupportedInGroup(&groupID, model) {
			continue
		}
		filtered = append(filtered, acc)
	}
	if len(filtered) == 0 {
		if isVideo {
			return nil, infraerrors.ServiceUnavailable("NO_ELIGIBLE_VIDEO_ACCOUNT", "该分组暂无支持当前视频模型的可用账号")
		}
		return nil, infraerrors.ServiceUnavailable("NO_ELIGIBLE_IMAGE_ACCOUNT", "该分组暂无支持当前生图模型的可用账号")
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].Priority != filtered[j].Priority {
			return filtered[i].Priority < filtered[j].Priority
		}
		if filtered[i].LastUsedAt == nil && filtered[j].LastUsedAt != nil {
			return true
		}
		if filtered[i].LastUsedAt != nil && filtered[j].LastUsedAt == nil {
			return false
		}
		if filtered[i].LastUsedAt != nil && filtered[j].LastUsedAt != nil && !filtered[i].LastUsedAt.Equal(*filtered[j].LastUsedAt) {
			return filtered[i].LastUsedAt.Before(*filtered[j].LastUsedAt)
		}
		return filtered[i].ID < filtered[j].ID
	})
	return filtered, nil
}

func (s *AdminImageStudioService) executeAccountBatch(
	ctx context.Context,
	group *Group,
	account *Account,
	model, prompt, aspectRatio, imageSize, inputFidelity string,
	count int,
	refs []studioBinaryRef,
	history []studioTurnText,
) (*studioAccountRunResult, error) {
	fullAccount, err := s.accountRepo.GetByID(ctx, account.ID)
	if err == nil && fullAccount != nil {
		account = fullAccount
	}
	if group != nil {
		ctx = context.WithValue(ctx, ctxkey.Group, group)
	}

	switch account.Platform {
	case PlatformGemini, PlatformAntigravity:
		return s.runParallelSingleCalls(ctx, count, func(callCtx context.Context) (*studioAccountRunResult, error) {
			if account.Platform == PlatformAntigravity && account.Type != AccountTypeAPIKey {
				return s.generateViaAntigravity(callCtx, account, model, prompt, aspectRatio, imageSize, refs, history)
			}
			return s.generateViaGemini(callCtx, account, model, prompt, aspectRatio, imageSize, refs, history)
		})
	case PlatformGrok:
		return s.generateViaGrok(ctx, account, model, prompt, aspectRatio, count, refs, history)
	case PlatformOpenAI:
		return s.generateViaOpenAI(ctx, account, model, prompt, aspectRatio, imageSize, inputFidelity, count, refs, history)
	case PlatformGateway:
		return s.generateViaSharedGateway(ctx, group, account, model, prompt, aspectRatio, imageSize, inputFidelity, count, refs, history)
	default:
		return nil, fmt.Errorf("platform %s does not support image generation", account.Platform)
	}
}

func (s *AdminImageStudioService) runParallelSingleCalls(
	ctx context.Context,
	count int,
	fn func(context.Context) (*studioAccountRunResult, error),
) (*studioAccountRunResult, error) {
	if count <= 1 {
		return fn(ctx)
	}
	type item struct {
		res *studioAccountRunResult
		err error
	}
	results := make([]item, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			r, e := fn(ctx)
			results[idx] = item{res: r, err: e}
		}(i)
	}
	wg.Wait()

	merged := &studioAccountRunResult{}
	var firstErr error
	for _, it := range results {
		if it.err != nil {
			if firstErr == nil {
				firstErr = it.err
			}
			continue
		}
		if it.res == nil {
			continue
		}
		if merged.UpstreamModel == "" {
			merged.UpstreamModel = it.res.UpstreamModel
		}
		if merged.ResponseText == "" && it.res.ResponseText != "" {
			merged.ResponseText = it.res.ResponseText
		}
		merged.Outputs = append(merged.Outputs, it.res.Outputs...)
	}
	if len(merged.Outputs) == 0 && firstErr != nil {
		return nil, firstErr
	}
	return merged, nil
}

func buildStudioGeminiPayload(mappedModel, prompt, aspectRatio, imageSize string, refs []studioBinaryRef, history []studioTurnText, withAntigravityIdentity bool) ([]byte, error) {
	contents := make([]map[string]any, 0, len(history)*2+1)
	for _, h := range history {
		contents = append(contents, map[string]any{
			"role":  "user",
			"parts": []map[string]any{{"text": h.UserPrompt}},
		})
		reply := strings.TrimSpace(h.ResponseText)
		if reply == "" {
			reply = "OK."
		}
		contents = append(contents, map[string]any{
			"role":  "model",
			"parts": []map[string]any{{"text": reply}},
		})
	}

	userParts := make([]map[string]any, 0, 2*len(refs)+1)
	for i, r := range refs {
		if len(refs) > 1 {
			userParts = append(userParts, map[string]any{"text": studioReferenceName(i+1) + ":"})
		}
		userParts = append(userParts, map[string]any{
			"inlineData": map[string]any{
				"mimeType": r.MimeType,
				"data":     base64.StdEncoding.EncodeToString(r.Data),
			},
		})
	}
	userParts = append(userParts, map[string]any{"text": prompt})
	contents = append(contents, map[string]any{
		"role":  "user",
		"parts": userParts,
	})

	imageCfg := map[string]any{}
	if aspectRatio != "" && aspectRatio != "auto" {
		imageCfg["aspectRatio"] = aspectRatio
	}
	modelLower := strings.ToLower(strings.TrimSpace(mappedModel))
	if tier := normalizeStudioGeminiSizeTier(imageSize); tier != "" && !strings.Contains(modelLower, "gemini-2.5-flash-image") {
		imageCfg["imageSize"] = tier
	}

	genCfg := map[string]any{
		"responseModalities": []string{"TEXT", "IMAGE"},
	}
	if len(imageCfg) > 0 {
		genCfg["imageConfig"] = imageCfg
	}

	payload := map[string]any{
		"contents":         contents,
		"generationConfig": genCfg,
	}
	if withAntigravityIdentity {
		payload["systemInstruction"] = map[string]any{
			"parts": []map[string]any{
				{"text": antigravity.GetDefaultIdentityPatch()},
			},
		}
	}
	return json.Marshal(payload)
}

func (s *AdminImageStudioService) generateViaAntigravity(
	ctx context.Context,
	account *Account,
	modelID, prompt, aspectRatio, imageSize string,
	refs []studioBinaryRef,
	history []studioTurnText,
) (*studioAccountRunResult, error) {
	if s.antigravitySvc == nil || s.antigravitySvc.tokenProvider == nil {
		return nil, errors.New("antigravity service is not configured")
	}
	accessToken, err := s.antigravitySvc.tokenProvider.GetAccessToken(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain antigravity token: %w", err)
	}
	projectID, err := resolveAntigravityProjectID(account)
	if err != nil {
		return nil, err
	}
	mappedModel := s.antigravitySvc.getMappedModel(account, modelID)
	if mappedModel == "" {
		mappedModel = account.GetMappedModel(modelID)
	}
	if mappedModel == "" {
		mappedModel = modelID
	}

	innerBytes, err := buildStudioGeminiPayload(mappedModel, prompt, aspectRatio, imageSize, refs, history, true)
	if err != nil {
		return nil, err
	}
	wrappedBody, err := s.antigravitySvc.wrapV1InternalRequest(projectID, mappedModel, innerBytes)
	if err != nil {
		return nil, err
	}

	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}

	res, err := s.antigravitySvc.antigravityRetryLoop(antigravityRetryLoopParams{
		ctx:            ctx,
		prefix:         fmt.Sprintf("[image-studio] account=%d(%s)", account.ID, account.Name),
		account:        account,
		proxyURL:       proxyURL,
		accessToken:    accessToken,
		action:         "streamGenerateContent",
		body:           wrappedBody,
		httpUpstream:   s.antigravitySvc.httpUpstream,
		settingService: s.antigravitySvc.settingService,
		accountRepo:    s.antigravitySvc.accountRepo,
		requestedModel: modelID,
		handleError:    testConnectionHandleError,
	})
	if err != nil {
		return nil, err
	}
	if res == nil || res.resp == nil {
		return nil, errors.New("empty response from antigravity upstream")
	}
	defer func() { _ = res.resp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(res.resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if res.resp.StatusCode >= 400 {
		return nil, fmt.Errorf("upstream returned %d: %s", res.resp.StatusCode, truncateStudioRunes(string(respBody), 300))
	}
	return parseStudioGeminiResponse(respBody, mappedModel)
}

func (s *AdminImageStudioService) generateViaGemini(
	ctx context.Context,
	account *Account,
	modelID, prompt, aspectRatio, imageSize string,
	refs []studioBinaryRef,
	history []studioTurnText,
) (*studioAccountRunResult, error) {
	if s.accountTestSvc == nil {
		return nil, errors.New("account test service is not configured")
	}
	mappedModel := account.GetMappedModel(modelID)
	if mappedModel == "" {
		mappedModel = modelID
	}
	payload, err := buildStudioGeminiPayload(mappedModel, prompt, aspectRatio, imageSize, refs, history, false)
	if err != nil {
		return nil, err
	}

	var req *http.Request
	switch account.Type {
	case AccountTypeAPIKey:
		req, err = s.accountTestSvc.buildGeminiAPIKeyRequest(ctx, account, mappedModel, payload)
	case AccountTypeOAuth:
		req, err = s.accountTestSvc.buildGeminiOAuthRequest(ctx, account, mappedModel, payload)
	case AccountTypeServiceAccount:
		req, err = s.accountTestSvc.buildGeminiServiceAccountRequest(ctx, account, mappedModel, payload)
	default:
		return nil, fmt.Errorf("unsupported gemini account type: %s", account.Type)
	}
	if err != nil {
		return nil, err
	}

	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}
	resp, err := s.accountTestSvc.httpUpstream.DoWithTLS(req, proxyURL, account.ID, account.Concurrency, s.accountTestSvc.tlsFPProfileService.ResolveTLSProfile(account))
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gemini upstream returned %d: %s", resp.StatusCode, truncateStudioRunes(string(respBody), 300))
	}
	return parseStudioGeminiResponse(respBody, mappedModel)
}

func parseStudioGeminiResponse(respBody []byte, mappedModel string) (*studioAccountRunResult, error) {
	text, imgs := extractContentFromSSEResponse(respBody)
	if len(imgs) == 0 {
		var single map[string]any
		if json.Unmarshal(respBody, &single) == nil {
			if compact, err := json.Marshal(single); err == nil {
				text, imgs = extractContentFromSSEResponse(compact)
			}
		}
	}
	if len(imgs) == 0 {
		msg := strings.TrimSpace(text)
		if msg == "" {
			msg = "model returned no image data"
		}
		return nil, errors.New(truncateStudioRunes(msg, 300))
	}

	outputs := make([]studioRawOutput, 0, len(imgs))
	for _, img := range imgs {
		raw, mimeType, err := decodeStudioDataURL(img.ImageURL)
		if err != nil {
			continue
		}
		outputs = append(outputs, studioRawOutput{
			MimeType: mimeType,
			Data:     raw,
		})
	}
	if len(outputs) == 0 {
		return nil, errors.New("failed to decode generated image payload")
	}
	return &studioAccountRunResult{
		UpstreamModel: mappedModel,
		ResponseText:  strings.TrimSpace(text),
		Outputs:       outputs,
	}, nil
}

func (s *AdminImageStudioService) generateViaOpenAI(
	ctx context.Context,
	account *Account,
	modelID, prompt, aspectRatio, imageSize, inputFidelity string,
	count int,
	refs []studioBinaryRef,
	history []studioTurnText,
) (*studioAccountRunResult, error) {
	effectivePrompt := composeStudioPromptWithHistory(prompt, refs, history)
	var (
		res *studioAccountRunResult
		err error
	)
	if account.Type == AccountTypeOAuth || account.Type == AccountTypeSetupToken {
		res, err = s.generateViaOpenAIOAuth(ctx, account, modelID, effectivePrompt, aspectRatio, imageSize, inputFidelity, count, refs)
	} else {
		res, err = s.generateViaOpenAIAPIKey(ctx, account, modelID, effectivePrompt, aspectRatio, imageSize, inputFidelity, count, refs)
	}
	if err != nil {
		return nil, err
	}
	stripEchoedStudioResponseText(res, prompt, effectivePrompt)
	return res, nil
}

func (s *AdminImageStudioService) generateViaOpenAIOAuth(
	ctx context.Context,
	account *Account,
	modelID, prompt, aspectRatio, imageSize, inputFidelity string,
	count int,
	refs []studioBinaryRef,
) (*studioAccountRunResult, error) {
	if s.openAIGateway == nil {
		return nil, errors.New("openai gateway service is not configured")
	}
	return s.runParallelSingleCalls(ctx, count, func(callCtx context.Context) (*studioAccountRunResult, error) {
		endpoint := openAIImagesGenerationsEndpoint
		if len(refs) > 0 {
			endpoint = openAIImagesEditsEndpoint
		}
		size := studioOpenAISizeFromRatio(aspectRatio)
		quality := studioOpenAIQualityFromSize(imageSize)

		var bodyBytes []byte
		var contentType string
		if len(refs) > 0 {
			var err error
			bodyBytes, contentType, err = buildStudioOpenAIMultipartBody(modelID, prompt, 1, size, quality, inputFidelity, refs)
			if err != nil {
				return nil, err
			}
		} else {
			payload := map[string]any{
				"model":  modelID,
				"prompt": prompt,
				"n":      1,
			}
			if size != "" && size != "auto" {
				payload["size"] = size
			}
			if quality != "" && quality != "auto" {
				payload["quality"] = quality
			}
			bodyBytes, _ = json.Marshal(payload)
			contentType = "application/json"
		}

		rec := httptest.NewRecorder()
		ginCtx, _ := gin.CreateTestContext(rec)
		httpReq, err := http.NewRequestWithContext(callCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
		if err != nil {
			return nil, err
		}
		httpReq.Header.Set("Content-Type", contentType)
		ginCtx.Request = httpReq

		parsed, err := s.openAIGateway.ParseOpenAIImagesRequest(ginCtx, bodyBytes)
		if err != nil {
			return nil, err
		}
		_, err = s.openAIGateway.ForwardImages(callCtx, ginCtx, account, bodyBytes, parsed, "")
		if err != nil {
			return nil, err
		}
		if rec.Code >= 400 {
			return nil, fmt.Errorf("openai upstream returned %d: %s", rec.Code, truncateStudioRunes(rec.Body.String(), 300))
		}
		return parseStudioOpenAIImagesResponse(callCtx, rec.Body.Bytes(), account.GetMappedModel(modelID))
	})
}

func (s *AdminImageStudioService) generateViaOpenAIAPIKey(
	ctx context.Context,
	account *Account,
	modelID, prompt, aspectRatio, imageSize, inputFidelity string,
	count int,
	refs []studioBinaryRef,
) (*studioAccountRunResult, error) {
	if s.accountTestSvc == nil {
		return nil, errors.New("account test service is not configured")
	}
	authToken := account.GetOpenAIApiKey()
	if strings.TrimSpace(authToken) == "" {
		authToken = account.GetCredential("api_key")
	}
	if strings.TrimSpace(authToken) == "" {
		return nil, errors.New("account has no API key configured")
	}

	baseURL := account.GetOpenAIBaseURL()
	if strings.TrimSpace(baseURL) == "" {
		baseURL = account.GetCredential("base_url")
	}
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://api.openai.com"
	}
	normalizedBaseURL, err := s.accountTestSvc.validateUpstreamBaseURL(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}

	upstreamModel := account.GetMappedModel(modelID)
	if strings.TrimSpace(upstreamModel) == "" {
		upstreamModel = modelID
	}

	endpoint := openAIImagesGenerationsEndpoint
	if len(refs) > 0 {
		endpoint = openAIImagesEditsEndpoint
	}
	apiURL := buildOpenAIImagesURL(normalizedBaseURL, endpoint)
	size := studioOpenAISizeFromRatio(aspectRatio)
	quality := studioOpenAIQualityFromSize(imageSize)
	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}

	sendRequest := func(fidelity string) (int, []byte, error) {
		var bodyBytes []byte
		var contentType string
		if len(refs) > 0 {
			bodyBytes, contentType, err = buildStudioOpenAIMultipartBody(upstreamModel, prompt, count, size, quality, fidelity, refs)
			if err != nil {
				return 0, nil, err
			}
		} else {
			payload := map[string]any{
				"model":  upstreamModel,
				"prompt": prompt,
				"n":      count,
			}
			if size != "" && size != "auto" {
				payload["size"] = size
			}
			if quality != "" && quality != "auto" && IsGPTImageGenerationModel(upstreamModel) {
				payload["quality"] = quality
			}
			if !IsGPTImageGenerationModel(upstreamModel) {
				payload["response_format"] = "b64_json"
			}
			bodyBytes, _ = json.Marshal(payload)
			contentType = "application/json"
		}

		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(bodyBytes))
		if reqErr != nil {
			return 0, nil, reqErr
		}
		req = req.WithContext(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileOpenAI))
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Authorization", "Bearer "+authToken)
		applyOpenAIAPIKeyIdentityHeaders(req.Header, account, account.GetOpenAIUserAgent())
		account.ApplyHeaderOverridesWithContext(req.Context(), req.Header)

		resp, doErr := s.accountTestSvc.httpUpstream.DoWithTLS(req, proxyURL, account.ID, account.Concurrency, s.accountTestSvc.tlsFPProfileService.ResolveTLSProfile(account))
		if doErr != nil {
			return 0, nil, doErr
		}
		defer func() { _ = resp.Body.Close() }()

		respBody, readErr := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
		if readErr != nil {
			return 0, nil, readErr
		}
		return resp.StatusCode, respBody, nil
	}

	statusCode, respBody, err := sendRequest(inputFidelity)
	if err != nil {
		return nil, err
	}
	if len(refs) > 0 && inputFidelity != "" && (statusCode == http.StatusBadRequest || statusCode == http.StatusUnprocessableEntity) &&
		strings.Contains(strings.ToLower(string(respBody)), "input_fidelity") {
		statusCode, respBody, err = sendRequest("")
		if err != nil {
			return nil, err
		}
	}
	if statusCode >= 400 {
		return nil, fmt.Errorf("upstream returned %d: %s", statusCode, truncateStudioRunes(string(respBody), 300))
	}
	return parseStudioOpenAIImagesResponse(ctx, respBody, upstreamModel)
}

func (s *AdminImageStudioService) generateViaGrok(
	ctx context.Context,
	account *Account,
	modelID, prompt, aspectRatio string,
	count int,
	refs []studioBinaryRef,
	history []studioTurnText,
) (*studioAccountRunResult, error) {
	if s.accountTestSvc == nil || s.accountTestSvc.grokTokenProvider == nil {
		return nil, errors.New("grok token provider is not configured")
	}
	authToken, err := s.accountTestSvc.grokTokenProvider.GetAccessToken(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain grok token: %w", err)
	}

	endpoint := GrokMediaEndpointImagesGenerations
	hasSource := len(refs) > 0
	if hasSource {
		endpoint = GrokMediaEndpointImagesEdits
	}
	effectiveModel := NormalizeGrokMediaModelForEndpoint(endpoint, account.GetMappedModel(modelID), hasSource)
	if effectiveModel == "" {
		effectiveModel = "grok-imagine-image-quality"
	}

	apiURL, err := buildGrokMediaURL(account, s.cfg, endpoint, "")
	if err != nil {
		return nil, err
	}

	effectivePrompt := composeStudioPromptWithHistory(prompt, refs, history)
	payload := map[string]any{
		"model":           effectiveModel,
		"prompt":          effectivePrompt,
		"n":               count,
		"response_format": "b64_json",
	}
	if aspectRatio != "" && aspectRatio != "auto" && !hasSource {
		payload["aspect_ratio"] = aspectRatio
	}
	if hasSource {
		if len(refs) > grokMediaMaxEditSourceImages {
			return nil, fmt.Errorf("当前有 %d 张参考图，Grok 改图最多支持 %d 张", len(refs), grokMediaMaxEditSourceImages)
		}
		images := make([]map[string]string, len(refs))
		for i, r := range refs {
			images[i] = grokMediaImageObject("data:" + r.MimeType + ";base64," + base64.StdEncoding.EncodeToString(r.Data))
		}
		payload["image"] = images[0]
		if len(images) > 1 {
			payload["images"] = images
		}
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, err
	}
	s.accountTestSvc.applyGrokTestRequestHeaders(req, account, authToken, "application/json")
	req.ContentLength = int64(len(payloadBytes))

	resp, err := s.accountTestSvc.httpUpstream.Do(req, s.accountTestSvc.grokTestProxyURL(account), account.ID, account.Concurrency)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("grok upstream returned %d: %s", resp.StatusCode, truncateStudioRunes(string(respBody), 300))
	}
	res, err := parseStudioOpenAIImagesResponse(ctx, respBody, effectiveModel)
	if err != nil {
		return nil, err
	}
	stripEchoedStudioResponseText(res, prompt, effectivePrompt)
	return res, nil
}

func (s *AdminImageStudioService) generateViaSharedGateway(
	ctx context.Context,
	group *Group,
	account *Account,
	modelID, prompt, aspectRatio, imageSize, inputFidelity string,
	count int,
	refs []studioBinaryRef,
	history []studioTurnText,
) (*studioAccountRunResult, error) {
	wireModel := account.GetMappedModel(modelID)
	if wireModel == "" {
		wireModel = modelID
	}
	clone := *account
	clone.Type = AccountTypeAPIKey
	clone.Credentials = cloneMapAny(account.Credentials)
	clone.Credentials["model_mapping"] = map[string]any{wireModel: wireModel}

	if isGeminiCompatibleImageModel(wireModel) && (group == nil || group.Platform == PlatformGemini || group.Platform == PlatformComposite) {
		if view, err := gatewayDiagnosticAccountFromSnapshot(ctx, account, account, group, domain.PlatformGatewayGemini, modelID); err == nil && view != nil {
			view.Type = AccountTypeAPIKey
			return s.runParallelSingleCalls(ctx, count, func(callCtx context.Context) (*studioAccountRunResult, error) {
				return s.generateViaGemini(callCtx, view, wireModel, prompt, aspectRatio, imageSize, refs, history)
			})
		}
	}
	effectivePrompt := composeStudioPromptWithHistory(prompt, refs, history)
	var (
		res *studioAccountRunResult
		err error
	)
	if view, viewErr := gatewayDiagnosticAccountFromSnapshot(ctx, account, account, group, domain.PlatformGatewayOpenAI, modelID); viewErr == nil && view != nil {
		view.Type = AccountTypeAPIKey
		res, err = s.generateViaOpenAIAPIKey(ctx, view, wireModel, effectivePrompt, aspectRatio, imageSize, inputFidelity, count, refs)
	} else {
		res, err = s.generateViaOpenAIAPIKey(ctx, &clone, wireModel, effectivePrompt, aspectRatio, imageSize, inputFidelity, count, refs)
	}
	if err != nil {
		return nil, err
	}
	stripEchoedStudioResponseText(res, prompt, effectivePrompt)
	return res, nil
}

func buildStudioOpenAIMultipartBody(model, prompt string, count int, size, quality, inputFidelity string, refs []studioBinaryRef) ([]byte, string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("model", model)
	_ = mw.WriteField("prompt", prompt)
	if count > 1 {
		_ = mw.WriteField("n", strconv.Itoa(count))
	}
	if size != "" && size != "auto" {
		_ = mw.WriteField("size", size)
	}
	if quality != "" && quality != "auto" && IsGPTImageGenerationModel(model) {
		_ = mw.WriteField("quality", quality)
	}
	if inputFidelity != "" && IsGPTImageGenerationModel(model) {
		_ = mw.WriteField("input_fidelity", inputFidelity)
	}
	fieldName := "image"
	if len(refs) > 1 {
		fieldName = "image[]"
	}
	for i, r := range refs {
		ext := studioExtForMime(r.MimeType)
		hdr := make(textproto.MIMEHeader)
		hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, fieldName, fmt.Sprintf("ref_%d%s", i+1, ext)))
		hdr.Set("Content-Type", r.MimeType)
		part, err := mw.CreatePart(hdr)
		if err != nil {
			return nil, "", err
		}
		if _, err := part.Write(r.Data); err != nil {
			return nil, "", err
		}
	}
	if err := mw.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), mw.FormDataContentType(), nil
}

func parseStudioOpenAIImagesResponse(ctx context.Context, body []byte, upstreamModel string) (*studioAccountRunResult, error) {
	var parsed struct {
		Data []struct {
			B64JSON       string `json:"b64_json"`
			URL           string `json:"url"`
			RevisedPrompt string `json:"revised_prompt"`
			MimeType      string `json:"mime_type"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse images response: %w", err)
	}
	if len(parsed.Data) == 0 {
		return nil, errors.New("upstream returned empty image list")
	}

	outputs := make([]studioRawOutput, 0, len(parsed.Data))
	var firstNote string
	for _, item := range parsed.Data {
		if firstNote == "" && strings.TrimSpace(item.RevisedPrompt) != "" {
			firstNote = strings.TrimSpace(item.RevisedPrompt)
		}
		switch {
		case strings.TrimSpace(item.B64JSON) != "":
			raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(item.B64JSON))
			if err != nil {
				continue
			}
			outputs = append(outputs, studioRawOutput{
				MimeType:      normalizeStudioImageMime(item.MimeType, raw),
				Data:          raw,
				RevisedPrompt: strings.TrimSpace(item.RevisedPrompt),
			})
		case strings.TrimSpace(item.URL) != "":
			raw, mimeType, err := downloadStudioImageURL(ctx, strings.TrimSpace(item.URL))
			if err != nil {
				return nil, fmt.Errorf("download generated image url failed: %w", err)
			}
			outputs = append(outputs, studioRawOutput{
				MimeType:      mimeType,
				Data:          raw,
				RevisedPrompt: strings.TrimSpace(item.RevisedPrompt),
			})
		}
	}
	if len(outputs) == 0 {
		return nil, errors.New("no valid image bytes returned from upstream")
	}
	return &studioAccountRunResult{
		UpstreamModel: upstreamModel,
		ResponseText:  firstNote,
		Outputs:       outputs,
	}, nil
}

func downloadStudioImageURL(ctx context.Context, rawURL string) ([]byte, string, error) {
	client := defaultImageDownloadHTTPClient()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, defaultImageMaxDownloadBytes+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(data)) > defaultImageMaxDownloadBytes {
		return nil, "", errors.New("downloaded image exceeds size limit")
	}
	detected, ok := detectAllowedStudioImageMime(data)
	if !ok {
		return nil, "", errors.New("downloaded payload is not a supported image")
	}
	return data, detected, nil
}

func (s *AdminImageStudioService) recordStudioUsageBestEffort(userID int64, group *Group, account *Account, turn *ImageStudioTurn, traceCollector *usagetrace.Collector) {
	if s.usageLogRepo == nil || s.apiKeyRepo == nil || account == nil || turn == nil || len(turn.OutputAssets) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if traceCollector != nil {
			ctx = usagetrace.WithCollector(ctx, traceCollector)
		}

		apiKeyID, err := s.ensureStudioInternalAPIKeyID(ctx, userID)
		if err != nil || apiKeyID <= 0 {
			return
		}
		if s.accountRepo != nil {
			_ = s.accountRepo.UpdateLastUsed(ctx, account.ID)
		}

		sizeTier := normalizeStudioGeminiSizeTier(turn.ImageSize)
		if sizeTier == "" {
			sizeTier = "1K"
		}
		var groupImgCfg *ImagePriceConfig
		rateMultiplier := 1.0
		var groupIDPtr *int64
		if group != nil {
			gid := group.ID
			groupIDPtr = &gid
			rateMultiplier = group.RateMultiplier
			if group.ImageRateIndependent {
				rateMultiplier = group.ImageRateMultiplier
			}
			groupImgCfg = &ImagePriceConfig{
				Price1K: group.ImagePrice1K,
				Price2K: group.ImagePrice2K,
				Price4K: group.ImagePrice4K,
			}
		}

		isVideo := normalizeStudioMediaType(turn.MediaType) == imageStudioMediaVideo
		imageCount := len(turn.OutputAssets)
		var totalCost float64
		if isVideo {
			imageCount = 0
			sizeTier = normalizeStudioVideoResolution(turn.ImageSize)
		} else if s.billingService != nil {
			cost := s.billingService.CalculateImageCost(turn.Model, sizeTier, len(turn.OutputAssets), groupImgCfg, rateMultiplier)
			if cost != nil {
				totalCost = cost.TotalCost
			}
		}

		durationMs := int(turn.LatencyMs)
		reqID := fmt.Sprintf("image-studio:%d", turn.ID)
		upstreamModel := strings.TrimSpace(turn.UpstreamModel)
		accRate := account.BillingRateMultiplier()
		inboundEndpoint := "/api/v1/admin/image-studio/generate"
		logEntry := &UsageLog{
			UserID:                userID,
			APIKeyID:              apiKeyID,
			AccountID:             account.ID,
			RequestID:             reqID,
			Model:                 turn.Model,
			RequestedModel:        turn.Model,
			UpstreamModel:         &upstreamModel,
			GroupID:               groupIDPtr,
			ImageCount:            imageCount,
			ImageSize:             &sizeTier,
			TotalCost:             totalCost,
			ActualCost:            0,
			BillingType:           BillingTypeBalance,
			RateMultiplier:        0,
			AccountRateMultiplier: &accRate,
			DurationMs:            &durationMs,
			InboundEndpoint:       &inboundEndpoint,
			CreatedAt:             turn.CreatedAt,
		}
		if writer, ok := s.usageLogRepo.(usageLogBestEffortWriter); ok {
			_ = writer.CreateBestEffort(ctx, logEntry)
		} else {
			_, _ = s.usageLogRepo.Create(ctx, logEntry)
		}
	}()
}

func (s *AdminImageStudioService) ensureStudioInternalAPIKeyID(ctx context.Context, userID int64) (int64, error) {
	s.internalKeyMu.Lock()
	defer s.internalKeyMu.Unlock()

	keys, _, err := s.apiKeyRepo.ListByUserID(ctx, userID, pagination.PaginationParams{Page: 1, PageSize: 100}, APIKeyListFilters{Search: imageStudioInternalKey})
	if err == nil {
		for _, k := range keys {
			if k.Name == imageStudioInternalKey {
				return k.ID, nil
			}
		}
	}

	buf := make([]byte, 24)
	_, _ = rand.Read(buf)
	newKey := &APIKey{
		UserID: userID,
		Key:    "sk-studio-" + hex.EncodeToString(buf),
		Name:   imageStudioInternalKey,
		Status: StatusActive,
	}
	if err := s.apiKeyRepo.Create(ctx, newKey); err != nil {
		return 0, err
	}
	return newKey.ID, nil
}

func studioPlatformSupportsImages(platform string) bool {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case PlatformGemini, PlatformAntigravity, PlatformOpenAI, PlatformGrok, PlatformGateway, PlatformComposite:
		return true
	default:
		return false
	}
}

func studioGroupSupportsImages(group *Group, bound []Account) bool {
	if group == nil || !studioPlatformSupportsImages(group.Platform) {
		return false
	}
	if group.Platform == PlatformComposite {
		return len(bound) > 0 || group.AccountCount > 0
	}
	return true
}

func defaultStudioModelsForPlatform(platform string) []string {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case PlatformAntigravity, PlatformGemini:
		return []string{"gemini-3-pro-image", "gemini-3.1-flash-image", "gemini-2.5-flash-image"}
	case PlatformOpenAI:
		return []string{"gpt-image-1.5", "gpt-image-1", "gpt-image-1-mini", "gpt-image-2"}
	case PlatformGrok:
		return []string{"grok-imagine-image-quality", "grok-imagine-image-2.0", "grok-imagine-edit"}
	case PlatformGateway:
		return []string{"gpt-image-1.5", "gemini-3-pro-image", "gemini-2.5-flash-image"}
	default:
		return nil
	}
}

func looksLikeStudioImageModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	if m == "" {
		return false
	}
	return isImageGenerationModel(m) ||
		isOpenAIImageGenerationModel(m) ||
		isGeminiCompatibleImageModel(m) ||
		strings.Contains(m, "image") ||
		strings.Contains(m, "imagen") ||
		strings.Contains(m, "dall-e") ||
		strings.Contains(m, "flux") ||
		strings.Contains(m, "banana") ||
		strings.Contains(m, "seedream") ||
		strings.Contains(m, "kolors")
}

func candidateImageModelsForAccount(acc *Account) []string {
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
		if k != "*" && !strings.Contains(k, "*") && looksLikeStudioImageModel(k) {
			add(k)
		}
	}
	for _, ag := range acc.AccountGroups {
		for _, m := range ag.AllowedModels {
			if looksLikeStudioImageModel(m) {
				add(m)
			}
		}
	}
	for _, m := range defaultStudioModelsForPlatform(acc.Platform) {
		add(m)
	}
	return out
}

func candidateImageModelsForGroup(group *Group, bound []Account) []string {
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
			if !strings.Contains(m, "*") && looksLikeStudioImageModel(m) {
				add(m)
			}
		}
	}
	for i := range bound {
		for _, m := range candidateImageModelsForAccount(&bound[i]) {
			add(m)
		}
	}
	for _, m := range defaultStudioModelsForPlatform(group.Platform) {
		add(m)
	}
	return out
}

// composeStudioPromptWithHistory builds the single text prompt for upstreams
// without separate turns: reference numbering, earlier context, then the request.
func composeStudioPromptWithHistory(prompt string, refs []studioBinaryRef, history []studioTurnText) string {
	return studioReferenceLegend(refs) + composeStudioHistoryPrompt(prompt, refs, history)
}

func composeStudioHistoryPrompt(prompt string, refs []studioBinaryRef, history []studioTurnText) string {
	if len(history) == 0 {
		return prompt
	}
	if len(refs) == 0 {
		last := strings.TrimSpace(history[len(history)-1].UserPrompt)
		if last == "" {
			return prompt
		}
		return fmt.Sprintf("Previous image context: %s\nCurrent request: %s", truncateStudioRunes(last, 600), prompt)
	}
	var contextLines []string
	first := strings.TrimSpace(history[0].UserPrompt)
	if first != "" {
		contextLines = append(contextLines, truncateStudioRunes(first, 400))
	}
	if len(history) > 1 {
		last := strings.TrimSpace(history[len(history)-1].UserPrompt)
		if last != "" && last != first {
			contextLines = append(contextLines, truncateStudioRunes(last, 400))
		}
	}
	if len(contextLines) == 0 {
		return prompt
	}
	var b strings.Builder
	b.WriteString("Keep the subject identity, clothing, accessories, and design details from the reference image and earlier turn context intact unless explicitly asked to remove or replace them (adapt how outerwear is worn if needed to reveal requested details rather than removing it).\n")
	b.WriteString("Earlier turn context:\n")
	for _, line := range contextLines {
		b.WriteString("- ")
		b.WriteString(line)
		b.WriteByte('\n')
	}
	b.WriteString("Current edit request:\n")
	b.WriteString(prompt)
	return b.String()
}

func stripEchoedStudioResponseText(res *studioAccountRunResult, sentPrompts ...string) {
	if res == nil {
		return
	}
	isEcho := func(text string) bool {
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			return false
		}
		for _, p := range sentPrompts {
			if trimmed == strings.TrimSpace(p) {
				return true
			}
		}
		return false
	}
	if isEcho(res.ResponseText) {
		res.ResponseText = ""
	}
	for i := range res.Outputs {
		if isEcho(res.Outputs[i].RevisedPrompt) {
			res.Outputs[i].RevisedPrompt = ""
		}
	}
}

func decodeStudioDataURL(input string) ([]byte, string, error) {
	trimmed := strings.TrimSpace(input)
	maxEncodedLen := (imageStudioMaxRefBytes*4)/3 + 64
	payload := trimmed
	if strings.HasPrefix(trimmed, "data:") {
		comma := strings.IndexByte(trimmed, ',')
		if comma <= 5 {
			return nil, "", errors.New("invalid image data URL")
		}
		payload = strings.TrimSpace(trimmed[comma+1:])
	}
	if len(payload) == 0 {
		return nil, "", errors.New("image payload is empty")
	}
	if len(payload) > maxEncodedLen {
		return nil, "", errors.New("reference image exceeds 20MB limit")
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, "", errors.New("invalid base64 image data")
	}
	if len(raw) == 0 {
		return nil, "", errors.New("image payload is empty")
	}
	detected, ok := detectAllowedStudioImageMime(raw)
	if !ok {
		return nil, "", errors.New("unsupported image format; expected PNG, JPEG, WebP, or GIF")
	}
	return raw, detected, nil
}

func detectAllowedStudioImageMime(data []byte) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	switch http.DetectContentType(data) {
	case "image/png":
		return "image/png", true
	case "image/jpeg":
		return "image/jpeg", true
	case "image/webp":
		return "image/webp", true
	case "image/gif":
		return "image/gif", true
	default:
		return "", false
	}
}

func normalizeStudioImageMime(hint string, data []byte) string {
	h := strings.ToLower(strings.TrimSpace(strings.Split(hint, ";")[0]))
	switch h {
	case "image/png", "image/jpeg", "image/webp", "image/gif", "video/mp4", "video/webm", "video/quicktime":
		return h
	case "image/jpg":
		return "image/jpeg"
	}
	if len(data) >= 12 && string(data[4:8]) == "ftyp" {
		return normalizeStudioVideoMime(h, data)
	}
	if len(data) >= 4 && data[0] == 0x1a && data[1] == 0x45 && data[2] == 0xdf && data[3] == 0xa3 {
		return "video/webm"
	}
	if len(data) > 0 {
		detected := http.DetectContentType(data)
		if strings.HasPrefix(detected, "image/") {
			return detected
		}
	}
	return "image/png"
}

func studioExtForMime(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(mimeType)) {
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	case "video/quicktime":
		return ".mov"
	default:
		return ".png"
	}
}

func normalizeStudioRouteMode(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), imageStudioRouteAccount) {
		return imageStudioRouteAccount
	}
	return imageStudioRouteGroup
}

func normalizeStudioAspectRatio(ratio string) string {
	r := strings.TrimSpace(ratio)
	switch r {
	case "1:1", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3", "21:9", "auto":
		return r
	default:
		return "1:1"
	}
}

func normalizeStudioImageSize(size string) string {
	s := strings.TrimSpace(size)
	switch strings.ToUpper(s) {
	case "1K", "2K", "4K":
		return strings.ToUpper(s)
	}
	switch strings.ToLower(s) {
	case "auto", "low", "medium", "high":
		return strings.ToLower(s)
	}
	return "1K"
}

func normalizeStudioInputFidelity(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "low", "high":
		return strings.ToLower(strings.TrimSpace(v))
	default:
		return ""
	}
}

func normalizeStudioGeminiSizeTier(size string) string {
	switch strings.ToUpper(strings.TrimSpace(size)) {
	case "1K", "2K", "4K":
		return strings.ToUpper(strings.TrimSpace(size))
	case "HIGH":
		return "2K"
	default:
		return "1K"
	}
}

func studioOpenAISizeFromRatio(ratio string) string {
	switch strings.TrimSpace(ratio) {
	case "16:9", "4:3", "3:2", "21:9":
		return "1536x1024"
	case "9:16", "3:4", "2:3":
		return "1024x1536"
	case "1:1":
		return "1024x1024"
	default:
		return "auto"
	}
}

func studioOpenAIQualityFromSize(size string) string {
	switch strings.ToLower(strings.TrimSpace(size)) {
	case "low":
		return "low"
	case "medium", "1k":
		return "medium"
	case "high", "2k", "4k":
		return "high"
	default:
		return "auto"
	}
}

func clampStudioCount(n int) int {
	if n < 1 {
		return 1
	}
	if n > 4 {
		return 4
	}
	return n
}

func deriveStudioSessionTitle(prompt string) string {
	clean := strings.Join(strings.Fields(prompt), " ")
	return truncateStudioRunes(clean, 24)
}

func truncateStudioRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}

func cloneMapAny(src map[string]any) map[string]any {
	if src == nil {
		return map[string]any{}
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
