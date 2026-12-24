package service

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

const tgGalleryMaxFetchPages = 3

// ==================== Sessions & History Replay ====================

func (s *TelegramMediaBotService) loadAccessibleSessions(ctx context.Context, chatID int64, chatType string, isAdmin bool) ([]*ImageStudioSession, *tgChatState) {
	st := s.getChatState(ctx, chatID)
	if s.studioSvc == nil {
		return nil, st
	}
	if isAdmin && chatType == "private" {
		all, err := s.studioSvc.ListSessions(ctx, "", tgMaxListSessions)
		if err == nil {
			return all, st
		}
		return nil, st
	}
	list := make([]*ImageStudioSession, 0, len(st.SessionIDs))
	for _, sid := range st.SessionIDs {
		if detail, err := s.studioSvc.GetSessionDetail(ctx, sid); err == nil && detail != nil && detail.Session != nil {
			list = append(list, detail.Session)
		}
	}
	return list, st
}

func (s *TelegramMediaBotService) renderSessionsMeta(list []*ImageStudioSession, activeID int64, page int, delMode bool) (caption string, kb *tgInlineKeyboard, slice []*ImageStudioSession, clampedPage int) {
	if len(list) == 0 {
		return "暂无历史会话，直接发送提示词即可开始。", backToSettingsKB(), nil, 0
	}
	start, end, totalPages := tgPageBounds(len(list), page, tgGridPageSize)
	clampedPage = start / tgGridPageSize
	slice = list[start:end]

	var b strings.Builder
	fmt.Fprintf(&b, "<b>📂 历史会话</b>（%d/%d · 共 %d 个）\n", clampedPage+1, totalPages, len(list))
	if delMode {
		b.WriteString("⚠️ <b>删除模式</b>：点击下方编号将永久删除对应会话。\n\n")
	} else {
		b.WriteString("点击下方编号进入会话并同步历史记录：\n\n")
	}

	idxButtons := make([]tgInlineButton, 0, len(slice))
	for i, sess := range slice {
		slot := i + 1
		title := tgCleanInlineText(tgSessionTitle(sess), 32)
		icon := "🖼️"
		if sess.MediaType == imageStudioMediaVideo {
			icon = "🎬"
		}
		activeMark := tgCheck(activeID == sess.ID)
		meta := fmt.Sprintf("%d轮", sess.TurnCount)
		if ts := formatTGShortTime(sess.UpdatedAt); ts != "" {
			meta += " · " + ts
		}
		fmt.Fprintf(&b, "<b>[%d]</b> %s%s %s\n      <i>%s</i>\n", slot, activeMark, icon, tgEsc(title), tgEsc(meta))
		if delMode {
			idxButtons = append(idxButtons, tgInlineButton{
				Text:         fmt.Sprintf("🗑️ %d", slot),
				CallbackData: fmt.Sprintf("tg:sd:%d:%d", sess.ID, clampedPage),
			})
		} else {
			idxButtons = append(idxButtons, tgInlineButton{
				Text:         fmt.Sprintf("%s%s %d", activeMark, icon, slot),
				CallbackData: fmt.Sprintf("tg:su:%d", sess.ID),
			})
		}
	}

	rows := tgIndexGridRows(idxButtons)
	suffix := ""
	if delMode {
		suffix = ":d"
	}
	rows = append(rows, tgPagerRowWithIndicator("tg:ss", suffix, clampedPage, totalPages, "ss")...)
	if delMode {
		rows = append(rows, []tgInlineButton{
			{Text: "✅ 退出删除", CallbackData: fmt.Sprintf("tg:ss:%d::c", clampedPage)},
			{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"},
		})
	} else {
		rows = append(rows, []tgInlineButton{
			{Text: "🆕 新会话", CallbackData: "tg:new"},
			{Text: "🗑️ 管理删除", CallbackData: fmt.Sprintf("tg:ss:%d:d:c", clampedPage)},
			{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"},
		})
	}
	return b.String(), &tgInlineKeyboard{InlineKeyboard: rows}, slice, clampedPage
}

func (s *TelegramMediaBotService) refreshSessionsMeta(ctx context.Context, client *tgClient, chatID, msgID int64, isMedia bool, chatType string, isAdmin bool, page int, delMode bool) {
	list, st := s.loadAccessibleSessions(ctx, chatID, chatType, isAdmin)
	caption, kb, _, _ := s.renderSessionsMeta(list, st.ActiveSessionID, page, delMode)
	if len(list) == 0 {
		s.replacePanelWithText(ctx, client, chatID, msgID, 0, isMedia, caption, kb)
		return
	}
	if isMedia && msgID > 0 {
		if err := client.editMessageCaption(ctx, chatID, msgID, caption, kb); err == nil {
			return
		}
	}
	s.showSessionsPanel(ctx, client, chatID, msgID, 0, isMedia, chatType, isAdmin, page, delMode)
}

func (s *TelegramMediaBotService) showSessionsPanel(ctx context.Context, client *tgClient, chatID, msgID, replyTo int64, isMedia bool, chatType string, isAdmin bool, page int, delMode bool) {
	list, st := s.loadAccessibleSessions(ctx, chatID, chatType, isAdmin)
	caption, kb, slice, _ := s.renderSessionsMeta(list, st.ActiveSessionID, page, delMode)
	if len(slice) == 0 {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, caption, kb)
		return
	}

	tiles := make([]tgCollageTile, 0, len(slice))
	hasCover := false
	for i, sess := range slice {
		tile := tgCollageTile{Label: fmt.Sprintf("%d", i+1)}
		if sess.CoverAsset != nil && sess.CoverAsset.LocalKey != "" && s.studioSvc != nil {
			if sess.MediaType == imageStudioMediaVideo || isStudioVideoMime(sess.CoverAsset.MimeType) {
				tile.IsVideo = true
				tile.Duration = sess.Duration
				hasCover = true
			} else if fp, _, _, err := s.studioSvc.ReadLocalAsset(sess.CoverAsset.LocalKey); err == nil {
				thumb, _ := s.studioSvc.ResolveAssetThumbnail(sess.CoverAsset.LocalKey, fp, "md")
				tile.ImagePath = thumb
				hasCover = true
			}
		} else if sess.MediaType == imageStudioMediaVideo && sess.TurnCount > 0 {
			tile.IsVideo = true
			tile.Duration = sess.Duration
			hasCover = true
		}
		tiles = append(tiles, tile)
	}
	if hasCover {
		if data, err := renderTGCollage(tiles); err == nil {
			s.replacePanelWithPhotoBytes(ctx, client, chatID, msgID, replyTo, isMedia, "sessions.jpg", data, caption, kb)
			return
		}
	}
	s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, caption, kb)
}

func (s *TelegramMediaBotService) startNewSession(ctx context.Context, client *tgClient, chatID, replyTo, oldMsgID int64, oldIsMedia bool) {
	st := s.getChatState(ctx, chatID)
	st.ActiveSessionID = 0
	st.StagedRefs = nil
	s.saveChatState(ctx, chatID, st)

	var b strings.Builder
	b.WriteString(tgDivider("新建会话") + "\n")
	b.WriteString("已开启新会话，已清空上下文与暂存参考图，直接发送提示词即可开始。")
	if len(st.PresetKeys) > 0 {
		fmt.Fprintf(&b, "\n当前仍保留已选预设 <b>%d</b> 张。", len(st.PresetKeys))
	}
	kb := &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{
		{{Text: "⚙️ 参数设置", CallbackData: "tg:s:m"}, {Text: "📂 历史会话", CallbackData: "tg:ss:0"}},
	}}
	_, _ = client.sendMessage(ctx, chatID, replyTo, b.String(), kb)
	if oldIsMedia && oldMsgID > 0 {
		client.deleteMessage(ctx, chatID, oldMsgID)
	}
}

