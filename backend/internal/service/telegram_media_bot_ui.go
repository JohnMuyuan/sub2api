package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	tgPageSize      = 8
	tgGalleryPerPg  = 5
)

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

	switch parts[1] {
	case "s":
		sub := "m"
		if len(parts) >= 3 {
			sub = parts[2]
		}
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		s.handleSettingsNav(ctx, client, cb, chatID, msgID, isAdmin, sub, page)

	case "set":
		if len(parts) < 4 {
			client.answerCallback(ctx, cb.ID, "", false)
			return
		}
		field := parts[2]
		val := strings.Join(parts[3:], ":")
		s.handleSettingsSet(ctx, client, cb, chatID, msgID, isAdmin, field, val)

	case "new":
		st := s.getChatState(ctx, chatID)
		st.ActiveSessionID = 0
		st.StagedRefs = nil
		s.saveChatState(ctx, chatID, st)
		client.answerCallback(ctx, cb.ID, "已开启新会话", false)
		text, kb := s.renderSettingsMain(ctx, chatID, isAdmin)
		_ = client.editMessageText(ctx, chatID, msgID, text, kb)

	case "clrref":
		st := s.getChatState(ctx, chatID)
		st.StagedRefs = nil
		st.PresetKeys = nil
		s.saveChatState(ctx, chatID, st)
		client.answerCallback(ctx, cb.ID, "已清空参考图", false)
		text, kb := s.renderSettingsMain(ctx, chatID, isAdmin)
		_ = client.editMessageText(ctx, chatID, msgID, text, kb)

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
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		text, kb := s.renderPresetsPanel(ctx, chatID, isAdmin, page)
		_ = client.editMessageText(ctx, chatID, msgID, text, kb)
		client.answerCallback(ctx, cb.ID, "", false)

	case "pt":
		if len(parts) < 3 {
			return
		}
		presetID, _ := strconv.ParseInt(parts[2], 10, 64)
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		s.handleTogglePresetCallback(ctx, client, cb, chatID, msgID, isAdmin, presetID, page)

	case "pd":
		if len(parts) < 3 {
			return
		}
		presetID, _ := strconv.ParseInt(parts[2], 10, 64)
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		if !isAdmin {
			client.answerCallback(ctx, cb.ID, "仅管理员可删除预设", true)
			return
		}
		if err := s.studioSvc.DeletePreset(ctx, presetID); err != nil {
			client.answerCallback(ctx, cb.ID, "删除失败", true)
			return
		}
		client.answerCallback(ctx, cb.ID, "预设已删除", false)
		text, kb := s.renderPresetsPanel(ctx, chatID, isAdmin, page)
		_ = client.editMessageText(ctx, chatID, msgID, text, kb)

	case "ss":
		page := 0
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		text, kb := s.renderSessionsPanel(ctx, chatID, chatType, isAdmin, page)
		_ = client.editMessageText(ctx, chatID, msgID, text, kb)
		client.answerCallback(ctx, cb.ID, "", false)

	case "su":
		if len(parts) < 3 {
			return
		}
		sid, _ := strconv.ParseInt(parts[2], 10, 64)
		st := s.getChatState(ctx, chatID)
		if !s.canAccessSession(st, chatType, isAdmin, sid) {
			client.answerCallback(ctx, cb.ID, "无权访问该会话", true)
			return
		}
		detail, err := s.studioSvc.GetSessionDetail(ctx, sid)
		if err != nil || detail == nil || detail.Session == nil {
			client.answerCallback(ctx, cb.ID, "会话不存在", true)
			return
		}
		s.trackSession(st, detail.Session.ID)
		st.MediaType = normalizeStudioMediaType(detail.Session.MediaType)
		if detail.Session.Duration > 0 {
			st.VideoDuration = detail.Session.Duration
		}
		if detail.Session.AspectRatio != "" {
			st.AspectRatio = detail.Session.AspectRatio
		}
		if detail.Session.ImageSize != "" {
			st.ImageSize = detail.Session.ImageSize
		}
		st.MultiTurn = detail.Session.MultiTurn
		if detail.Session.Model != "" {
			if isAdmin || len(cfg.AllowedModels) == 0 || slices.Contains(cfg.AllowedModels, detail.Session.Model) {
				st.Model = detail.Session.Model
				st.CustomModel = ""
			}
		}
		s.saveChatState(ctx, chatID, st)
		client.answerCallback(ctx, cb.ID, "已切换会话", false)
		text, kb := s.renderSettingsMain(ctx, chatID, isAdmin)
		_ = client.editMessageText(ctx, chatID, msgID, text, kb)

	case "sd":
		if len(parts) < 3 {
			return
		}
		sid, _ := strconv.ParseInt(parts[2], 10, 64)
		page := 0
		if len(parts) >= 4 {
			page, _ = strconv.Atoi(parts[3])
		}
		st := s.getChatState(ctx, chatID)
		if !s.canAccessSession(st, chatType, isAdmin, sid) {
			client.answerCallback(ctx, cb.ID, "无权删除该会话", true)
			return
		}
		if err := s.studioSvc.DeleteSession(ctx, sid); err != nil {
			client.answerCallback(ctx, cb.ID, "删除失败", true)
			return
		}
		if st.ActiveSessionID == sid {
			st.ActiveSessionID = 0
		}
		st.SessionIDs = removeInt64(st.SessionIDs, sid)
		s.saveChatState(ctx, chatID, st)
		client.answerCallback(ctx, cb.ID, "会话已删除", false)
		text, kb := s.renderSessionsPanel(ctx, chatID, chatType, isAdmin, page)
		_ = client.editMessageText(ctx, chatID, msgID, text, kb)

	case "g":
		page := 0
		if len(parts) >= 3 {
			page, _ = strconv.Atoi(parts[2])
		}
		text, kb := s.renderGalleryPanel(ctx, chatID, chatType, isAdmin, page)
		_ = client.editMessageText(ctx, chatID, msgID, text, kb)
		client.answerCallback(ctx, cb.ID, "", false)

	case "gp":
		if len(parts) < 4 {
			return
		}
		turnID, _ := strconv.ParseInt(parts[2], 10, 64)
		idx, _ := strconv.Atoi(parts[3])
		s.handleGalleryPreviewCallback(ctx, client, cb, chatID, chatType, msgID, isAdmin, turnID, idx)

	default:
		client.answerCallback(ctx, cb.ID, "", false)
	}
}

