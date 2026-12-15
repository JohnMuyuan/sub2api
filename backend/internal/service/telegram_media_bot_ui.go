package service

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const tgPageSize = 8

func (s *TelegramMediaBotService) canAccessSession(st *tgChatState, chatType string, isAdmin bool, sessionID int64) bool {
	if isAdmin && chatType == "private" {
		return true
	}
	return sessionID > 0 && slices.Contains(st.SessionIDs, sessionID)
}

func (s *TelegramMediaBotService) handleCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery) {
	if cb.Message == nil {
		client.answerCallback(ctx, cb.ID, "", false)
		return
	}
	chatID := cb.Message.Chat.ID
	chatType := cb.Message.Chat.Type
	msgID := cb.Message.MessageID
	isMedia := cb.Message.hasMedia()
	userID := cb.From.ID
	cfg := s.currentConfig()
	isAdmin := s.isAdminUser(cfg, userID)
	if !s.isAuthorized(cfg, chatID, chatType, userID) {
		client.answerCallback(ctx, cb.ID, "无权操作", true)
		return
	}

	parts := strings.Split(cb.Data, ":")
	if len(parts) < 2 || parts[0] != "tg" {
		client.answerCallback(ctx, cb.ID, "", false)
		return
	}
	if parts[1] != "nop" {
		s.clearPendingJump(ctx, client, chatID, userID)
	}

	switch parts[1] {
	case "nop":
		client.answerCallback(ctx, cb.ID, "", false)

	case "jp":
		if len(parts) < 4 {
			client.answerCallback(ctx, cb.ID, "", false)
			return
		}
		total, _ := strconv.Atoi(parts[3])
		mode := ""
		if len(parts) >= 5 {
			mode = parts[4]
		}
		s.handleJumpPromptCallback(ctx, client, cb, chatID, chatType, msgID, isMedia, isAdmin, parts[2], total, mode)

	case "cp":
		if len(parts) < 3 {
			client.answerCallback(ctx, cb.ID, "", false)
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		s.handleCopyPromptCallback(ctx, client, cb, chatID, chatType, msgID, isAdmin, turnID)

	case "s":
		sub := "m"
		if len(parts) >= 3 {
			sub = parts[2]
		}
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		s.handleSettingsNav(ctx, client, cb, chatID, msgID, isMedia, isAdmin, sub, page)

	case "set":
		if len(parts) < 4 {
			client.answerCallback(ctx, cb.ID, "", false)
			return
		}
		field := parts[2]
		val := strings.Join(parts[3:], ":")
		s.handleSettingsSet(ctx, client, cb, chatID, msgID, isMedia, isAdmin, field, val)

	case "new":
		client.answerCallback(ctx, cb.ID, "已开启新会话", false)
		s.startNewSession(ctx, client, chatID, 0, msgID, isMedia)

	case "clrref":
		st := s.getChatState(ctx, chatID)
		st.StagedRefs = nil
		st.PresetKeys = nil
		s.saveChatState(ctx, chatID, st)
		client.answerCallback(ctx, cb.ID, "已清空参考图", false)
		if len(parts) >= 3 && parts[2] == "r" {
			s.showRefsPanel(ctx, client, chatID, msgID, 0, isMedia, isAdmin, 0)
			return
		}
		text, kb := s.renderSettingsMain(ctx, chatID, isAdmin)
		s.replacePanelWithText(ctx, client, chatID, msgID, 0, isMedia, text, kb)

	case "c":
		if len(parts) < 3 {
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		s.handleCancelCallback(ctx, client, cb, chatID, chatType, msgID, isAdmin, turnID)

	case "r":
		if len(parts) < 3 {
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		s.handleRetryCallback(ctx, client, cb, chatID, chatType, msgID, userID, isAdmin, turnID)

	case "d":
		if len(parts) < 3 {
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		s.handleDeleteTurnCallback(ctx, client, cb, chatID, chatType, msgID, isAdmin, turnID)

	case "o":
		if len(parts) < 4 {
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		idx, _ := strconv.Atoi(parts[3])
		s.handleOriginalCallback(ctx, client, cb, chatID, chatType, msgID, isAdmin, turnID, idx)

	case "u", "v":
		if len(parts) < 4 {
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		idx, _ := strconv.Atoi(parts[3])
		s.handleUseAssetCallback(ctx, client, cb, chatID, chatType, isAdmin, turnID, idx, parts[1] == "v")

	case "sp":
		if len(parts) < 4 {
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		idx, _ := strconv.Atoi(parts[3])
		s.handleSavePresetCallback(ctx, client, cb, chatID, chatType, isAdmin, turnID, idx)

	case "pr":
		page := 0
		mode := ""
		captionOnly := false
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		if len(parts) >= 4 {
			mode = parts[3]
		}
		if len(parts) >= 5 && parts[4] == "c" {
			captionOnly = true
		}
		if mode == "d" && !isAdmin {
			client.answerCallback(ctx, cb.ID, "仅管理员可删除预设", true)
			return
		}
		client.answerCallback(ctx, cb.ID, "", false)
		if captionOnly {
			s.refreshPresetsMeta(ctx, client, chatID, msgID, isMedia, isAdmin, page, mode)
		} else {
			s.showPresetsPanel(ctx, client, chatID, msgID, 0, isMedia, isAdmin, page, mode)
		}

	case "pt":
		if len(parts) < 3 {
			return
		}
		presetID, _ := strconv.ParseInt(parts[2], 10, 64)
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		inDetail := len(parts) >= 5 && parts[4] == "i"
		s.handleTogglePresetCallback(ctx, client, cb, chatID, msgID, isMedia, isAdmin, presetID, page, inDetail)

	case "pi":
		if len(parts) < 3 {
			return
		}
		presetID, _ := strconv.ParseInt(parts[2], 10, 64)
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		client.answerCallback(ctx, cb.ID, "", false)
		s.showPresetDetail(ctx, client, chatID, msgID, 0, isMedia, isAdmin, presetID, page)

	case "po":
		if len(parts) < 3 {
			return
		}
		presetID, _ := strconv.ParseInt(parts[2], 10, 64)
		s.handlePresetOriginalCallback(ctx, client, cb, chatID, msgID, isAdmin, presetID)

	case "pd":
		if len(parts) < 3 {
			return
		}
		presetID, _ := strconv.ParseInt(parts[2], 10, 64)
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		fromDetail := len(parts) >= 5 && parts[4] == "i"
		s.handleDeletePresetCallback(ctx, client, cb, chatID, msgID, isMedia, isAdmin, presetID, page, fromDetail)

	case "rf":
		page := 0
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		client.answerCallback(ctx, cb.ID, "", false)
		s.showRefsPanel(ctx, client, chatID, msgID, 0, isMedia, isAdmin, page)

	case "rfd":
		if len(parts) < 5 {
			return
		}
		kind := parts[2]
		idx, _ := strconv.Atoi(parts[3])
		page, _ := strconv.Atoi(parts[4])
		s.handleRemoveRefCallback(ctx, client, cb, chatID, msgID, isMedia, isAdmin, kind, idx, page)

	case "ss":
		page := 0
		delMode := false
		captionOnly := false
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		if len(parts) >= 4 && parts[3] == "d" {
			delMode = true
		}
		if len(parts) >= 5 && parts[4] == "c" {
			captionOnly = true
		}
		client.answerCallback(ctx, cb.ID, "", false)
		if captionOnly {
			s.refreshSessionsMeta(ctx, client, chatID, msgID, isMedia, chatType, isAdmin, page, delMode)
		} else {
			s.showSessionsPanel(ctx, client, chatID, msgID, 0, isMedia, chatType, isAdmin, page, delMode)
		}

	case "su":
		if len(parts) < 3 {
			return
		}
		sid, _ := strconv.ParseInt(parts[2], 10, 64)
		keepPanel := len(parts) >= 4 && parts[3] == "k"
		s.handleSwitchSessionCallback(ctx, client, cb, chatID, chatType, msgID, isAdmin, sid, keepPanel)

	case "sh":
		if len(parts) < 3 {
			return
		}
		sid, _ := strconv.ParseInt(parts[2], 10, 64)
		offset := 0
		if len(parts) >= 4 {
			offset, _ = strconv.Atoi(parts[3])
		}
		s.handleLoadHistoryCallback(ctx, client, cb, chatID, chatType, isAdmin, sid, offset)

	case "sd":
		if len(parts) < 3 {
			return
		}
		sid, _ := strconv.ParseInt(parts[2], 10, 64)
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		s.handleDeleteSessionCallback(ctx, client, cb, chatID, chatType, msgID, isMedia, isAdmin, sid, page)

	case "g":
		page := 0
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		client.answerCallback(ctx, cb.ID, "", false)
		s.showGalleryPanel(ctx, client, chatID, msgID, 0, isMedia, chatType, isAdmin, page)

	case "gi":
		if len(parts) < 3 {
			return
		}
		pos, _ := strconv.Atoi(parts[2])
		client.answerCallback(ctx, cb.ID, "", false)
		s.showGalleryDetail(ctx, client, chatID, msgID, 0, isMedia, chatType, isAdmin, pos)

	case "gd":
		if len(parts) < 4 {
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		pos, _ := strconv.Atoi(parts[3])
		s.handleGalleryDeleteCallback(ctx, client, cb, chatID, chatType, msgID, isMedia, isAdmin, turnID, pos)

	case "gp":
		if len(parts) < 4 {
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		idx, _ := strconv.Atoi(parts[3])
		s.handleGalleryLegacyPreview(ctx, client, cb, chatID, chatType, msgID, isAdmin, turnID, idx)

	default:
		client.answerCallback(ctx, cb.ID, "", false)
	}
}

func (s *TelegramMediaBotService) handleSettingsNav(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID, msgID int64, isMedia, isAdmin bool, sub string, page int) {
	var text string
	var kb *tgInlineKeyboard
	switch sub {
	case "grp":
		text, kb = s.renderGroupPicker(ctx, chatID, isAdmin, page)
	case "acc":
		if !isAdmin {
			client.answerCallback(ctx, cb.ID, "仅管理员可指定账号", true)
			return
		}
		text, kb = s.renderAccountPicker(ctx, chatID, page)
	case "mdl":
		text, kb = s.renderModelPicker(ctx, chatID, isAdmin, page)
	case "ar":
		text, kb = s.renderAspectRatioPicker(ctx, chatID)
	case "sz":
		text, kb = s.renderSizePicker(ctx, chatID)
	case "cnt":
		text, kb = s.renderCountOrDurationPicker(ctx, chatID)
	case "fid":
		text, kb = s.renderFidelityPicker(ctx, chatID)
	case "del":
		text, kb = s.renderDeliveryPicker(ctx, chatID)
	default:
		text, kb = s.renderSettingsMain(ctx, chatID, isAdmin)
	}
	s.replacePanelWithText(ctx, client, chatID, msgID, 0, isMedia, text, kb)
	client.answerCallback(ctx, cb.ID, "", false)
}

func (s *TelegramMediaBotService) handleSettingsSet(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID, msgID int64, isMedia, isAdmin bool, field, val string) {
	st := s.getChatState(ctx, chatID)
	switch field {
	case "mode":
		if val == imageStudioMediaVideo || val == imageStudioMediaImage {
			st.MediaType = val
			s.applyModeDefaults(ctx, st, isAdmin)
		}
	case "rm":
		if !isAdmin {
			client.answerCallback(ctx, cb.ID, "仅管理员可切换路由", true)
			return
		}
		st.RouteMode = normalizeStudioRouteMode(val)
		_, _, _, _, _ = s.resolveTargetAndModels(ctx, st, isAdmin)
	case "grp":
		gid, err := strconv.ParseInt(val, 10, 64)
		if err != nil || gid <= 0 {
			return
		}
		cfg := s.currentConfig()
		if !isAdmin && len(cfg.AllowedGroupIDs) > 0 && !slices.Contains(cfg.AllowedGroupIDs, gid) {
			client.answerCallback(ctx, cb.ID, "该分组未开放", true)
			return
		}
		st.RouteMode = imageStudioRouteGroup
		st.GroupID = &gid
		st.Model = ""
		st.CustomModel = ""
		_, _, _, _, _ = s.resolveTargetAndModels(ctx, st, isAdmin)
	case "acc":
		if !isAdmin {
			client.answerCallback(ctx, cb.ID, "仅管理员可指定账号", true)
			return
		}
		aid, err := strconv.ParseInt(val, 10, 64)
		if err != nil || aid <= 0 {
			return
		}
		st.RouteMode = imageStudioRouteAccount
		st.AccountID = &aid
		st.Model = ""
		st.CustomModel = ""
		_, _, _, _, _ = s.resolveTargetAndModels(ctx, st, isAdmin)
	case "mdl":
		idx, err := strconv.Atoi(val)
		if err != nil || idx < 0 {
			return
		}
		_, _, models, _, _ := s.resolveTargetAndModels(ctx, st, isAdmin)
		if idx >= len(models) {
			return
		}
		st.Model = models[idx]
		st.CustomModel = ""
	case "ar":
		st.AspectRatio = normalizeStudioAspectRatio(val)
	case "sz":
		if st.MediaType == imageStudioMediaVideo {
			st.ImageSize = normalizeStudioVideoResolution(val)
		} else {
			st.ImageSize = normalizeStudioImageSize(val)
		}
	case "cnt":
		n, _ := strconv.Atoi(val)
		if st.MediaType == imageStudioMediaVideo {
			st.VideoDuration = normalizeStudioVideoDuration(n)
		} else if n >= 1 && n <= 4 {
			st.ImageCount = n
		}
	case "fid":
		st.InputFidelity = val
	case "mt":
		st.MultiTurn = !st.MultiTurn
	case "del":
		st.DeliveryMode = val
	}
	s.saveChatState(ctx, chatID, st)
	text, kb := s.renderSettingsMain(ctx, chatID, isAdmin)
	s.replacePanelWithText(ctx, client, chatID, msgID, 0, isMedia, text, kb)
	client.answerCallback(ctx, cb.ID, "已更新", false)
}

func (s *TelegramMediaBotService) renderSettingsMain(ctx context.Context, chatID int64, isAdmin bool) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	_, _, _, targetLabel, _ := s.resolveTargetAndModels(ctx, st, isAdmin)
	isVideo := st.MediaType == imageStudioMediaVideo
	model := s.effectiveTGModel(st)
	if model == "" {
		model = "（未选择）"
	}
	modeLabel := "🖼️ 图片"
	if isVideo {
		modeLabel = "🎬 视频"
	}
	sessLabel := "新会话"
	if st.ActiveSessionID > 0 {
		sessLabel = fmt.Sprintf("#%d", st.ActiveSessionID)
		if s.studioSvc != nil {
			if detail, err := s.studioSvc.GetSessionDetail(ctx, st.ActiveSessionID); err == nil && detail != nil && detail.Session != nil {
				sessLabel = fmt.Sprintf("#%d · %s", detail.Session.ID, tgCleanInlineText(tgSessionTitle(detail.Session), 20))
			}
		}
	}
	delLabel := map[string]string{
		tgDeliveryPreview:  "预览图（附原图按钮）",
		tgDeliveryDocument: "仅无损原图",
		tgDeliveryBoth:     "预览图 + 原图",
	}[st.DeliveryMode]

	var b strings.Builder
	b.WriteString("<b>⚙️ 媒体生成站 · 参数设置</b>\n\n")
	fmt.Fprintf(&b, "模式：<b>%s</b>\n", modeLabel)
	fmt.Fprintf(&b, "路由：<code>%s</code>\n", tgEsc(targetLabel))
	fmt.Fprintf(&b, "模型：<code>%s</code>\n", tgEsc(model))
	fmt.Fprintf(&b, "画幅：<code>%s</code>\n", tgEsc(st.AspectRatio))
	if isVideo {
		fmt.Fprintf(&b, "分辨率：<code>%s</code> · 时长：<code>%ds</code>\n", tgEsc(st.ImageSize), st.VideoDuration)
	} else {
		fmt.Fprintf(&b, "画质：<code>%s</code> · 张数：<code>%d 张</code>\n", tgEsc(st.ImageSize), st.ImageCount)
		if strings.HasPrefix(strings.ToLower(model), "gpt-image") {
			fmt.Fprintf(&b, "参考图保真：<code>%s</code>\n", tgEsc(st.InputFidelity))
		}
		mt := "关闭"
		if st.MultiTurn {
			mt = "开启"
		}
		fmt.Fprintf(&b, "多轮改图：<b>%s</b>\n", mt)
		fmt.Fprintf(&b, "回传方式：%s\n", delLabel)
	}
	fmt.Fprintf(&b, "当前会话：<code>%s</code>\n", tgEsc(sessLabel))
	fmt.Fprintf(&b, "参考图：暂存 <b>%d</b> 张 · 预设 <b>%d</b> 张\n", len(st.StagedRefs), len(st.PresetKeys))

	rows := [][]tgInlineButton{
		{
			{Text: tgCheck(!isVideo) + "🖼️ 图片", CallbackData: "tg:set:mode:image"},
			{Text: tgCheck(isVideo) + "🎬 视频", CallbackData: "tg:set:mode:video"},
		},
	}
	if isAdmin {
		rows = append(rows, []tgInlineButton{
			{Text: tgCheck(st.RouteMode == imageStudioRouteGroup) + "📦 分组调度", CallbackData: "tg:set:rm:group"},
			{Text: tgCheck(st.RouteMode == imageStudioRouteAccount) + "🔑 指定账号", CallbackData: "tg:set:rm:account"},
		})
	}
	targetBtn := tgInlineButton{Text: "📦 选择分组", CallbackData: "tg:s:grp:0"}
	if isAdmin && st.RouteMode == imageStudioRouteAccount {
		targetBtn = tgInlineButton{Text: "🔑 选择账号", CallbackData: "tg:s:acc:0"}
	}
	rows = append(rows, []tgInlineButton{
		targetBtn,
		{Text: "🤖 选择模型", CallbackData: "tg:s:mdl:0"},
	})
	if isVideo {
		rows = append(rows, []tgInlineButton{
			{Text: "📐 画幅比例", CallbackData: "tg:s:ar"},
			{Text: "🎞️ 分辨率", CallbackData: "tg:s:sz"},
			{Text: "⏱️ 时长", CallbackData: "tg:s:cnt"},
		})
	} else {
		rows = append(rows, []tgInlineButton{
			{Text: "📐 画幅比例", CallbackData: "tg:s:ar"},
			{Text: "✨ 清晰度", CallbackData: "tg:s:sz"},
			{Text: "🔢 张数", CallbackData: "tg:s:cnt"},
		})
		mtBtnText := "🔗 多轮：关"
		if st.MultiTurn {
			mtBtnText = "🔗 多轮：开"
		}
		extraRow := []tgInlineButton{
			{Text: mtBtnText, CallbackData: "tg:set:mt:toggle"},
			{Text: "📤 回传方式", CallbackData: "tg:s:del"},
		}
		if strings.HasPrefix(strings.ToLower(model), "gpt-image") {
			extraRow = append(extraRow, tgInlineButton{Text: "🎯 保真度", CallbackData: "tg:s:fid"})
		}
		rows = append(rows, extraRow)
	}
	totalRefs := len(st.StagedRefs) + len(st.PresetKeys)
	rows = append(rows, []tgInlineButton{
		{Text: fmt.Sprintf("⭐ 预设(%d)", len(st.PresetKeys)), CallbackData: "tg:pr:0"},
		{Text: fmt.Sprintf("📎 参考图(%d)", totalRefs), CallbackData: "tg:rf:0"},
	})
	rows = append(rows, []tgInlineButton{
		{Text: "📂 历史会话", CallbackData: "tg:ss:0"},
		{Text: "🖼️ 媒体画廊", CallbackData: "tg:g:0"},
	})
	if st.ActiveSessionID > 0 {
		rows = append(rows, []tgInlineButton{
			{Text: "📜 同步记录", CallbackData: fmt.Sprintf("tg:sh:%d:0", st.ActiveSessionID)},
			{Text: "🆕 新会话", CallbackData: "tg:new"},
		})
	} else {
		rows = append(rows, []tgInlineButton{
			{Text: "🆕 新会话", CallbackData: "tg:new"},
		})
	}
	return b.String(), &tgInlineKeyboard{InlineKeyboard: rows}
}

func tgCheck(on bool) string {
	if on {
		return "✓ "
	}
	return ""
}

func (s *TelegramMediaBotService) renderGroupPicker(ctx context.Context, chatID int64, isAdmin bool, page int) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	groups, _, err := s.scopedCatalog(ctx, st.MediaType, isAdmin)
	if err != nil {
		return "❌ 加载分组失败：" + tgEsc(err.Error()), backToSettingsKB()
	}
	if len(groups) == 0 {
		return "暂无可用分组，请先在后台配置。", backToSettingsKB()
	}
	start, end, totalPages := tgPageBounds(len(groups), page, tgPageSize)
	clampedPage := start / tgPageSize
	var rows [][]tgInlineButton
	for _, g := range groups[start:end] {
		selected := st.GroupID != nil && *st.GroupID == g.ID && st.RouteMode == imageStudioRouteGroup
		label := fmt.Sprintf("%s%s (%s)", tgCheck(selected), g.Name, g.Platform)
		rows = append(rows, []tgInlineButton{{Text: truncateStudioRunes(label, 48), CallbackData: fmt.Sprintf("tg:set:grp:%d", g.ID)}})
	}
	rows = append(rows, tgPagerRowWithIndicator("tg:s:grp", "", clampedPage, totalPages, "grp")...)
	rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
	return fmt.Sprintf("<b>📦 选择目标分组</b>（%d/%d）", clampedPage+1, totalPages), &tgInlineKeyboard{InlineKeyboard: rows}
}

func (s *TelegramMediaBotService) renderAccountPicker(ctx context.Context, chatID int64, page int) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	_, accounts, err := s.scopedCatalog(ctx, st.MediaType, true)
	if err != nil {
		return "❌ 加载账号失败：" + tgEsc(err.Error()), backToSettingsKB()
	}
	if len(accounts) == 0 {
		return "暂无可用账号。", backToSettingsKB()
	}
	start, end, totalPages := tgPageBounds(len(accounts), page, tgPageSize)
	clampedPage := start / tgPageSize
	var rows [][]tgInlineButton
	for _, a := range accounts[start:end] {
		selected := st.AccountID != nil && *st.AccountID == a.ID && st.RouteMode == imageStudioRouteAccount
		label := fmt.Sprintf("%s%s (%s)", tgCheck(selected), a.Name, a.Platform)
		rows = append(rows, []tgInlineButton{{Text: truncateStudioRunes(label, 48), CallbackData: fmt.Sprintf("tg:set:acc:%d", a.ID)}})
	}
	rows = append(rows, tgPagerRowWithIndicator("tg:s:acc", "", clampedPage, totalPages, "acc")...)
	rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
	return fmt.Sprintf("<b>🔑 选择指定账号</b>（%d/%d）", clampedPage+1, totalPages), &tgInlineKeyboard{InlineKeyboard: rows}
}

func (s *TelegramMediaBotService) renderModelPicker(ctx context.Context, chatID int64, isAdmin bool, page int) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	_, _, models, targetLabel, err := s.resolveTargetAndModels(ctx, st, isAdmin)
	if err != nil {
		return "❌ 加载模型失败：" + tgEsc(err.Error()), backToSettingsKB()
	}
	cur := s.effectiveTGModel(st)
	var rows [][]tgInlineButton
	if len(models) > 0 {
		start, end, totalPages := tgPageBounds(len(models), page, tgPageSize)
		clampedPage := start / tgPageSize
		for i := start; i < end; i++ {
			m := models[i]
			rows = append(rows, []tgInlineButton{{Text: tgCheck(cur == m) + m, CallbackData: fmt.Sprintf("tg:set:mdl:%d", i)}})
		}
		rows = append(rows, tgPagerRowWithIndicator("tg:s:mdl", "", clampedPage, totalPages, "mdl")...)
	}
	rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
	return fmt.Sprintf("<b>🤖 选择模型</b>（%s）\n也可发送 <code>/model 模型名</code> 手动指定。", tgEsc(targetLabel)), &tgInlineKeyboard{InlineKeyboard: rows}
}

func (s *TelegramMediaBotService) renderAspectRatioPicker(ctx context.Context, chatID int64) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	options := []string{"auto", "1:1", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3", "21:9"}
	var rows [][]tgInlineButton
	for i := 0; i < len(options); i += 3 {
		var row []tgInlineButton
		for j := i; j < i+3 && j < len(options); j++ {
			v := options[j]
			lbl := v
			if v == "auto" {
				lbl = "自动"
			}
			row = append(row, tgInlineButton{Text: tgCheck(st.AspectRatio == v) + lbl, CallbackData: "tg:set:ar:" + v})
		}
		rows = append(rows, row)
	}
	rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
	return "<b>📐 选择画幅比例</b>", &tgInlineKeyboard{InlineKeyboard: rows}
}

func (s *TelegramMediaBotService) renderSizePicker(ctx context.Context, chatID int64) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	var opts [][2]string
	if st.MediaType == imageStudioMediaVideo {
		opts = [][2]string{{"480p", "480p"}, {"720p", "720p"}, {"1080p", "1080p"}}
	} else if strings.HasPrefix(strings.ToLower(s.effectiveTGModel(st)), "gpt-image") {
		opts = [][2]string{{"auto", "自动"}, {"medium", "标准"}, {"high", "高质量"}}
	} else {
		opts = [][2]string{{"1K", "1K 标准"}, {"2K", "2K 高清"}, {"4K", "4K 超清"}}
	}
	var row []tgInlineButton
	for _, o := range opts {
		row = append(row, tgInlineButton{Text: tgCheck(strings.EqualFold(st.ImageSize, o[0])) + o[1], CallbackData: "tg:set:sz:" + o[0]})
	}
	return "<b>✨ 选择清晰度 / 分辨率</b>", &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{row, {{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}}}}
}

func (s *TelegramMediaBotService) renderCountOrDurationPicker(ctx context.Context, chatID int64) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	if st.MediaType == imageStudioMediaVideo {
		durs := []int{4, 5, 6, 8, 10, 15}
		var rows [][]tgInlineButton
		for i := 0; i < len(durs); i += 3 {
			var row []tgInlineButton
			for j := i; j < i+3 && j < len(durs); j++ {
				d := durs[j]
				row = append(row, tgInlineButton{Text: fmt.Sprintf("%s%d 秒", tgCheck(st.VideoDuration == d), d), CallbackData: fmt.Sprintf("tg:set:cnt:%d", d)})
			}
			rows = append(rows, row)
		}
		rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
		return "<b>⏱️ 选择视频时长</b>", &tgInlineKeyboard{InlineKeyboard: rows}
	}
	counts := []int{1, 2, 4}
	var row []tgInlineButton
	for _, n := range counts {
		row = append(row, tgInlineButton{Text: fmt.Sprintf("%s%d 张", tgCheck(st.ImageCount == n), n), CallbackData: fmt.Sprintf("tg:set:cnt:%d", n)})
	}
	return "<b>🔢 选择单次生成张数</b>", &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{row, {{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}}}}
}

func (s *TelegramMediaBotService) renderFidelityPicker(ctx context.Context, chatID int64) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	opts := [][2]string{{"auto", "自动"}, {"low", "低"}, {"high", "高"}}
	var row []tgInlineButton
	for _, o := range opts {
		row = append(row, tgInlineButton{Text: tgCheck(st.InputFidelity == o[0]) + o[1], CallbackData: "tg:set:fid:" + o[0]})
	}
	return "<b>🎯 选择参考图保真度</b>", &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{row, {{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}}}}
}