func (s *TelegramMediaBotService) handleSwitchSessionCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isAdmin bool, sid int64, keepPanel bool) {
	cfg := s.currentConfig()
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

	if !keepPanel && msgID > 0 {
		client.deleteMessage(ctx, chatID, msgID)
	}
	if !s.launchSessionReplay(ctx, client, chatID, detail.Session.ID, 0, isAdmin) {
		client.answerCallback(ctx, cb.ID, "已切换会话，正在同步历史记录…", false)
		return
	}
	client.answerCallback(ctx, cb.ID, "已进入会话，正在同步历史记录…", false)
}

func (s *TelegramMediaBotService) handleLoadHistoryCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, isAdmin bool, sid int64, offset int) {
	st := s.getChatState(ctx, chatID)
	if !s.canAccessSession(st, chatType, isAdmin, sid) {
		client.answerCallback(ctx, cb.ID, "无权访问该会话", true)
		return
	}
	if !s.launchSessionReplay(ctx, client, chatID, sid, offset, isAdmin) {
		client.answerCallback(ctx, cb.ID, "正在同步历史记录，请稍候…", false)
		return
	}
	client.answerCallback(ctx, cb.ID, "正在加载历史记录…", false)
}

func (s *TelegramMediaBotService) handleDeleteSessionCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isMedia, isAdmin bool, sid int64, page int) {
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
	s.showSessionsPanel(ctx, client, chatID, msgID, 0, isMedia, chatType, isAdmin, page, true)
}

func (s *TelegramMediaBotService) launchSessionReplay(ctx context.Context, client *tgClient, chatID, sid int64, offset int, isAdmin bool) bool {
	if !s.tryBeginReplay(chatID) {
		return false
	}
	go func() {
		defer s.endReplay(chatID)
		rCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		s.replaySessionHistory(rCtx, client, chatID, sid, offset, isAdmin)
	}()
	return true
}

func (s *TelegramMediaBotService) replaySessionHistory(ctx context.Context, client *tgClient, chatID, sid int64, offset int, isAdmin bool) {
	if s.studioSvc == nil {
		return
	}
	detail, err := s.studioSvc.GetSessionDetail(ctx, sid)
	if err != nil || detail == nil || detail.Session == nil {
		_, _ = client.sendMessage(ctx, chatID, 0, "❌ 会话不存在或读取失败。", nil)
		return
	}
	sess := detail.Session
	title := tgSessionTitle(sess)
	turns := slices.Clone(detail.Turns)
	slices.SortFunc(turns, func(a, b *ImageStudioTurn) int {
		return cmp.Compare(a.ID, b.ID)
	})
	total := len(turns)

	modeLabel := "🖼️ 图片"
	if sess.MediaType == imageStudioMediaVideo {
		modeLabel = "🎬 视频"
	}
	modelLabel := sess.LastModel
	if modelLabel == "" {
		modelLabel = sess.Model
	}
	if modelLabel == "" {
		modelLabel = "默认"
	}

	if total == 0 {
		var b strings.Builder
		b.WriteString(tgDivider("历史记录") + "\n")
		fmt.Fprintf(&b, "📂 <b>%s</b>（#%d）\n", tgEsc(title), sess.ID)
		b.WriteString("该会话暂无历史记录，直接发送提示词即可开始。")
		_, _ = client.sendMessage(ctx, chatID, 0, b.String(), &tgInlineKeyboard{
			InlineKeyboard: [][]tgInlineButton{
				{{Text: "📂 切换会话", CallbackData: "tg:ss:0"}, {Text: "⚙️ 参数设置", CallbackData: "tg:s:m"}},
			},
		})
		return
	}

	if offset < 0 {
		offset = 0
	}
	end := total - offset
	if end <= 0 {
		_, _ = client.sendMessage(ctx, chatID, 0, "已经显示该会话的全部历史记录了。", nil)
		return
	}
	start := max(0, end-tgHistoryPageSize)
	batch := turns[start:end]

	var hdr strings.Builder
	if offset == 0 {
		hdr.WriteString(tgDivider("历史记录") + "\n")
	} else {
		hdr.WriteString(tgDivider("更早历史记录") + "\n")
	}
	fmt.Fprintf(&hdr, "📂 <b>%s</b>（#%d）\n", tgEsc(title), sess.ID)
	fmt.Fprintf(&hdr, "%s · <code>%s</code> · 共 <b>%d</b> 轮（显示第 %d–%d 轮）", modeLabel, tgEsc(modelLabel), total, start+1, end)
	var hdrKB *tgInlineKeyboard
	if start > 0 {
		nextCount := min(tgHistoryPageSize, start)
		hdrKB = &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{
			{{Text: fmt.Sprintf("⬆️ 加载更早 %d 轮", nextCount), CallbackData: fmt.Sprintf("tg:sh:%d:%d", sess.ID, offset+len(batch))}},
		}}
	}
	_, _ = client.sendMessage(ctx, chatID, 0, hdr.String(), hdrKB)

	for i, turn := range batch {
		if !tgSleep(ctx, s.replayDelay) {
			return
		}
		s.sendHistoryTurn(ctx, client, chatID, turn, start+i+1, isAdmin)
	}

	if !tgSleep(ctx, s.replayDelay) {
		return
	}
	var ftr strings.Builder
	if offset == 0 {
		ftr.WriteString(tgDivider("以上为历史记录") + "\n")
		fmt.Fprintf(&ftr, "当前会话：<b>%s</b> · 直接发消息即可继续对话", tgEsc(title))
	} else {
		ftr.WriteString(tgDivider("以上为更早记录") + "\n")
		if start == 0 {
			fmt.Fprintf(&ftr, "已到达 <b>%s</b> 的最早一条记录。", tgEsc(title))
		} else {
			fmt.Fprintf(&ftr, "会话 <b>%s</b> 还有 <b>%d</b> 轮更早记录。", tgEsc(title), start)
		}
	}
	st := s.getChatState(ctx, chatID)
	refCount := len(st.StagedRefs) + len(st.PresetKeys)
	ftrRows := [][]tgInlineButton{
		{
			{Text: "📂 切换会话", CallbackData: "tg:ss:0"},
			{Text: "⚙️ 参数设置", CallbackData: "tg:s:m"},
			{Text: "🆕 新会话", CallbackData: "tg:new"},
		},
	}
	if offset > 0 && start > 0 {
		nextCount := min(tgHistoryPageSize, start)
		ftrRows = append([][]tgInlineButton{
			{{Text: fmt.Sprintf("⬆️ 继续加载更早 %d 轮", nextCount), CallbackData: fmt.Sprintf("tg:sh:%d:%d", sess.ID, offset+len(batch))}},
		}, ftrRows...)
	} else if refCount > 0 {
		ftrRows = append(ftrRows, []tgInlineButton{
			{Text: fmt.Sprintf("📎 当前参考图(%d)", refCount), CallbackData: "tg:rf:0"},
		})
	}
	_, _ = client.sendMessage(ctx, chatID, 0, ftr.String(), &tgInlineKeyboard{InlineKeyboard: ftrRows})
}

