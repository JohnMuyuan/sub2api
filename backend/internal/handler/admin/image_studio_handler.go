package admin

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	imageStudioPresetBodyLimit   = 32 << 20
	imageStudioGenerateBodyLimit = 64 << 20
)

type ImageStudioHandler struct {
	svc   *service.AdminImageStudioService
	tgBot *service.TelegramMediaBotService
}

func NewImageStudioHandler(svc *service.AdminImageStudioService, tgBot *service.TelegramMediaBotService) *ImageStudioHandler {
	return &ImageStudioHandler{svc: svc, tgBot: tgBot}
}

func (h *ImageStudioHandler) GetCatalog(c *gin.Context) {
	catalog, err := h.svc.GetCatalog(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, catalog)
}

func (h *ImageStudioHandler) ListSessions(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	sessions, err := h.svc.ListSessions(c.Request.Context(), c.Query("search"), limit)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, sessions)
}

type createImageStudioSessionRequest struct {
	Title       string `json:"title"`
	MediaType   string `json:"media_type"`
	RouteMode   string `json:"route_mode"`
	GroupID     *int64 `json:"group_id"`
	AccountID   *int64 `json:"account_id"`
	Model       string `json:"model"`
	AspectRatio string `json:"aspect_ratio"`
	ImageSize   string `json:"image_size"`
	Duration    int    `json:"duration"`
	ImageCount  int    `json:"image_count"`
	MultiTurn   *bool  `json:"multi_turn"`
}

func (h *ImageStudioHandler) CreateSession(c *gin.Context) {
	var req createImageStudioSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.BadRequest(c, "invalid request body")
		return
	}
	userID, ok := imageStudioActorID(c)
	if !ok {
		response.Unauthorized(c, "authentication required")
		return
	}
	multiTurn := true
	if req.MultiTurn != nil {
		multiTurn = *req.MultiTurn
	}
	sess, err := h.svc.CreateSession(c.Request.Context(), userID, &service.ImageStudioSession{
		Title:       req.Title,
		MediaType:   req.MediaType,
		RouteMode:   req.RouteMode,
		GroupID:     req.GroupID,
		AccountID:   req.AccountID,
		Model:       req.Model,
		AspectRatio: req.AspectRatio,
		ImageSize:   req.ImageSize,
		Duration:    req.Duration,
		ImageCount:  req.ImageCount,
		MultiTurn:   multiTurn,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, sess)
}

func (h *ImageStudioHandler) GetSessionDetail(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	detail, err := h.svc.GetSessionDetail(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

type updateImageStudioSessionRequest struct {
	Title     *string `json:"title"`
	MultiTurn *bool   `json:"multi_turn"`
}

func (h *ImageStudioHandler) UpdateSession(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	var req updateImageStudioSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}
	updated, err := h.svc.UpdateSession(c.Request.Context(), id, req.Title, req.MultiTurn)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, updated)
}

func (h *ImageStudioHandler) DeleteSession(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteSession(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

func (h *ImageStudioHandler) GetTurn(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	turn, err := h.svc.GetTurn(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, turn)
}

func (h *ImageStudioHandler) CancelTurn(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	turn, err := h.svc.CancelTurn(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, turn)
}

func (h *ImageStudioHandler) DeleteTurn(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteTurn(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

func (h *ImageStudioHandler) ListGallery(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	effectivePageSize := service.ClampImageStudioGalleryPageSize(pageSize)
	items, total, err := h.svc.ListGallery(c.Request.Context(), c.Query("search"), page, effectivePageSize)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, effectivePageSize)
}

func (h *ImageStudioHandler) ListPresets(c *gin.Context) {
	items, err := h.svc.ListPresets(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

func (h *ImageStudioHandler) CreatePreset(c *gin.Context) {
	userID, ok := imageStudioActorID(c)
	if !ok {
		response.Unauthorized(c, "authentication required")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, imageStudioPresetBodyLimit)
	var input service.ImageStudioCreatePresetInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}
	preset, err := h.svc.CreatePreset(c.Request.Context(), userID, input)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, preset)
}

type updateImageStudioPresetRequest struct {
	Name string `json:"name"`
}

func (h *ImageStudioHandler) UpdatePreset(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	var req updateImageStudioPresetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}
	preset, err := h.svc.UpdatePreset(c.Request.Context(), id, req.Name)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, preset)
}

func (h *ImageStudioHandler) DeletePreset(c *gin.Context) {
	id, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeletePreset(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

func (h *ImageStudioHandler) Generate(c *gin.Context) {
	userID, ok := imageStudioActorID(c)
	if !ok {
		response.Unauthorized(c, "authentication required")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, imageStudioGenerateBodyLimit)
	var input service.ImageStudioGenerateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}
	res, err := h.svc.Generate(c.Request.Context(), userID, input)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

func (h *ImageStudioHandler) ServeAsset(c *gin.Context) {
	exp, err := strconv.ParseInt(c.Query("exp"), 10, 64)
	if err != nil {
		response.ErrorFrom(c, service.ErrImageStudioAssetForbidden)
		return
	}
	fullPath, mimeType, err := h.svc.VerifyAndResolveAsset(c.Query("key"), exp, c.Query("sig"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	cacheControl := "private, max-age=3600"
	if c.Query("download") != "1" && strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		if thumb := strings.TrimSpace(c.Query("thumb")); thumb != "" {
			if thumbPath, thumbMime := h.svc.ResolveAssetThumbnail(c.Query("key"), fullPath, thumb); thumbMime != "" {
				fullPath = thumbPath
				mimeType = thumbMime
				cacheControl = "private, max-age=86400"
			}
		}
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", mimeType)
	c.Header("Cache-Control", cacheControl)
	if c.Query("download") == "1" {
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(fullPath)))
	}
	c.File(fullPath)
}

func (h *ImageStudioHandler) GetTelegramConfig(c *gin.Context) {
	if h.tgBot == nil {
		response.ErrorFrom(c, errors.New("telegram bot service is not configured"))
		return
	}
	view, err := h.tgBot.GetConfigView(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, view)
}

func (h *ImageStudioHandler) UpdateTelegramConfig(c *gin.Context) {
	if h.tgBot == nil {
		response.ErrorFrom(c, errors.New("telegram bot service is not configured"))
		return
	}
	var in service.TelegramMediaBotUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "invalid request body")
		return
	}
	userID, _ := imageStudioActorID(c)
	view, err := h.tgBot.UpdateConfig(c.Request.Context(), userID, in)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, view)
}

type testTelegramBotRequest struct {
	BotToken string `json:"bot_token"`
	ProxyURL string `json:"proxy_url"`
}

func (h *ImageStudioHandler) TestTelegramConnection(c *gin.Context) {
	if h.tgBot == nil {
		response.ErrorFrom(c, errors.New("telegram bot service is not configured"))
		return
	}
	var req testTelegramBotRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.BadRequest(c, "invalid request body")
		return
	}
	res, err := h.tgBot.TestConnection(c.Request.Context(), req.BotToken, req.ProxyURL)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

func imageStudioActorID(c *gin.Context) (int64, bool) {
	if subject, ok := middleware.GetAuthSubjectFromContext(c); ok && subject.UserID > 0 {
		return subject.UserID, true
	}
	return 0, false
}