func (s *TelegramMediaBotService) renderDeliveryPicker(ctx context.Context, chatID int64) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	opts := [][2]string{
		{tgDeliveryPreview, "预览图（附原图按钮）"},
		{tgDeliveryDocument, "仅无损原图文件"},
		{tgDeliveryBoth, "预览图 + 原图文件"},
	}
	var rows [][]tgInlineButton
	for _, o := range opts {
		rows = append(rows, []tgInlineButton{{Text: tgCheck(st.DeliveryMode == o[0]) + o[1], CallbackData: "tg:set:del:" + o[0]}})
	}
	rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
	return "<b>📤 选择图片回传方式</b>", &tgInlineKeyboard{InlineKeyboard: rows}
}

func (s *TelegramMediaBotService) handleCancelCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isAdmin bool, turnID int64) {
	turn, err := s.studioSvc.GetTurn(ctx, turnID)
	if err != nil || turn == nil {
		client.answerCallback(ctx, cb.ID, "任务不存在", true)
		return
	}
	if !s.canAccessSession(s.getChatState(ctx, chatID), chatType, isAdmin, turn.SessionID) {
		client.answerCallback(ctx, cb.ID, "无权取消", true)
		return
	}
	updated, err := s.studioSvc.CancelTurn(ctx, turnID)
	if err != nil {
		client.answerCallback(ctx, cb.ID, "取消失败", true)
		return
	}
	if updated != nil && updated.Status == imageStudioStatusSucceeded {
		client.answerCallback(ctx, cb.ID, "该任务已生成完成", false)
		return
	}
	s.markWatchTurnCancelAcked(turnID)
	kb := tgTurnRetryKB(turnID, turn.Prompt)
	if updated != nil && updated.Status == imageStudioStatusFailed && !isStudioTurnCancelled(updated) {
		errMsg := strings.TrimSpace(updated.ErrorMessage)
		if errMsg == "" {
			errMsg = "未知错误"
		}
		client.answerCallback(ctx, cb.ID, "任务在取消前已失败", false)
		_ = client.editMessageText(ctx, chatID, msgID, "🛑 已取消等待（取消前上游已返回错误："+tgEsc(errMsg)+"）", kb)
		return
	}
	client.answerCallback(ctx, cb.ID, "已取消生成", false)
	_ = client.editMessageText(ctx, chatID, msgID, "🛑 已取消生成。", kb)
}