func (s *TelegramMediaBotService) sendHistoryTurn(ctx context.Context, client *tgClient, chatID int64, turn *ImageStudioTurn, turnNum int, isAdmin bool) {
	if turn == nil {
		return
	}
	timeStr := formatTGShortTime(turn.CreatedAt)
	meta := fmt.Sprintf("<code>%s</code> · <code>%s</code>", tgEsc(turn.Model), tgEsc(formatTGSpec(turn)))
	if timeStr != "" {
		meta = "🕒 " + tgEsc(timeStr) + " · " + meta
	}
	prompt := strings.TrimSpace(turn.Prompt)

	// Send input reference images first when available.
	if len(turn.ReferenceAssets) > 0 {
		refEntries := make([]tgMediaGroupItem, 0, len(turn.ReferenceAssets))
		refKeys := make([]string, 0, len(turn.ReferenceAssets))
		for _, r := range turn.ReferenceAssets {
			if r.LocalKey == "" || isStudioVideoMime(r.MimeType) {
				continue
			}
			fp, _, sz, err := s.studioSvc.ReadLocalAsset(r.LocalKey)
			if err != nil {
				continue
			}
			if preview := s.resolvePreviewPhotoPath(r.LocalKey, fp, sz); preview != "" {
				refEntries = append(refEntries, tgMediaGroupItem{Type: "photo", FilePath: preview})
				refKeys = append(refKeys, r.LocalKey)
			}
		}
		if len(refEntries) > 0 {
			refEntries[0].Caption = fmt.Sprintf("📎 <b>#%d 参考图</b>（%d 张）", turnNum, len(refEntries))
			if msgs, err := client.sendMediaGroupItems(ctx, chatID, 0, refEntries); err == nil {
				for i, m := range msgs {
					if i < len(refKeys) {
						s.recordMsgAssets(chatID, m.MessageID, []string{refKeys[i]})
					}
				}
			}
			if !tgSleep(ctx, s.replayDelay) {
				return
			}
		}
	}

	if turn.Status == imageStudioStatusRunning {
		text := fmt.Sprintf("⏳ <b>#%d 生成中…</b> · %s\n<blockquote expandable>%s</blockquote>", turnNum, meta, tgEsc(truncateStudioRunes(prompt, 3200)))
		row := tgAppendCopyPromptButton([]tgInlineButton{{Text: "❌ 取消生成", CallbackData: fmt.Sprintf("tg:c:%d", turn.ID)}}, turn.ID, prompt)
		_, _ = client.sendMessage(ctx, chatID, 0, text, &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{row}})
		return
	}
	if turn.Status != imageStudioStatusSucceeded {
		kb := tgTurnRetryKB(turn.ID, prompt)
		if isStudioTurnCancelled(turn) {
			text := fmt.Sprintf("🛑 <b>#%d 已取消</b> · %s\n<blockquote expandable>%s</blockquote>", turnNum, meta, tgEsc(truncateStudioRunes(prompt, 3200)))
			_, _ = client.sendMessage(ctx, chatID, 0, text, kb)
			return
		}
		errMsg := strings.TrimSpace(turn.ErrorMessage)
		if errMsg == "" {
			errMsg = "生成失败"
		}
		text := fmt.Sprintf("❌ <b>#%d 生成失败</b> · %s\n<blockquote expandable>%s</blockquote>\n原因：%s", turnNum, meta, tgEsc(truncateStudioRunes(prompt, 2800)), tgEsc(truncateStudioRunes(errMsg, 400)))
		_, _ = client.sendMessage(ctx, chatID, 0, text, kb)
		return
	}
	if len(turn.OutputAssets) == 0 {
		text := fmt.Sprintf("⚠️ <b>#%d 无输出文件</b> · %s\n<blockquote expandable>%s</blockquote>", turnNum, meta, tgEsc(truncateStudioRunes(prompt, 3200)))
		_, _ = client.sendMessage(ctx, chatID, 0, text, tgTurnRetryKB(turn.ID, prompt))
		return
	}

	// Send long prompts as their own message so caption limits never truncate them.
	longPrompt := len([]rune(prompt)) > 320
	if longPrompt {
		pText := fmt.Sprintf("💬 <b>#%d 提示词</b> · %s\n<blockquote expandable>%s</blockquote>", turnNum, meta, tgEsc(truncateStudioRunes(prompt, 3600)))
		var pKB *tgInlineKeyboard
		if btn, ok := tgCopyPromptButton(turn.ID, prompt); ok {
			pKB = &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{{btn}}}
		}
		_, _ = client.sendMessage(ctx, chatID, 0, pText, pKB)
		if !tgSleep(ctx, s.replayDelay) {
			return
		}
	}

	buildCaption := func(icon string) string {
		if longPrompt || prompt == "" {
			return fmt.Sprintf("%s <b>#%d</b> · %s", icon, turnNum, meta)
		}
		return fmt.Sprintf("%s <b>#%d</b> · %s\n<blockquote expandable>%s</blockquote>", icon, turnNum, meta, tgEsc(prompt))
	}

	if turn.MediaType == imageStudioMediaVideo || isStudioVideoMime(turn.OutputAssets[0].MimeType) {
		asset := turn.OutputAssets[0]
		vidRow := tgAppendCopyPromptButton([]tgInlineButton{
			{Text: "🔄 重新生成", CallbackData: fmt.Sprintf("tg:r:%d", turn.ID)},
		}, turn.ID, prompt)
		vidRow = append(vidRow, tgInlineButton{Text: "🗑️ 删除", CallbackData: fmt.Sprintf("tg:d:%d", turn.ID)})
		kb := &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{vidRow}}
		fp, _, sz, err := s.studioSvc.ReadLocalAsset(asset.LocalKey)
		if err == nil && sz <= telegramMaxUploadBytes {
			if sent, sErr := client.sendFile(ctx, "sendVideo", "video", chatID, 0, fp, buildCaption("🎬"), map[string]string{"supports_streaming": "true"}, kb); sErr == nil {
				if sent != nil {
					s.recordMsgAssets(chatID, sent.MessageID, []string{asset.LocalKey})
				}
				return
			}
		}
		text := buildCaption("🎬") + "\n（视频文件已缺失或超出 50MB 直传限制）"
		if link := s.buildExternalAssetLink(asset); link != "" {
			text += fmt.Sprintf("\n<a href=\"%s\">⬇️ 下载视频</a>", tgEsc(link))
		}
		_, _ = client.sendMessage(ctx, chatID, 0, text, kb)
		return
	}

	if len(turn.OutputAssets) == 1 {
		asset := turn.OutputAssets[0]
		kb := tgSingleImageActionKB(turn.ID, 0, prompt, isAdmin)
		fp, _, sz, err := s.studioSvc.ReadLocalAsset(asset.LocalKey)
		if err == nil {
			if preview := s.resolvePreviewPhotoPath(asset.LocalKey, fp, sz); preview != "" {
				if sent, sErr := client.sendFile(ctx, "sendPhoto", "photo", chatID, 0, preview, buildCaption("🖼️"), nil, kb); sErr == nil {
					if sent != nil {
						s.recordMsgAssets(chatID, sent.MessageID, []string{asset.LocalKey})
					}
					return
				}
			}
		}
		_, _ = client.sendMessage(ctx, chatID, 0, buildCaption("🖼️")+"\n（图片文件已不存在或无法预览）", kb)
		return
	}

	entries := make([]tgMediaGroupItem, 0, len(turn.OutputAssets))
	keys := make([]string, 0, len(turn.OutputAssets))
	for _, a := range turn.OutputAssets {
		fp, _, sz, err := s.studioSvc.ReadLocalAsset(a.LocalKey)
		if err != nil {
			continue
		}
		if preview := s.resolvePreviewPhotoPath(a.LocalKey, fp, sz); preview != "" {
			entries = append(entries, tgMediaGroupItem{Type: "photo", FilePath: preview})
			keys = append(keys, a.LocalKey)
		}
	}
	if len(entries) > 0 {
		entries[0].Caption = buildCaption("🖼️")
		if msgs, err := client.sendMediaGroupItems(ctx, chatID, 0, entries); err == nil {
			for i, m := range msgs {
				if i < len(keys) {
					s.recordMsgAssets(chatID, m.MessageID, []string{keys[i]})
				}
			}
		}
		var origRow, refRow []tgInlineButton
		for i := range turn.OutputAssets {
			origRow = append(origRow, tgInlineButton{Text: fmt.Sprintf("📎 原图#%d", i+1), CallbackData: fmt.Sprintf("tg:o:%d:%d", turn.ID, i)})
			refRow = append(refRow, tgInlineButton{Text: fmt.Sprintf("📌 参考#%d", i+1), CallbackData: fmt.Sprintf("tg:u:%d:%d", turn.ID, i)})
		}
		actionRow := tgAppendCopyPromptButton([]tgInlineButton{
			{Text: "🔄 重新生成", CallbackData: fmt.Sprintf("tg:r:%d", turn.ID)},
		}, turn.ID, prompt)
		actionRow = append(actionRow, tgInlineButton{Text: "🗑️ 删除", CallbackData: fmt.Sprintf("tg:d:%d", turn.ID)})
		rows := [][]tgInlineButton{origRow, refRow, actionRow}
		_, _ = client.sendMessage(ctx, chatID, 0, fmt.Sprintf("<b>#%d</b> 共 <b>%d</b> 张图片", turnNum, len(turn.OutputAssets)), &tgInlineKeyboard{InlineKeyboard: rows})
		return
	}
	missRow := tgAppendCopyPromptButton([]tgInlineButton{{Text: "🔄 重新生成", CallbackData: fmt.Sprintf("tg:r:%d", turn.ID)}}, turn.ID, prompt)
	_, _ = client.sendMessage(ctx, chatID, 0, buildCaption("🖼️")+"\n（本轮图片文件已不存在）", &tgInlineKeyboard{
		InlineKeyboard: [][]tgInlineButton{missRow},
	})
}