func (s *TelegramMediaBotService) handleSettingsNav(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID, msgID int64, isAdmin bool, sub string, page int) {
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
	_ = client.editMessageText(ctx, chatID, msgID, text, kb)
	client.answerCallback(ctx, cb.ID, "", false)
}

func (s *TelegramMediaBotService) handleSettingsSet(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID, msgID int64, isAdmin bool, field, val string) {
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
	_ = client.editMessageText(ctx, chatID, msgID, text, kb)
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
	fmt.Fprintf(&b, "当前会话：<code>%s</code>\n", sessLabel)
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
	rows = append(rows, []tgInlineButton{
		{Text: fmt.Sprintf("⭐ 预设(%d)", len(st.PresetKeys)), CallbackData: "tg:pr:0"},
		{Text: "📂 会话", CallbackData: "tg:ss:0"},
		{Text: "🖼️ 画廊", CallbackData: "tg:g:0"},
	})
	rows = append(rows, []tgInlineButton{
		{Text: "🆕 新会话", CallbackData: "tg:new"},
		{Text: "🗑️ 清参考图", CallbackData: "tg:clrref"},
	})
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
	var rows [][]tgInlineButton
	for _, g := range groups[start:end] {
		selected := st.GroupID != nil && *st.GroupID == g.ID && st.RouteMode == imageStudioRouteGroup
		label := fmt.Sprintf("%s%s (%s)", tgCheck(selected), g.Name, g.Platform)
		rows = append(rows, []tgInlineButton{{Text: truncateStudioRunes(label, 48), CallbackData: fmt.Sprintf("tg:set:grp:%d", g.ID)}})
	}
	rows = append(rows, tgPagerRow("tg:s:grp", page, totalPages)...)
	rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
	return fmt.Sprintf("<b>📦 选择目标分组</b>（%d/%d）", page+1, totalPages), &tgInlineKeyboard{InlineKeyboard: rows}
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
	var rows [][]tgInlineButton
	for _, a := range accounts[start:end] {
		selected := st.AccountID != nil && *st.AccountID == a.ID && st.RouteMode == imageStudioRouteAccount
		label := fmt.Sprintf("%s%s (%s)", tgCheck(selected), a.Name, a.Platform)
		rows = append(rows, []tgInlineButton{{Text: truncateStudioRunes(label, 48), CallbackData: fmt.Sprintf("tg:set:acc:%d", a.ID)}})
	}
	rows = append(rows, tgPagerRow("tg:s:acc", page, totalPages)...)
	rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
	return fmt.Sprintf("<b>🔑 选择指定账号</b>（%d/%d）", page+1, totalPages), &tgInlineKeyboard{InlineKeyboard: rows}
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
		for i := start; i < end; i++ {
			m := models[i]
			rows = append(rows, []tgInlineButton{{Text: tgCheck(cur == m) + m, CallbackData: fmt.Sprintf("tg:set:mdl:%d", i)}})
		}
		rows = append(rows, tgPagerRow("tg:s:mdl", page, totalPages)...)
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

func (s *TelegramMediaBotService) renderPresetsPanel(ctx context.Context, chatID int64, isAdmin bool, page int) (string, *tgInlineKeyboard) {
	cfg := s.currentConfig()
	if !isAdmin && !cfg.AllowUserPresets {
		return "🔒 管理员未对非管理员开放预设参考图。", backToSettingsKB()
	}
	presets, err := s.studioSvc.ListPresets(ctx)
	if err != nil {
		return "❌ 加载预设失败：" + tgEsc(err.Error()), backToSettingsKB()
	}
	if len(presets) == 0 {
		hint := "暂无预设参考图。"
		if isAdmin {
			hint += "\n管理员可回复任意图片发送 <code>/savepreset 名称</code> 添加。"
		}
		return hint, backToSettingsKB()
	}
	st := s.getChatState(ctx, chatID)
	start, end, totalPages := tgPageBounds(len(presets), page, tgPageSize)
	var rows [][]tgInlineButton
	for _, p := range presets[start:end] {
		sel := slices.Contains(st.PresetKeys, p.LocalKey)
		row := []tgInlineButton{{Text: tgCheck(sel) + truncateStudioRunes(p.Name, 36), CallbackData: fmt.Sprintf("tg:pt:%d:%d", p.ID, page)}}
		if isAdmin {
			row = append(row, tgInlineButton{Text: "🗑️", CallbackData: fmt.Sprintf("tg:pd:%d:%d", p.ID, page)})
		}
		rows = append(rows, row)
	}
	rows = append(rows, tgPagerRow("tg:pr", page, totalPages)...)
	rows = append(rows, []tgInlineButton{
		{Text: "🗑️ 清空已选", CallbackData: "tg:clrref"},
		{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"},
	})
	return fmt.Sprintf("<b>⭐ 预设参考图</b>（已选 %d 张 · %d/%d）", len(st.PresetKeys), page+1, totalPages), &tgInlineKeyboard{InlineKeyboard: rows}
}

func (s *TelegramMediaBotService) handleTogglePresetCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID, msgID int64, isAdmin bool, presetID int64, page int) {
	if !isAdmin && !s.currentConfig().AllowUserPresets {
		client.answerCallback(ctx, cb.ID, "未开放预设", true)
		return
	}
	presets, err := s.studioSvc.ListPresets(ctx)
	if err != nil {
		client.answerCallback(ctx, cb.ID, "加载失败", true)
		return
	}
	var target *ImageStudioPreset
	for _, p := range presets {
		if p.ID == presetID {
			target = p
			break
		}
	}
	if target == nil {
		client.answerCallback(ctx, cb.ID, "预设不存在", true)
		return
	}
	st := s.getChatState(ctx, chatID)
	if slices.Contains(st.PresetKeys, target.LocalKey) {
		st.PresetKeys = slices.DeleteFunc(st.PresetKeys, func(k string) bool { return k == target.LocalKey })
		client.answerCallback(ctx, cb.ID, "已取消选用", false)
	} else {
		if len(st.PresetKeys)+len(st.StagedRefs) >= imageStudioMaxRefs {
			client.answerCallback(ctx, cb.ID, fmt.Sprintf("最多附带 %d 张参考图", imageStudioMaxRefs), true)
			return
		}
		st.PresetKeys = append(st.PresetKeys, target.LocalKey)
		client.answerCallback(ctx, cb.ID, "已选用预设", false)
	}
	s.saveChatState(ctx, chatID, st)
	text, kb := s.renderPresetsPanel(ctx, chatID, isAdmin, page)
	_ = client.editMessageText(ctx, chatID, msgID, text, kb)
}

func (s *TelegramMediaBotService) renderSessionsPanel(ctx context.Context, chatID int64, chatType string, isAdmin bool, page int) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	var list []*ImageStudioSession
	if isAdmin && chatType == "private" {
		if all, err := s.studioSvc.ListSessions(ctx, "", 50); err == nil {
			list = all
		}
	} else {
		for _, sid := range st.SessionIDs {
			if detail, err := s.studioSvc.GetSessionDetail(ctx, sid); err == nil && detail != nil && detail.Session != nil {
				list = append(list, detail.Session)
			}
		}
	}
	if len(list) == 0 {
		return "暂无历史会话，直接发送提示词即可开始。", backToSettingsKB()
	}
	start, end, totalPages := tgPageBounds(len(list), page, tgPageSize)
	var rows [][]tgInlineButton
	for _, sess := range list[start:end] {
		title := sess.Title
		if title == "" {
			title = fmt.Sprintf("会话 #%d", sess.ID)
		}
		icon := "🖼️"
		if sess.MediaType == imageStudioMediaVideo {
			icon = "🎬"
		}
		label := fmt.Sprintf("%s%s %s (%d)", tgCheck(st.ActiveSessionID == sess.ID), icon, title, sess.TurnCount)
		rows = append(rows, []tgInlineButton{
			{Text: truncateStudioRunes(label, 38), CallbackData: fmt.Sprintf("tg:su:%d", sess.ID)},
			{Text: "🗑️", CallbackData: fmt.Sprintf("tg:sd:%d:%d", sess.ID, page)},
		})
	}
	rows = append(rows, tgPagerRow("tg:ss", page, totalPages)...)
	rows = append(rows, []tgInlineButton{
		{Text: "🆕 新会话", CallbackData: "tg:new"},
		{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"},
	})
	return fmt.Sprintf("<b>📂 历史会话</b>（%d/%d）", page+1, totalPages), &tgInlineKeyboard{InlineKeyboard: rows}
}

func (s *TelegramMediaBotService) sendGalleryPage(ctx context.Context, client *tgClient, chatID, replyTo int64, chatType string, isAdmin bool, page int) {
	text, kb := s.renderGalleryPanel(ctx, chatID, chatType, isAdmin, page)
	_, _ = client.sendMessage(ctx, chatID, replyTo, text, kb)
}

func (s *TelegramMediaBotService) renderGalleryPanel(ctx context.Context, chatID int64, chatType string, isAdmin bool, page int) (string, *tgInlineKeyboard) {
	st := s.getChatState(ctx, chatID)
	all, _, err := s.studioSvc.ListGallery(ctx, "", 1, 100)
	if err != nil {
		return "❌ 加载画廊失败：" + tgEsc(err.Error()), backToSettingsKB()
	}
	filtered := make([]ImageStudioGalleryItem, 0, len(all))
	for _, it := range all {
		if s.canAccessSession(st, chatType, isAdmin, it.SessionID) {
			filtered = append(filtered, it)
		}
	}
	if len(filtered) == 0 {
		return "暂无历史媒体记录。", backToSettingsKB()
	}
	start, end, totalPages := tgPageBounds(len(filtered), page, tgGalleryPerPg)
	var b strings.Builder
	fmt.Fprintf(&b, "<b>🖼️ 媒体画廊</b>（%d/%d，共 %d 条）\n\n", page+1, totalPages, len(filtered))
	var rows [][]tgInlineButton
	for i, it := range filtered[start:end] {
		num := start + i + 1
		icon := "🖼️"
		if it.MediaType == imageStudioMediaVideo || isStudioVideoMime(it.Asset.MimeType) {
			icon = "🎬"
		}
		fmt.Fprintf(&b, "%d. %s <code>%s</code> — %s\n", num, icon, tgEsc(it.Model), tgEsc(truncateStudioRunes(it.Prompt, 36)))
		rows = append(rows, []tgInlineButton{
			{Text: fmt.Sprintf("查看 #%d", num), CallbackData: fmt.Sprintf("tg:gp:%d:0", it.TurnID)},
		})
	}
	rows = append(rows, tgPagerRow("tg:g", page, totalPages)...)
	rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
	return b.String(), &tgInlineKeyboard{InlineKeyboard: rows}
}

func (s *TelegramMediaBotService) handleGalleryPreviewCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isAdmin bool, turnID int64, _ int) {
	turn, err := s.studioSvc.GetTurn(ctx, turnID)
	if err != nil || turn == nil {
		client.answerCallback(ctx, cb.ID, "记录不存在", true)
		return
	}
	if !s.canAccessSession(s.getChatState(ctx, chatID), chatType, isAdmin, turn.SessionID) {
		client.answerCallback(ctx, cb.ID, "无权查看", true)
		return
	}
	client.answerCallback(ctx, cb.ID, "正在发送…", false)
	go s.deliverTurnOutputs(ctx, client, chatID, msgID, turn, tgDeliveryPreview, isAdmin)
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
	if _, err := s.studioSvc.CancelTurn(ctx, turnID); err != nil {
		client.answerCallback(ctx, cb.ID, "取消失败", true)
		return
	}
	client.answerCallback(ctx, cb.ID, "已取消", false)
	_ = client.editMessageText(ctx, chatID, msgID, "🛑 已取消生成。", nil)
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

func tgPagerRow(prefix string, page, totalPages int) [][]tgInlineButton {
	if totalPages <= 1 {
		return nil
	}
	var row []tgInlineButton
	if page > 0 {
		row = append(row, tgInlineButton{Text: "◀️ 上一页", CallbackData: fmt.Sprintf("%s:%d", prefix, page-1)})
	}
	if page < totalPages-1 {
		row = append(row, tgInlineButton{Text: "下一页 ▶️", CallbackData: fmt.Sprintf("%s:%d", prefix, page+1)})
	}
	if len(row) == 0 {
		return nil
	}
	return [][]tgInlineButton{row}
}