func (s *TelegramMediaBotService) handleCopyPromptCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isAdmin bool, turnID int64) {
	turn, err := s.studioSvc.GetTurn(ctx, turnID)
	if err != nil || turn == nil {
		client.answerCallback(ctx, cb.ID, "记录不存在", true)
		return
	}
	if !s.canAccessSession(s.getChatState(ctx, chatID), chatType, isAdmin, turn.SessionID) {
		client.answerCallback(ctx, cb.ID, "无权查看", true)
		return
	}
	prompt := strings.TrimSpace(turn.Prompt)
	if prompt == "" {
		client.answerCallback(ctx, cb.ID, "该记录没有提示词", false)
		return
	}
	chunks := splitTGPreChunks(prompt, 3800)
	client.answerCallback(ctx, cb.ID, "已发送提示词，点代码块即可复制", false)
	for i, chunk := range chunks {
		reply := int64(0)
		if i == 0 {
			reply = msgID
		}
		_, _ = client.sendMessage(ctx, chatID, reply, "<pre>"+chunk+"</pre>", nil)
	}
}

func tgJumpUnit(target string) (string, bool) {
	switch target {
	case "gi", "pi":
		return "序号", true
	case "g", "ss", "pr", "rf", "grp", "acc", "mdl":
		return "页码", true
	default:
		return "", false
	}
}