// ==================== Visual Media Gallery ====================

type tgGalleryEntry struct {
	Item     ImageStudioGalleryItem
	AssetIdx int
}

func (s *TelegramMediaBotService) loadAccessibleGallery(ctx context.Context, chatID int64, chatType string, isAdmin bool) ([]tgGalleryEntry, error) {
	if s.studioSvc == nil {
		return nil, nil
	}
	st := s.getChatState(ctx, chatID)
	var out []tgGalleryEntry
	turnSeen := make(map[int64]int)
	for p := 1; p <= tgGalleryMaxFetchPages; p++ {
		all, total, err := s.studioSvc.ListGallery(ctx, "", p, 100)
		if err != nil {
			if p == 1 {
				return nil, err
			}
			break
		}
		for _, it := range all {
			idx := turnSeen[it.TurnID]
			turnSeen[it.TurnID] = idx + 1
			if s.canAccessSession(st, chatType, isAdmin, it.SessionID) {
				out = append(out, tgGalleryEntry{Item: it, AssetIdx: idx})
			}
		}
		if len(all) == 0 || int64(p*100) >= total {
			break
		}
	}
	return out, nil
}

func (s *TelegramMediaBotService) showGalleryPanel(ctx context.Context, client *tgClient, chatID, msgID, replyTo int64, isMedia bool, chatType string, isAdmin bool, page int) {
	entries, err := s.loadAccessibleGallery(ctx, chatID, chatType, isAdmin)
	if err != nil {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, "❌ 加载画廊失败："+tgEsc(err.Error()), backToSettingsKB())
		return
	}
	if len(entries) == 0 {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, "暂无历史媒体记录。", backToSettingsKB())
		return
	}
	start, end, totalPages := tgPageBounds(len(entries), page, tgGridPageSize)
	clampedPage := start / tgGridPageSize
	slice := entries[start:end]

	var b strings.Builder
	fmt.Fprintf(&b, "<b>🖼️ 媒体画廊</b>（%d/%d · 共 %d 条）\n点击编号查看大图与操作：\n\n", clampedPage+1, totalPages, len(entries))
	tiles := make([]tgCollageTile, 0, len(slice))
	idxButtons := make([]tgInlineButton, 0, len(slice))

	for i, e := range slice {
		slot := i + 1
		globalNum := start + i + 1
		it := e.Item
		isVid := it.MediaType == imageStudioMediaVideo || isStudioVideoMime(it.Asset.MimeType)
		icon := "🖼️"
		tile := tgCollageTile{Label: fmt.Sprintf("%d", slot)}
		if isVid {
			icon = "🎬"
			tile.IsVideo = true
			tile.Duration = it.Duration
		} else if it.Asset.LocalKey != "" {
			if fp, _, _, rErr := s.studioSvc.ReadLocalAsset(it.Asset.LocalKey); rErr == nil {
				thumb, _ := s.studioSvc.ResolveAssetThumbnail(it.Asset.LocalKey, fp, "md")
				tile.ImagePath = thumb
			}
		}
		tiles = append(tiles, tile)

		promptShort := tgCleanInlineText(it.Prompt, 24)
		modelShort := tgCleanInlineText(it.Model, 20)
		fmt.Fprintf(&b, "<b>[%d]</b> #%d %s <code>%s</code> — %s\n", slot, globalNum, icon, tgEsc(modelShort), tgEsc(promptShort))
		idxButtons = append(idxButtons, tgInlineButton{
			Text:         fmt.Sprintf("%s %d", icon, slot),
			CallbackData: fmt.Sprintf("tg:gi:%d", start+i),
		})
	}

	rows := tgIndexGridRows(idxButtons)
	rows = append(rows, tgPagerRowWithIndicator("tg:g", "", clampedPage, totalPages, "g")...)
	rows = append(rows, []tgInlineButton{{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}})
	kb := &tgInlineKeyboard{InlineKeyboard: rows}

	if data, cErr := renderTGCollage(tiles); cErr == nil {
		s.replacePanelWithPhotoBytes(ctx, client, chatID, msgID, replyTo, isMedia, "gallery.jpg", data, b.String(), kb)
		return
	}
	s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, b.String(), kb)
}

func (s *TelegramMediaBotService) showGalleryDetail(ctx context.Context, client *tgClient, chatID, msgID, replyTo int64, isMedia bool, chatType string, isAdmin bool, pos int) {
	entries, err := s.loadAccessibleGallery(ctx, chatID, chatType, isAdmin)
	if err != nil {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, "❌ 加载画廊失败："+tgEsc(err.Error()), backToSettingsKB())
		return
	}
	if len(entries) == 0 {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, "暂无历史媒体记录。", backToSettingsKB())
		return
	}
	if pos < 0 {
		pos = 0
	}
	if pos >= len(entries) {
		pos = len(entries) - 1
	}
	e := entries[pos]
	it := e.Item
	backPage := pos / tgGridPageSize
	isVid := it.MediaType == imageStudioMediaVideo || isStudioVideoMime(it.Asset.MimeType)

	icon := "🖼️"
	if isVid {
		icon = "🎬"
	}
	spec := fmt.Sprintf("%s · %s", it.AspectRatio, it.ImageSize)
	if isVid && it.Duration > 0 {
		spec += fmt.Sprintf(" · %ds", it.Duration)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s <b>#%d / %d</b> · <code>%s</code>\n", icon, pos+1, len(entries), tgEsc(it.Model))
	fmt.Fprintf(&b, "📐 <code>%s</code>", tgEsc(spec))
	if ts := formatTGShortTime(it.CreatedAt); ts != "" {
		fmt.Fprintf(&b, " · 🕒 %s", tgEsc(ts))
	}
	if it.LatencyMs > 0 {
		fmt.Fprintf(&b, " · ⏱ %.1fs", float64(it.LatencyMs)/1000)
	}
	b.WriteByte('\n')
	if it.SessionTitle != "" {
		fmt.Fprintf(&b, "📂 会话：%s\n", tgEsc(tgCleanInlineText(it.SessionTitle, 28)))
	}
	if prompt := strings.TrimSpace(it.Prompt); prompt != "" {
		fmt.Fprintf(&b, "💬 <blockquote expandable>%s</blockquote>", tgEsc(truncateStudioRunes(prompt, 360)))
	}

	var rows [][]tgInlineButton
	if len(entries) > 1 {
		var navRow []tgInlineButton
		if pos > 0 {
			navRow = append(navRow, tgInlineButton{Text: "◀️ 上一张", CallbackData: fmt.Sprintf("tg:gi:%d", pos-1)})
		}
		ind := tgInlineButton{Text: fmt.Sprintf("%d/%d", pos+1, len(entries)), CallbackData: "tg:nop"}
		if len(entries) >= 3 {
			ind.Text = fmt.Sprintf("%d/%d ↩", pos+1, len(entries))
			ind.CallbackData = fmt.Sprintf("tg:jp:gi:%d", len(entries))
		}
		navRow = append(navRow, ind)
		if pos < len(entries)-1 {
			navRow = append(navRow, tgInlineButton{Text: "下一张 ▶️", CallbackData: fmt.Sprintf("tg:gi:%d", pos+1)})
		}
		rows = append(rows, navRow)
	}
	if isVid {
		rows = append(rows, []tgInlineButton{
			{Text: "📂 进入会话", CallbackData: fmt.Sprintf("tg:su:%d:k", it.SessionID)},
			{Text: "🔄 重生成", CallbackData: fmt.Sprintf("tg:r:%d", it.TurnID)},
			{Text: "🗑️ 删除", CallbackData: fmt.Sprintf("tg:gd:%d:%d", it.TurnID, pos)},
		})
	} else {
		rows = append(rows, []tgInlineButton{
			{Text: "📎 原图", CallbackData: fmt.Sprintf("tg:o:%d:%d", it.TurnID, e.AssetIdx)},
			{Text: "📌 设参考", CallbackData: fmt.Sprintf("tg:u:%d:%d", it.TurnID, e.AssetIdx)},
			{Text: "🎬 转视频", CallbackData: fmt.Sprintf("tg:v:%d:%d", it.TurnID, e.AssetIdx)},
		})
		manageRow := []tgInlineButton{
			{Text: "📂 进入会话", CallbackData: fmt.Sprintf("tg:su:%d:k", it.SessionID)},
		}
		if isAdmin {
			manageRow = append(manageRow, tgInlineButton{Text: "⭐ 存预设", CallbackData: fmt.Sprintf("tg:sp:%d:%d", it.TurnID, e.AssetIdx)})
		}
		manageRow = append(manageRow, tgInlineButton{Text: "🗑️ 删除", CallbackData: fmt.Sprintf("tg:gd:%d:%d", it.TurnID, pos)})
		rows = append(rows, manageRow)
	}
	bottomRow := tgAppendCopyPromptButton(nil, it.TurnID, it.Prompt)
	bottomRow = append(bottomRow, tgInlineButton{Text: "🔲 返回画廊", CallbackData: fmt.Sprintf("tg:g:%d", backPage)})
	rows = append(rows, bottomRow)
	kb := &tgInlineKeyboard{InlineKeyboard: rows}

	if isVid {
		fp, _, sz, rErr := s.studioSvc.ReadLocalAsset(it.Asset.LocalKey)
		if rErr == nil && sz <= telegramMaxUploadBytes {
			if sentID, mErr := s.replacePanelWithMediaFile(ctx, client, chatID, msgID, replyTo, isMedia, "video", fp, b.String(), kb); mErr == nil {
				s.recordMsgAssets(chatID, sentID, []string{it.Asset.LocalKey})
				return
			}
		}
		caption := b.String()
		if link := s.buildExternalAssetLink(it.Asset); link != "" {
			caption += fmt.Sprintf("\n<a href=\"%s\">⬇️ 下载视频</a>", tgEsc(link))
		} else {
			caption += "\n（视频文件已缺失或超出 50MB 直传限制）"
		}
		if data, cErr := renderTGCollage([]tgCollageTile{{Label: fmt.Sprintf("%d", pos+1), IsVideo: true, Duration: it.Duration}}); cErr == nil {
			s.replacePanelWithPhotoBytes(ctx, client, chatID, msgID, replyTo, isMedia, "video.jpg", data, caption, kb)
			return
		}
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, caption, kb)
		return
	}

	fp, _, sz, rErr := s.studioSvc.ReadLocalAsset(it.Asset.LocalKey)
	if rErr == nil {
		if preview := s.resolvePreviewPhotoPath(it.Asset.LocalKey, fp, sz); preview != "" {
			if sentID, mErr := s.replacePanelWithMediaFile(ctx, client, chatID, msgID, replyTo, isMedia, "photo", preview, b.String(), kb); mErr == nil {
				s.recordMsgAssets(chatID, sentID, []string{it.Asset.LocalKey})
				return
			}
		}
	}
	caption := b.String() + "\n（图片文件已缺失或无法预览）"
	if data, cErr := renderTGCollage([]tgCollageTile{{Label: fmt.Sprintf("%d", pos+1)}}); cErr == nil {
		s.replacePanelWithPhotoBytes(ctx, client, chatID, msgID, replyTo, isMedia, "missing.jpg", data, caption, kb)
		return
	}
	s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, caption, kb)
}

func (s *TelegramMediaBotService) handleGalleryDeleteCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isMedia, isAdmin bool, turnID int64, pos int) {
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
	client.answerCallback(ctx, cb.ID, "已删除", false)
	s.showGalleryDetail(ctx, client, chatID, msgID, 0, isMedia, chatType, isAdmin, pos)
}