func (s *TelegramMediaBotService) handleJumpPromptCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isMedia, isAdmin bool, target string, total int, mode string) {
	unit, ok := tgJumpUnit(target)
	if !ok || total < 2 {
		client.answerCallback(ctx, cb.ID, "", false)
		return
	}
	if !isAdmin && (target == "acc" || (target == "pr" && mode == "d")) {
		client.answerCallback(ctx, cb.ID, "仅管理员可操作", true)
		return
	}
	text := fmt.Sprintf("🔢 请输入要跳转的%s（1–%d），直接回复本消息即可（发送「取消」放弃）。", unit, total)
	selective := chatType != "private"
	if selective {
		name := strings.TrimSpace(cb.From.FirstName)
		if name == "" {
			name = "你"
		}
		text = fmt.Sprintf("<a href=\"tg://user?id=%d\">%s</a> %s", cb.From.ID, tgEsc(name), text)
	}
	sent, err := client.sendForceReply(ctx, chatID, msgID, text, fmt.Sprintf("输入 1-%d 之间的%s", total, unit), selective)
	if err != nil {
		client.answerCallback(ctx, cb.ID, "发起跳转失败", true)
		return
	}
	var promptMsgID int64
	if sent != nil {
		promptMsgID = sent.MessageID
	}
	s.setPendingJump(chatID, cb.From.ID, tgPendingJump{
		Target:       target,
		Mode:         mode,
		Total:        total,
		PanelMsgID:   msgID,
		PanelIsMedia: isMedia,
		PromptMsgID:  promptMsgID,
		ExpiresAt:    time.Now().Add(tgJumpTimeout),
	})
	client.answerCallback(ctx, cb.ID, "", false)
}