// handleGalleryLegacyPreview keeps old gallery inline buttons (tg:gp:<turnID>:<idx>) working.
func (s *TelegramMediaBotService) handleGalleryLegacyPreview(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID int64, chatType string, msgID int64, isAdmin bool, turnID int64, idx int) {
	turn, err := s.studioSvc.GetTurn(ctx, turnID)
	if err != nil || turn == nil {
		client.answerCallback(ctx, cb.ID, "记录不存在", true)
		return
	}
	if !s.canAccessSession(s.getChatState(ctx, chatID), chatType, isAdmin, turn.SessionID) {
		client.answerCallback(ctx, cb.ID, "无权查看", true)
		return
	}
	client.answerCallback(ctx, cb.ID, "", false)
	if entries, gErr := s.loadAccessibleGallery(ctx, chatID, chatType, isAdmin); gErr == nil {
		for i, e := range entries {
			if e.Item.TurnID == turnID && (e.AssetIdx == idx || idx == 0) {
				s.showGalleryDetail(ctx, client, chatID, 0, msgID, false, chatType, isAdmin, i)
				return
			}
		}
	}
	go s.deliverTurnOutputs(ctx, client, chatID, msgID, turn, tgDeliveryPreview, isAdmin)
}

// ==================== Visual Presets ====================

func (s *TelegramMediaBotService) renderPresetsMeta(presets []*ImageStudioPreset, presetKeys []string, isAdmin bool, page int, mode string) (caption string, kb *tgInlineKeyboard, slice []*ImageStudioPreset, clampedPage int) {
	if len(presets) == 0 {
		hint := "暂无预设参考图。"
		if isAdmin {
			hint += "\n管理员可回复任意图片发送 <code>/savepreset 名称</code> 添加。"
		}
		return hint, backToSettingsKB(), nil, 0
	}
	if mode != "v" && mode != "d" {
		mode = ""
	}
	if mode == "d" && !isAdmin {
		mode = ""
	}
	start, end, totalPages := tgPageBounds(len(presets), page, tgGridPageSize)
	clampedPage = start / tgGridPageSize
	slice = presets[start:end]

	var b strings.Builder
	fmt.Fprintf(&b, "<b>⭐ 预设参考图</b>（已选 %d 张 · %d/%d）\n", len(presetKeys), clampedPage+1, totalPages)
	switch mode {
	case "v":
		b.WriteString("👁️ <b>看大图模式</b>：点击编号查看高清预览与原图。\n\n")
	case "d":
		b.WriteString("⚠️ <b>删除模式</b>：点击编号将删除对应预设。\n\n")
	default:
		b.WriteString("点击编号快速选用或取消：\n\n")
	}

	idxButtons := make([]tgInlineButton, 0, len(slice))
	for i, p := range slice {
		slot := i + 1
		sel := slices.Contains(presetKeys, p.LocalKey)
		name := tgCleanInlineText(p.Name, 34)
		if name == "" {
			name = fmt.Sprintf("预设 #%d", p.ID)
		}
		fmt.Fprintf(&b, "<b>[%d]</b> %s%s\n", slot, tgCheck(sel), tgEsc(name))
		switch mode {
		case "v":
			idxButtons = append(idxButtons, tgInlineButton{
				Text:         fmt.Sprintf("👁️ %d", slot),
				CallbackData: fmt.Sprintf("tg:pi:%d:%d", p.ID, clampedPage),
			})
		case "d":
			idxButtons = append(idxButtons, tgInlineButton{
				Text:         fmt.Sprintf("🗑️ %d", slot),
				CallbackData: fmt.Sprintf("tg:pd:%d:%d", p.ID, clampedPage),
			})
		default:
			idxButtons = append(idxButtons, tgInlineButton{
				Text:         fmt.Sprintf("%s%d", tgCheck(sel), slot),
				CallbackData: fmt.Sprintf("tg:pt:%d:%d", p.ID, clampedPage),
			})
		}
	}

	rows := tgIndexGridRows(idxButtons)
	suffix := ""
	if mode != "" {
		suffix = ":" + mode
	}
	rows = append(rows, tgPagerRowWithIndicator("tg:pr", suffix, clampedPage, totalPages, "pr")...)

	var modeRow []tgInlineButton
	if mode == "v" {
		modeRow = append(modeRow, tgInlineButton{Text: "✅ 返回勾选", CallbackData: fmt.Sprintf("tg:pr:%d::c", clampedPage)})
	} else {
		modeRow = append(modeRow, tgInlineButton{Text: "👁️ 看大图", CallbackData: fmt.Sprintf("tg:pr:%d:v:c", clampedPage)})
	}
	if isAdmin {
		if mode == "d" {
			modeRow = append(modeRow, tgInlineButton{Text: "✅ 退出删除", CallbackData: fmt.Sprintf("tg:pr:%d::c", clampedPage)})
		} else {
			modeRow = append(modeRow, tgInlineButton{Text: "🗑️ 管理删除", CallbackData: fmt.Sprintf("tg:pr:%d:d:c", clampedPage)})
		}
	}
	rows = append(rows, modeRow)
	rows = append(rows, []tgInlineButton{
		{Text: "📎 已选参考", CallbackData: "tg:rf:0"},
		{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"},
	})
	return b.String(), &tgInlineKeyboard{InlineKeyboard: rows}, slice, clampedPage
}

func (s *TelegramMediaBotService) refreshPresetsMeta(ctx context.Context, client *tgClient, chatID, msgID int64, isMedia, isAdmin bool, page int, mode string) {
	if !isAdmin && !s.currentConfig().AllowUserPresets {
		s.replacePanelWithText(ctx, client, chatID, msgID, 0, isMedia, "🔒 管理员未对非管理员开放预设参考图。", backToSettingsKB())
		return
	}
	presets, err := s.studioSvc.ListPresets(ctx)
	if err != nil {
		s.replacePanelWithText(ctx, client, chatID, msgID, 0, isMedia, "❌ 加载预设失败："+tgEsc(err.Error()), backToSettingsKB())
		return
	}
	st := s.getChatState(ctx, chatID)
	caption, kb, slice, _ := s.renderPresetsMeta(presets, st.PresetKeys, isAdmin, page, mode)
	if len(slice) == 0 {
		s.replacePanelWithText(ctx, client, chatID, msgID, 0, isMedia, caption, kb)
		return
	}
	if isMedia && msgID > 0 {
		if err := client.editMessageCaption(ctx, chatID, msgID, caption, kb); err == nil {
			return
		}
	}
	s.showPresetsPanel(ctx, client, chatID, msgID, 0, isMedia, isAdmin, page, mode)
}

func (s *TelegramMediaBotService) showPresetsPanel(ctx context.Context, client *tgClient, chatID, msgID, replyTo int64, isMedia, isAdmin bool, page int, mode string) {
	if !isAdmin && !s.currentConfig().AllowUserPresets {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, "🔒 管理员未对非管理员开放预设参考图。", backToSettingsKB())
		return
	}
	presets, err := s.studioSvc.ListPresets(ctx)
	if err != nil {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, "❌ 加载预设失败："+tgEsc(err.Error()), backToSettingsKB())
		return
	}
	st := s.getChatState(ctx, chatID)
	caption, kb, slice, _ := s.renderPresetsMeta(presets, st.PresetKeys, isAdmin, page, mode)
	if len(slice) == 0 {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, caption, kb)
		return
	}

	tiles := make([]tgCollageTile, 0, len(slice))
	hasImg := false
	for i, p := range slice {
		tile := tgCollageTile{Label: fmt.Sprintf("%d", i+1)}
		if p.LocalKey != "" && s.studioSvc != nil {
			if fp, _, _, rErr := s.studioSvc.ReadLocalAsset(p.LocalKey); rErr == nil {
				thumb, _ := s.studioSvc.ResolveAssetThumbnail(p.LocalKey, fp, "md")
				tile.ImagePath = thumb
				hasImg = true
			}
		}
		tiles = append(tiles, tile)
	}
	if hasImg {
		if data, cErr := renderTGCollage(tiles); cErr == nil {
			s.replacePanelWithPhotoBytes(ctx, client, chatID, msgID, replyTo, isMedia, "presets.jpg", data, caption, kb)
			return
		}
	}
	s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, caption, kb)
}

func renderPresetDetailMeta(presets []*ImageStudioPreset, idx int, selected, isAdmin bool, backPage int) (string, *tgInlineKeyboard) {
	p := presets[idx]
	name := tgCleanInlineText(p.Name, 60)
	if name == "" {
		name = fmt.Sprintf("预设 #%d", p.ID)
	}
	status := "未选用"
	toggleText := "➕ 选用此预设"
	if selected {
		status = "✓ 已选用"
		toggleText = "✓ 已选用（取消）"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<b>⭐ %s</b>（#%d · %d/%d）\n状态：<b>%s</b>", tgEsc(name), p.ID, idx+1, len(presets), status)
	if ts := formatTGShortTime(p.CreatedAt); ts != "" {
		fmt.Fprintf(&b, " · 🕒 %s", tgEsc(ts))
	}

	var rows [][]tgInlineButton
	if len(presets) > 1 {
		var nav []tgInlineButton
		if idx > 0 {
			nav = append(nav, tgInlineButton{Text: "◀️ 上一张", CallbackData: fmt.Sprintf("tg:pi:%d:%d", presets[idx-1].ID, (idx-1)/tgGridPageSize)})
		}
		ind := tgInlineButton{Text: fmt.Sprintf("%d/%d", idx+1, len(presets)), CallbackData: "tg:nop"}
		if len(presets) >= 3 {
			ind.Text = fmt.Sprintf("%d/%d ↩", idx+1, len(presets))
			ind.CallbackData = fmt.Sprintf("tg:jp:pi:%d", len(presets))
		}
		nav = append(nav, ind)
		if idx < len(presets)-1 {
			nav = append(nav, tgInlineButton{Text: "下一张 ▶️", CallbackData: fmt.Sprintf("tg:pi:%d:%d", presets[idx+1].ID, (idx+1)/tgGridPageSize)})
		}
		rows = append(rows, nav)
	}
	rows = append(rows, []tgInlineButton{
		{Text: toggleText, CallbackData: fmt.Sprintf("tg:pt:%d:%d:i", p.ID, backPage)},
		{Text: "📎 原图", CallbackData: fmt.Sprintf("tg:po:%d", p.ID)},
	})
	bottom := []tgInlineButton{
		{Text: "🔲 返回预设", CallbackData: fmt.Sprintf("tg:pr:%d", backPage)},
	}
	if isAdmin {
		bottom = append(bottom, tgInlineButton{Text: "🗑️ 删除预设", CallbackData: fmt.Sprintf("tg:pd:%d:%d:i", p.ID, backPage)})
	}
	rows = append(rows, bottom)
	return b.String(), &tgInlineKeyboard{InlineKeyboard: rows}
}

func (s *TelegramMediaBotService) showPresetDetail(ctx context.Context, client *tgClient, chatID, msgID, replyTo int64, isMedia, isAdmin bool, presetID int64, backPage int) {
	if !isAdmin && !s.currentConfig().AllowUserPresets {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, "🔒 管理员未对非管理员开放预设参考图。", backToSettingsKB())
		return
	}
	presets, err := s.studioSvc.ListPresets(ctx)
	if err != nil {
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, "❌ 加载预设失败："+tgEsc(err.Error()), backToSettingsKB())
		return
	}
	idx := slices.IndexFunc(presets, func(p *ImageStudioPreset) bool { return p.ID == presetID })
	if idx < 0 {
		s.showPresetsPanel(ctx, client, chatID, msgID, replyTo, isMedia, isAdmin, backPage, "")
		return
	}
	p := presets[idx]
	st := s.getChatState(ctx, chatID)
	caption, kb := renderPresetDetailMeta(presets, idx, slices.Contains(st.PresetKeys, p.LocalKey), isAdmin, backPage)

	fp, _, sz, rErr := s.studioSvc.ReadLocalAsset(p.LocalKey)
	if rErr == nil {
		if preview := s.resolvePreviewPhotoPath(p.LocalKey, fp, sz); preview != "" {
			if sentID, mErr := s.replacePanelWithMediaFile(ctx, client, chatID, msgID, replyTo, isMedia, "photo", preview, caption, kb); mErr == nil {
				s.recordMsgAssets(chatID, sentID, []string{p.LocalKey})
				return
			}
		}
	}
	s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, caption+"\n（预设图片文件已缺失）", kb)
}

func (s *TelegramMediaBotService) handleTogglePresetCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID, msgID int64, isMedia, isAdmin bool, presetID int64, page int, inDetail bool) {
	if !isAdmin && !s.currentConfig().AllowUserPresets {
		client.answerCallback(ctx, cb.ID, "未开放预设", true)
		return
	}
	presets, err := s.studioSvc.ListPresets(ctx)
	if err != nil {
		client.answerCallback(ctx, cb.ID, "加载失败", true)
		return
	}
	idx := slices.IndexFunc(presets, func(p *ImageStudioPreset) bool { return p.ID == presetID })
	if idx < 0 {
		client.answerCallback(ctx, cb.ID, "预设不存在", true)
		return
	}
	target := presets[idx]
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
	if inDetail {
		caption, kb := renderPresetDetailMeta(presets, idx, slices.Contains(st.PresetKeys, target.LocalKey), isAdmin, page)
		if isMedia && msgID > 0 {
			if client.editMessageCaption(ctx, chatID, msgID, caption, kb) == nil {
				return
			}
		}
		s.replacePanelWithText(ctx, client, chatID, msgID, 0, isMedia, caption, kb)
		return
	}
	s.refreshPresetsMeta(ctx, client, chatID, msgID, isMedia, isAdmin, page, "")
}

func (s *TelegramMediaBotService) handlePresetOriginalCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID, msgID int64, isAdmin bool, presetID int64) {
	if !isAdmin && !s.currentConfig().AllowUserPresets {
		client.answerCallback(ctx, cb.ID, "未开放预设", true)
		return
	}
	presets, err := s.studioSvc.ListPresets(ctx)
	if err != nil {
		client.answerCallback(ctx, cb.ID, "加载失败", true)
		return
	}
	idx := slices.IndexFunc(presets, func(p *ImageStudioPreset) bool { return p.ID == presetID })
	if idx < 0 {
		client.answerCallback(ctx, cb.ID, "预设不存在", true)
		return
	}
	p := presets[idx]
	fp, _, sz, rErr := s.studioSvc.ReadLocalAsset(p.LocalKey)
	if rErr != nil {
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
		_, _ = client.sendFile(ctx, "sendDocument", "document", chatID, msgID, fp, fmt.Sprintf("预设原图：%s", tgCleanInlineText(p.Name, 60)), nil, nil)
	}()
}