func (s *TelegramMediaBotService) tryHandlePendingJump(ctx context.Context, client *tgClient, msg *tgMessage, cleanedText string, isAdmin bool) bool {
	chatID := msg.Chat.ID
	userID := msg.From.ID
	p, ok := s.peekPendingJump(chatID, userID)
	if !ok {
		return false
	}
	isReply := msg.ReplyToMessage != nil && p.PromptMsgID > 0 && msg.ReplyToMessage.MessageID == p.PromptMsgID
	if msg.Chat.Type != "private" && !isReply {
		return false
	}
	raw := strings.TrimSpace(cleanedText)
	if raw == "" {
		return false
	}
	if raw == "取消" || strings.EqualFold(raw, "cancel") {
		s.clearPendingJump(ctx, client, chatID, userID)
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "已取消跳转。", nil)
		return true
	}
	unit, _ := tgJumpUnit(p.Target)
	num, err := strconv.Atoi(raw)
	if err != nil {
		if isReply {
			_, _ = client.sendMessage(ctx, chatID, msg.MessageID, fmt.Sprintf("请输入 1–%d 之间的整数%s，或发送「取消」。", p.Total, unit), nil)
			return true
		}
		// Plain private-chat text is treated as a normal prompt instead of swallowing it.
		s.clearPendingJump(ctx, client, chatID, userID)
		return false
	}
	if num < 1 || num > p.Total {
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, fmt.Sprintf("超出范围，请输入 1–%d 之间的%s（发送「取消」放弃）。", p.Total, unit), nil)
		return true
	}
	s.clearPendingJump(ctx, client, chatID, userID)
	s.executePendingJump(ctx, client, chatID, msg.Chat.Type, isAdmin, p, num-1)
	return true
}

func (s *TelegramMediaBotService) executePendingJump(ctx context.Context, client *tgClient, chatID int64, chatType string, isAdmin bool, p tgPendingJump, idx int) {
	switch p.Target {
	case "g":
		s.showGalleryPanel(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, chatType, isAdmin, idx)
	case "gi":
		s.showGalleryDetail(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, chatType, isAdmin, idx)
	case "ss":
		s.showSessionsPanel(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, chatType, isAdmin, idx, p.Mode == "d")
	case "pr":
		mode := p.Mode
		if mode == "d" && !isAdmin {
			mode = ""
		}
		s.showPresetsPanel(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, isAdmin, idx, mode)
	case "pi":
		presets, err := s.studioSvc.ListPresets(ctx)
		if err != nil || len(presets) == 0 {
			s.showPresetsPanel(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, isAdmin, 0, "")
			return
		}
		pos := min(max(idx, 0), len(presets)-1)
		s.showPresetDetail(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, isAdmin, presets[pos].ID, pos/tgGridPageSize)
	case "rf":
		s.showRefsPanel(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, isAdmin, idx)
	case "grp":
		text, kb := s.renderGroupPicker(ctx, chatID, isAdmin, idx)
		s.replacePanelWithText(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, text, kb)
	case "acc":
		if !isAdmin {
			return
		}
		text, kb := s.renderAccountPicker(ctx, chatID, idx)
		s.replacePanelWithText(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, text, kb)
	case "mdl":
		text, kb := s.renderModelPicker(ctx, chatID, isAdmin, idx)
		s.replacePanelWithText(ctx, client, chatID, p.PanelMsgID, 0, p.PanelIsMedia, text, kb)
	}
}

func (s *TelegramMediaBotService) handleRetryCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID, userID int64, isAdmin bool, turnID int64) {
	turn, err := s.studioSvc.GetTurn(ctx, turnID)
	if err != nil || turn == nil {
		client.answerCallback(ctx, cb.ID, "记录不存在", true)
		return
	}
	if !s.canAccessSession(s.getChatState(ctx, chatID), chatType, isAdmin, turn.SessionID) {
		client.answerCallback(ctx, cb.ID, "无权重试", true)
		return
	}
	var refKeys []string
	for _, r := range turn.ReferenceAssets {
		if r.LocalKey != "" && !isStudioVideoMime(r.MimeType) {
			refKeys = append(refKeys, r.LocalKey)
		}
	}
	client.answerCallback(ctx, cb.ID, "正在重新生成…", false)
	synth := &tgMessage{MessageID: msgID, Chat: tgChat{ID: chatID, Type: chatType}, From: &tgUser{ID: userID}}
	go s.startGeneration(ctx, client, synth, turn.MediaType, turn.Prompt, nil, refKeys, isAdmin)
}

func (s *TelegramMediaBotService) handleDeleteTurnCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isAdmin bool, turnID int64) {
	turn, err := s.studioSvc.GetTurn(ctx, turnID)
	if err != nil || turn == nil {
		client.answerCallback(ctx, cb.ID, "记录不存在", true)
		return
	}
	if !s.canAccessSession(s.getChatState(ctx, chatID), chatType, isAdmin, turn.SessionID) {
		client.answerCallback(ctx, cb.ID, "无权删除", true)
		return
	}
	if err := s.studioSvc.DeleteTurn(ctx, turnID); err != nil {
		client.answerCallback(ctx, cb.ID, "删除失败", true)
		return
	}
	client.deleteMessage(ctx, chatID, msgID)
	client.answerCallback(ctx, cb.ID, "已删除", false)
}

func (s *TelegramMediaBotService) handleOriginalCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isAdmin bool, turnID int64, idx int) {
	turn, err := s.studioSvc.GetTurn(ctx, turnID)
	if err != nil || turn == nil || idx < 0 || idx >= len(turn.OutputAssets) {
		client.answerCallback(ctx, cb.ID, "文件不存在", true)
		return
	}
	if !s.canAccessSession(s.getChatState(ctx, chatID), chatType, isAdmin, turn.SessionID) {
		client.answerCallback(ctx, cb.ID, "无权下载", true)
		return
	}
	asset := turn.OutputAssets[idx]
	fullPath, _, sz, err := s.studioSvc.ReadLocalAsset(asset.LocalKey)
	if err != nil {
		client.answerCallback(ctx, cb.ID, "读取原图失败", true)
		return
	}
	if sz > telegramMaxUploadBytes {
		client.answerCallback(ctx, cb.ID, "文件超过 50MB 限制", true)
		return
	}
	client.answerCallback(ctx, cb.ID, "正在发送原图…", false)
	go func() {
		client.sendChatAction(ctx, chatID, "upload_document")
		_, _ = client.sendFile(ctx, "sendDocument", "document", chatID, msgID, fullPath, fmt.Sprintf("原图 #%d", idx+1), nil, nil)
	}()
}