func (s *TelegramMediaBotService) handleDeletePresetCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID, msgID int64, isMedia, isAdmin bool, presetID int64, page int, fromDetail bool) {
	if !isAdmin {
		client.answerCallback(ctx, cb.ID, "仅管理员可删除预设", true)
		return
	}
	var removedKey string
	if presets, err := s.studioSvc.ListPresets(ctx); err == nil {
		for _, p := range presets {
			if p.ID == presetID {
				removedKey = p.LocalKey
				break
			}
		}
	}
	if err := s.studioSvc.DeletePreset(ctx, presetID); err != nil {
		client.answerCallback(ctx, cb.ID, "删除失败", true)
		return
	}
	if removedKey != "" {
		st := s.getChatState(ctx, chatID)
		if slices.Contains(st.PresetKeys, removedKey) {
			st.PresetKeys = slices.DeleteFunc(st.PresetKeys, func(k string) bool { return k == removedKey })
			s.saveChatState(ctx, chatID, st)
		}
	}
	client.answerCallback(ctx, cb.ID, "预设已删除", false)
	nextMode := "d"
	if fromDetail {
		nextMode = ""
	}
	s.showPresetsPanel(ctx, client, chatID, msgID, 0, isMedia, isAdmin, page, nextMode)
}

// ==================== Active Reference Images ====================

type tgActiveRef struct {
	Kind        string // "p" preset, "s" staged
	SliceIdx    int
	Label       string
	LocalKey    string
	FileID      string
	ThumbFileID string
}

func (s *TelegramMediaBotService) collectActiveRefs(ctx context.Context, st *tgChatState, isAdmin bool) []tgActiveRef {
	var out []tgActiveRef
	if isAdmin || s.currentConfig().AllowUserPresets {
		presetNames := make(map[string]string)
		if s.studioSvc != nil && len(st.PresetKeys) > 0 {
			if presets, err := s.studioSvc.ListPresets(ctx); err == nil {
				for _, p := range presets {
					presetNames[p.LocalKey] = p.Name
				}
			}
		}
		for i, key := range st.PresetKeys {
			name := tgCleanInlineText(presetNames[key], 32)
			if name == "" {
				name = fmt.Sprintf("预设 #%d", i+1)
			}
			out = append(out, tgActiveRef{
				Kind:     "p",
				SliceIdx: i,
				Label:    name,
				LocalKey: key,
			})
		}
	}
	for i, sr := range st.StagedRefs {
		label := tgCleanInlineText(sr.Label, 32)
		if label == "" {
			label = fmt.Sprintf("暂存 #%d", i+1)
		}
		out = append(out, tgActiveRef{
			Kind:        "s",
			SliceIdx:    i,
			Label:       label,
			LocalKey:    sr.LocalKey,
			FileID:      sr.FileID,
			ThumbFileID: sr.ThumbFileID,
		})
	}
	return out
}

func (s *TelegramMediaBotService) showRefsPanel(ctx context.Context, client *tgClient, chatID, msgID, replyTo int64, isMedia, isAdmin bool, page int) {
	st := s.getChatState(ctx, chatID)
	refs := s.collectActiveRefs(ctx, st, isAdmin)
	if len(refs) == 0 {
		kb := &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{
			{{Text: "⭐ 选择预设", CallbackData: "tg:pr:0"}, {Text: "⬅️ 返回设置", CallbackData: "tg:s:m"}},
		}}
		s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, "当前没有待发送的参考图。\n直接发送图片（不带文字）即可暂存，或从预设中挑选。", kb)
		return
	}

	start, end, totalPages := tgPageBounds(len(refs), page, tgGridPageSize)
	clampedPage := start / tgGridPageSize
	slice := refs[start:end]

	var b strings.Builder
	fmt.Fprintf(&b, "<b>📎 当前参考图</b>（共 %d / %d 张）\n下次发送提示词时会按此顺序附带，提示词里可直接写“图1”“图一”；点击编号可单独移除：\n\n", len(refs), imageStudioMaxRefs)
	tiles := make([]tgCollageTile, 0, len(slice))
	idxButtons := make([]tgInlineButton, 0, len(slice))
	hasImg := false

	for i, r := range slice {
		// Numbered across pages: this is the number the prompt refers to.
		slot := start + i + 1
		source := "📎 暂存"
		if r.Kind == "p" {
			source = "⭐ 预设"
		}
		fmt.Fprintf(&b, "<b>图%d</b> %s · %s\n", slot, source, tgEsc(r.Label))

		tile := tgCollageTile{Label: fmt.Sprintf("%d", slot)}
		if r.LocalKey != "" && s.studioSvc != nil {
			if fp, _, _, err := s.studioSvc.ReadLocalAsset(r.LocalKey); err == nil {
				thumb, _ := s.studioSvc.ResolveAssetThumbnail(r.LocalKey, fp, "md")
				tile.ImagePath = thumb
				if info, sErr := os.Stat(thumb); sErr == nil && info.Size() > 0 {
					hasImg = true
				}
			}
		} else {
			fid := r.ThumbFileID
			if fid == "" {
				fid = r.FileID
			}
			if fid != "" {
				dlCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				data, _, err := client.downloadFile(dlCtx, fid)
				cancel()
				if err == nil && len(data) > 0 {
					tile.ImageBytes = data
					hasImg = true
				}
			}
		}
		tiles = append(tiles, tile)
		idxButtons = append(idxButtons, tgInlineButton{
			Text:         fmt.Sprintf("🗑️ %d", slot),
			CallbackData: fmt.Sprintf("tg:rfd:%s:%d:%d", r.Kind, r.SliceIdx, clampedPage),
		})
	}

	rows := tgIndexGridRows(idxButtons)
	rows = append(rows, tgPagerRowWithIndicator("tg:rf", "", clampedPage, totalPages, "rf")...)
	rows = append(rows, []tgInlineButton{
		{Text: "⭐ 选预设", CallbackData: "tg:pr:0"},
		{Text: "🗑️ 全部清空", CallbackData: "tg:clrref:r"},
		{Text: "⬅️ 返回设置", CallbackData: "tg:s:m"},
	})
	kb := &tgInlineKeyboard{InlineKeyboard: rows}

	if hasImg {
		if data, cErr := renderTGCollage(tiles); cErr == nil {
			s.replacePanelWithPhotoBytes(ctx, client, chatID, msgID, replyTo, isMedia, "refs.jpg", data, b.String(), kb)
			return
		}
	}
	s.replacePanelWithText(ctx, client, chatID, msgID, replyTo, isMedia, b.String(), kb)
}

func (s *TelegramMediaBotService) handleRemoveRefCallback(ctx context.Context, client *tgClient, cb *tgCallbackQuery, chatID, msgID int64, isMedia, isAdmin bool, kind string, idx, page int) {
	st := s.getChatState(ctx, chatID)
	removed := false
	switch kind {
	case "p":
		if idx >= 0 && idx < len(st.PresetKeys) {
			st.PresetKeys = slices.Delete(st.PresetKeys, idx, idx+1)
			removed = true
		}
	case "s":
		if idx >= 0 && idx < len(st.StagedRefs) {
			st.StagedRefs = slices.Delete(st.StagedRefs, idx, idx+1)
			removed = true
		}
	}
	if !removed {
		client.answerCallback(ctx, cb.ID, "该参考图已不存在", false)
	} else {
		s.saveChatState(ctx, chatID, st)
		client.answerCallback(ctx, cb.ID, "已移除参考图", false)
	}
	s.showRefsPanel(ctx, client, chatID, msgID, 0, isMedia, isAdmin, page)
}