func (s *TelegramMediaBotService) handleUseAssetCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, isAdmin bool, turnID int64, idx int, toVideo bool) {
	turn, err := s.studioSvc.GetTurn(ctx, turnID)
	if err != nil || turn == nil || idx < 0 || idx >= len(turn.OutputAssets) {
		client.answerCallback(ctx, cb.ID, "文件不存在", true)
		return
	}
	st := s.getChatState(ctx, chatID)
	if !s.canAccessSession(st, chatType, isAdmin, turn.SessionID) {
		client.answerCallback(ctx, cb.ID, "无权操作", true)
		return
	}
	asset := turn.OutputAssets[idx]
	if isStudioVideoMime(asset.MimeType) {
		client.answerCallback(ctx, cb.ID, "视频不能作为参考图", true)
		return
	}
	if !slices.ContainsFunc(st.StagedRefs, func(r tgStagedRef) bool { return r.LocalKey == asset.LocalKey }) {
		if len(st.StagedRefs)+len(st.PresetKeys) >= imageStudioMaxRefs {
			client.answerCallback(ctx, cb.ID, "参考图数量已达上限", true)
			return
		}
		st.StagedRefs = append(st.StagedRefs, tgStagedRef{Label: fmt.Sprintf("turn_%d_%d", turnID, idx+1), LocalKey: asset.LocalKey})
	}
	if toVideo {
		st.MediaType = imageStudioMediaVideo
		s.applyModeDefaults(ctx, st, isAdmin)
		s.saveChatState(ctx, chatID, st)
		client.answerCallback(ctx, cb.ID, "已设为参考图并切至视频模式，直接发提示词即可", true)
		return
	}
	s.saveChatState(ctx, chatID, st)
	client.answerCallback(ctx, cb.ID, "已加入参考图，直接发提示词即可生成", false)
}

func (s *TelegramMediaBotService) handleSavePresetCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, isAdmin bool, turnID int64, idx int) {
	if !isAdmin {
		client.answerCallback(ctx, cb.ID, "仅管理员可保存预设", true)
		return
	}
	turn, err := s.studioSvc.GetTurn(ctx, turnID)
	if err != nil || turn == nil || idx < 0 || idx >= len(turn.OutputAssets) {
		client.answerCallback(ctx, cb.ID, "文件不存在", true)
		return
	}
	asset := turn.OutputAssets[idx]
	if isStudioVideoMime(asset.MimeType) {
		client.answerCallback(ctx, cb.ID, "视频不能存为参考图预设", true)
		return
	}
	preset, err := s.studioSvc.CreatePreset(ctx, s.resolveActorUserID(ctx), ImageStudioCreatePresetInput{
		Name:     truncateStudioRunes(turn.Prompt, 40),
		LocalKey: asset.LocalKey,
	})
	if err != nil {
		client.answerCallback(ctx, cb.ID, "保存预设失败", true)
		return
	}
	client.answerCallback(ctx, cb.ID, fmt.Sprintf("已存为预设：%s", preset.Name), false)
}

func backToSettingsKB() *tgInlineKeyboard {
	return &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}}}}
}

func tgPageBounds(total, page, size int) (start, end, totalPages int) {
	if size <= 0 {
		size = 8
	}
	totalPages = (total + size - 1) / size
	if totalPages < 1 {
		totalPages = 1
	}
	if page < 0 {
		page = 0
	}
	if page >= totalPages {
		page = totalPages - 1
	}
	start = page * size
	end = start + size
	if end > total {
		end = total
	}
	return start, end, totalPages
}

func tgPagerRowWithIndicator(prefix, suffix string, page, totalPages int, jumpTarget string) [][]tgInlineButton {
	if totalPages <= 1 {
		return nil
	}
	var row []tgInlineButton
	if page > 0 {
		row = append(row, tgInlineButton{Text: "◀️ 上一页", CallbackData: fmt.Sprintf("%s:%d%s", prefix, page-1, suffix)})
	}
	ind := tgInlineButton{Text: fmt.Sprintf("%d/%d", page+1, totalPages), CallbackData: "tg:nop"}
	if totalPages >= 3 && jumpTarget != "" {
		ind.Text = fmt.Sprintf("%d/%d ↩", page+1, totalPages)
		ind.CallbackData = fmt.Sprintf("tg:jp:%s:%d%s", jumpTarget, totalPages, suffix)
	}
	row = append(row, ind)
	if page < totalPages-1 {
		row = append(row, tgInlineButton{Text: "下一页 ▶️", CallbackData: fmt.Sprintf("%s:%d%s", prefix, page+1, suffix)})
	}
	return [][]tgInlineButton{row}
}

func tgIndexGridRows(buttons []tgInlineButton) [][]tgInlineButton {
	if len(buttons) == 0 {
		return nil
	}
	perRow := 3
	if len(buttons) == 4 {
		perRow = 2
	}
	var rows [][]tgInlineButton
	for i := 0; i < len(buttons); i += perRow {
		end := min(i+perRow, len(buttons))
		rows = append(rows, buttons[i:end])
	}
	return rows
}

func tgUTF16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func tgCopyPromptButton(turnID int64, prompt string) (tgInlineButton, bool) {
	trimmed := strings.TrimSpace(prompt)
	if trimmed == "" {
		return tgInlineButton{}, false
	}
	if tgUTF16Len(trimmed) <= telegramMaxCopyTextUTF16 {
		return tgInlineButton{Text: "📋 复制提示词", CopyText: &tgCopyTextButton{Text: trimmed}}, true
	}
	return tgInlineButton{Text: "📋 复制提示词", CallbackData: fmt.Sprintf("tg:cp:%d", turnID)}, true
}

func tgAppendCopyPromptButton(row []tgInlineButton, turnID int64, prompt string) []tgInlineButton {
	if btn, ok := tgCopyPromptButton(turnID, prompt); ok {
		row = append(row, btn)
	}
	return row
}

func tgTurnRetryKB(turnID int64, prompt string) *tgInlineKeyboard {
	row := tgAppendCopyPromptButton([]tgInlineButton{
		{Text: "🔄 重试", CallbackData: fmt.Sprintf("tg:r:%d", turnID)},
	}, turnID, prompt)
	return &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{row}}
}

// splitTGPreChunks HTML-escapes s and splits it into UTF-16-bounded pieces so
// neither HTML entities nor enclosing <pre> tags can ever be truncated.
func splitTGPreChunks(s string, maxUnits int) []string {
	var chunks []string
	var cur strings.Builder
	curUnits := 0
	for _, r := range s {
		esc := tgEsc(string(r))
		u := tgUTF16Len(esc)
		if curUnits > 0 && curUnits+u > maxUnits {
			chunks = append(chunks, cur.String())
			cur.Reset()
			curUnits = 0
		}
		cur.WriteString(esc)
		curUnits += u
	}
	if cur.Len() > 0 {
		chunks = append(chunks, cur.String())
	}
	return chunks
}

func tgSingleImageActionKB(turnID int64, assetIdx int, prompt string, isAdmin bool) *tgInlineKeyboard {
	row1 := []tgInlineButton{
		{Text: "📎 原图", CallbackData: fmt.Sprintf("tg:o:%d:%d", turnID, assetIdx)},
		{Text: "📌 设参考", CallbackData: fmt.Sprintf("tg:u:%d:%d", turnID, assetIdx)},
		{Text: "🎬 转视频", CallbackData: fmt.Sprintf("tg:v:%d:%d", turnID, assetIdx)},
	}
	row2 := tgAppendCopyPromptButton([]tgInlineButton{
		{Text: "🔄 重生成", CallbackData: fmt.Sprintf("tg:r:%d", turnID)},
	}, turnID, prompt)
	if isAdmin {
		row3 := []tgInlineButton{
			{Text: "⭐ 存预设", CallbackData: fmt.Sprintf("tg:sp:%d:%d", turnID, assetIdx)},
			{Text: "🗑️ 删除", CallbackData: fmt.Sprintf("tg:d:%d", turnID)},
		}
		return &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{row1, row2, row3}}
	}
	row2 = append(row2, tgInlineButton{Text: "🗑️ 删除", CallbackData: fmt.Sprintf("tg:d:%d", turnID)})
	return &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{row1, row2}}
}

func tgDivider(title string) string {
	return fmt.Sprintf("<b>════════ %s ════════</b>", tgEsc(title))
}

func formatTGShortTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(time.Local).Format("01-02 15:04")
}

func tgCleanInlineText(s string, maxRunes int) string {
	cleaned := strings.Join(strings.Fields(s), " ")
	if maxRunes <= 0 {
		return cleaned
	}
	return truncateStudioRunes(cleaned, maxRunes)
}

func tgSessionTitle(sess *ImageStudioSession) string {
	if sess == nil {
		return "会话"
	}
	if title := tgCleanInlineText(sess.Title, 80); title != "" {
		return title
	}
	return fmt.Sprintf("会话 #%d", sess.ID)
}

func tgSleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (s *TelegramMediaBotService) resolvePreviewPhotoPath(localKey, fullPath string, sizeBytes int64) string {
	if fullPath == "" {
		return ""
	}
	isWebP := strings.HasSuffix(strings.ToLower(fullPath), ".webp")
	if sizeBytes > 0 && sizeBytes <= telegramMaxPhotoBytes && !isWebP {
		return fullPath
	}
	if s.studioSvc != nil {
		for _, preset := range []string{"lg", "md"} {
			thumb, _ := s.studioSvc.ResolveAssetThumbnail(localKey, fullPath, preset)
			if thumb != "" && thumb != fullPath {
				if info, err := os.Stat(thumb); err == nil && info.Size() <= telegramMaxPhotoBytes {
					return thumb
				}
			}
		}
	}
	if !isWebP {
		if info, err := os.Stat(fullPath); err == nil && info.Size() <= telegramMaxPhotoBytes {
			return fullPath
		}
	}
	return ""
}

func (s *TelegramMediaBotService) replacePanelWithText(ctx context.Context, client *tgClient, chatID, msgID, replyTo int64, isMedia bool, text string, kb *tgInlineKeyboard) {
	if !isMedia && msgID > 0 {
		if err := client.editMessageText(ctx, chatID, msgID, text, kb); err == nil {
			return
		}
	}
	if _, err := client.sendMessage(ctx, chatID, replyTo, text, kb); err == nil && msgID > 0 {
		client.deleteMessage(ctx, chatID, msgID)
	}
}

func (s *TelegramMediaBotService) replacePanelWithPhotoBytes(ctx context.Context, client *tgClient, chatID, msgID, replyTo int64, isMedia bool, fileName string, data []byte, caption string, kb *tgInlineKeyboard) int64 {
	if isMedia && msgID > 0 {
		if m, err := client.editMessageMediaBytes(ctx, chatID, msgID, "photo", fileName, data, caption, nil, kb); err == nil {
			if m != nil && m.MessageID > 0 {
				return m.MessageID
			}
			return msgID
		}
	}
	client.sendChatAction(ctx, chatID, "upload_photo")
	m, err := client.sendMediaBytes(ctx, "sendPhoto", "photo", chatID, replyTo, fileName, data, caption, nil, kb)
	if err != nil {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, caption, kb)
		return 0
	}
	if msgID > 0 {
		client.deleteMessage(ctx, chatID, msgID)
	}
	if m != nil {
		return m.MessageID
	}
	return 0
}

func (s *TelegramMediaBotService) replacePanelWithMediaFile(ctx context.Context, client *tgClient, chatID, msgID, replyTo int64, isMedia bool, mediaType, filePath, caption string, kb *tgInlineKeyboard) (int64, error) {
	method, field, action := "sendPhoto", "photo", "upload_photo"
	var extraEdit map[string]any
	var extraSend map[string]string
	if mediaType == "video" {
		method, field, action = "sendVideo", "video", "upload_video"
		extraEdit = map[string]any{"supports_streaming": true}
		extraSend = map[string]string{"supports_streaming": "true"}
	}
	if isMedia && msgID > 0 {
		if m, err := client.editMessageMediaFile(ctx, chatID, msgID, mediaType, filePath, caption, extraEdit, kb); err == nil {
			if m != nil && m.MessageID > 0 {
				return m.MessageID, nil
			}
			return msgID, nil
		}
	}
	client.sendChatAction(ctx, chatID, action)
	m, err := client.sendFile(ctx, method, field, chatID, replyTo, filePath, caption, extraSend, kb)
	if err != nil {
		return 0, err
	}
	if msgID > 0 {
		client.deleteMessage(ctx, chatID, msgID)
	}
	if m != nil {
		return m.MessageID, nil
	}
	return 0, nil
}
