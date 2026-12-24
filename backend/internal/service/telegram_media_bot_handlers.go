package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

func defaultTelegramBotCommands() []tgBotCommand {
	return []tgBotCommand{
		{Command: "settings", Description: "打开参数设置面板"},
		{Command: "image", Description: "文生图 / 改图"},
		{Command: "video", Description: "文生视频 / 图生视频"},
		{Command: "mode", Description: "切换图片 / 视频模式"},
		{Command: "model", Description: "指定模型（如 /model auto）"},
		{Command: "new", Description: "新建创作会话"},
		{Command: "sessions", Description: "查看 / 切换历史会话"},
		{Command: "history", Description: "同步当前会话历史记录"},
		{Command: "rename", Description: "重命名当前会话"},
		{Command: "presets", Description: "查看 / 选择预设参考图"},
		{Command: "refs", Description: "查看 / 管理当前参考图"},
		{Command: "clearrefs", Description: "清空已选参考图"},
		{Command: "gallery", Description: "浏览可视媒体画廊"},
		{Command: "id", Description: "查看当前用户与会话 ID"},
		{Command: "help", Description: "查看使用帮助"},
	}
}

func (s *TelegramMediaBotService) handleUpdate(ctx context.Context, client *tgClient, u tgUpdate) {
	defer func() {
		if r := recover(); r != nil {
			logger.LegacyPrintf("service.telegram_media_bot", "panic handling update %d: %v", u.UpdateID, r)
		}
	}()
	if u.CallbackQuery != nil {
		s.handleCallback(ctx, client, u.CallbackQuery)
		return
	}
	if u.Message != nil {
		s.handleMessage(ctx, client, u.Message)
	}
}

func (s *TelegramMediaBotService) botIdentity() (int64, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.botID, s.botUsername
}

func (s *TelegramMediaBotService) parseCommand(raw, botUsername string) (cmd, args string, isCmd bool, forOtherBot bool) {
	text := strings.TrimSpace(raw)
	if !strings.HasPrefix(text, "/") {
		return "", "", false, false
	}
	first := text
	if idx := strings.IndexAny(text, " \t\n\r"); idx > 0 {
		first = text[:idx]
		args = strings.TrimSpace(text[idx+1:])
	}
	token := strings.TrimPrefix(first, "/")
	if at := strings.IndexByte(token, '@'); at >= 0 {
		target := token[at+1:]
		token = token[:at]
		if botUsername != "" && !strings.EqualFold(target, botUsername) {
			return "", "", true, true
		}
	}
	token = strings.ToLower(strings.TrimSpace(token))
	if token == "" {
		return "", "", false, false
	}
	return token, args, true, false
}

func extractImageFileID(msg *tgMessage) (string, string) {
	fid, _, name := extractImageFileAndThumb(msg)
	return fid, name
}

func extractImageFileAndThumb(msg *tgMessage) (fileID, thumbID, fileName string) {
	if msg == nil {
		return "", "", ""
	}
	if len(msg.Photo) > 0 {
		full := msg.Photo[len(msg.Photo)-1]
		thumb := msg.Photo[0]
		for _, p := range msg.Photo {
			if p.Width >= 320 || p.Height >= 320 {
				thumb = p
				break
			}
		}
		return full.FileID, thumb.FileID, fmt.Sprintf("photo_%d.jpg", msg.MessageID)
	}
	if msg.Document != nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(msg.Document.MimeType)), "image/") {
		name := strings.TrimSpace(msg.Document.FileName)
		if name == "" {
			name = fmt.Sprintf("image_%d.png", msg.MessageID)
		}
		return msg.Document.FileID, "", name
	}
	return "", "", ""
}

func (s *TelegramMediaBotService) isGroupTriggered(msg *tgMessage, rawText string, botID int64, botUsername string, isCmd bool) (bool, string) {
	if msg.Chat.Type == "private" {
		return true, strings.TrimSpace(rawText)
	}
	if isCmd {
		return true, strings.TrimSpace(rawText)
	}
	if msg.ReplyToMessage != nil && msg.ReplyToMessage.From != nil && botID > 0 && msg.ReplyToMessage.From.ID == botID {
		return true, strings.TrimSpace(rawText)
	}
	if botUsername != "" {
		mention := "@" + strings.ToLower(botUsername)
		lower := strings.ToLower(rawText)
		if idx := strings.Index(lower, mention); idx >= 0 {
			cleaned := strings.TrimSpace(rawText[:idx] + " " + rawText[idx+len(mention):])
			return true, cleaned
		}
	}
	return false, ""
}

func (s *TelegramMediaBotService) handleMessage(ctx context.Context, client *tgClient, msg *tgMessage) {
	if msg.From == nil || msg.From.IsBot {
		return
	}
	chatID := msg.Chat.ID
	userID := msg.From.ID
	chatType := msg.Chat.Type
	cfg := s.currentConfig()
	botID, botUsername := s.botIdentity()
	isAdmin := s.isAdminUser(cfg, userID)

	rawText := msg.Text
	if rawText == "" {
		rawText = msg.Caption
	}
	cmd, args, isCmd, forOther := s.parseCommand(rawText, botUsername)
	if forOther {
		return
	}

	// /id works for everyone in private chat and for admins anywhere.
	if isCmd && cmd == "id" && (chatType == "private" || isAdmin || s.isAuthorized(cfg, chatID, chatType, userID)) {
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, fmt.Sprintf(
			"🆔 你的用户 ID：<code>%d</code>\n💬 当前会话 ID：<code>%d</code>（%s）",
			userID, chatID, tgEsc(chatType),
		), nil)
		return
	}
	// Admin can always allow/revoke current group even before it is whitelisted.
	if isCmd && isAdmin && (cmd == "allowgroup" || cmd == "revokegroup") {
		s.handleAdminWhitelistCmd(ctx, client, msg, cmd, args)
		return
	}

	if !s.isAuthorized(cfg, chatID, chatType, userID) {
		if chatType == "private" {
			_, _ = client.sendMessage(ctx, chatID, msg.MessageID, fmt.Sprintf(
				"🔒 暂无使用权限。\n你的 Telegram ID：<code>%d</code>\n请发送给管理员添加白名单。",
				userID,
			), nil)
		}
		return
	}

	if msg.MediaGroupID != "" {
		if fileID, thumbID, _ := extractImageFileAndThumb(msg); fileID != "" {
			s.bufferAlbumPhoto(ctx, client, msg, fileID, thumbID)
			return
		}
	}

	triggered, cleanedText := s.isGroupTriggered(msg, rawText, botID, botUsername, isCmd)
	if !triggered && msg.ReplyToMessage != nil && s.isPendingJumpPrompt(chatID, userID, msg.ReplyToMessage.MessageID) {
		triggered = true
		cleanedText = strings.TrimSpace(rawText)
	}
	if !triggered {
		return
	}

	if isCmd {
		s.clearPendingJump(ctx, client, chatID, userID)
		s.dispatchCommand(ctx, client, msg, cmd, args, isAdmin)
		return
	}

	fileID, thumbID, fileName := extractImageFileAndThumb(msg)
	if fileID == "" && s.tryHandlePendingJump(ctx, client, msg, cleanedText, isAdmin) {
		return
	}
	prompt := strings.TrimSpace(cleanedText)
	if fileID != "" && prompt == "" {
		added := false
		st := s.updateChatState(ctx, chatID, func(st *tgChatState) {
			if added = len(st.StagedRefs)+len(st.PresetKeys) < imageStudioMaxRefs; added {
				st.StagedRefs = append(st.StagedRefs, tgStagedRef{Label: fileName, FileID: fileID, ThumbFileID: thumbID})
			}
		})
		if !added {
			_, _ = client.sendMessage(ctx, chatID, msg.MessageID, fmt.Sprintf("最多暂存 %d 张参考图，请先发送提示词或 /clearrefs。", imageStudioMaxRefs), nil)
			return
		}
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID,
			fmt.Sprintf("📎 已暂存为 <b>图%d</b>，直接发送提示词即可生成。", len(st.StagedRefs)+len(st.PresetKeys)),
			&tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{
				{{Text: "👁️ 查看参考图", CallbackData: "tg:rf:0"}, {Text: "🗑️ 清空参考图", CallbackData: "tg:clrref"}},
				{{Text: "⚙️ 参数设置", CallbackData: "tg:s:m"}},
			}},
		)
		return
	}

	var extraFileIDs []string
	if fileID != "" {
		extraFileIDs = append(extraFileIDs, fileID)
	}
	if prompt == "" {
		return
	}
	s.startGeneration(ctx, client, msg, "", prompt, extraFileIDs, nil, isAdmin)
}

func (s *TelegramMediaBotService) bufferAlbumPhoto(ctx context.Context, client *tgClient, msg *tgMessage, fileID, thumbID string) {
	key := fmt.Sprintf("%d:%s", msg.Chat.ID, msg.MediaGroupID)
	s.albumMu.Lock()
	buf, exists := s.albums[key]
	if !exists {
		buf = &tgAlbumBuffer{
			chatID:   msg.Chat.ID,
			chatType: msg.Chat.Type,
			userID:   msg.From.ID,
			firstMsg: msg,
		}
		s.albums[key] = buf
	}
	if len(buf.fileIDs) < imageStudioMaxRefs {
		buf.fileIDs = append(buf.fileIDs, fileID)
		buf.thumbIDs = append(buf.thumbIDs, thumbID)
	}
	if strings.TrimSpace(msg.Caption) != "" && buf.caption == "" {
		buf.caption = msg.Caption
	}
	if buf.timer != nil {
		buf.timer.Stop()
	}
	buf.timer = time.AfterFunc(tgAlbumDebounce, func() {
		s.albumMu.Lock()
		flushed := s.albums[key]
		delete(s.albums, key)
		s.albumMu.Unlock()
		if flushed == nil || ctx.Err() != nil {
			return
		}
		s.flushAlbum(ctx, client, flushed)
	})
	s.albumMu.Unlock()
}

func (s *TelegramMediaBotService) flushAlbum(ctx context.Context, client *tgClient, buf *tgAlbumBuffer) {
	cfg := s.currentConfig()
	isAdmin := s.isAdminUser(cfg, buf.userID)
	botID, botUsername := s.botIdentity()
	cmd, args, isCmd, forOther := s.parseCommand(buf.caption, botUsername)
	if forOther {
		return
	}
	triggered, cleaned := s.isGroupTriggered(buf.firstMsg, buf.caption, botID, botUsername, isCmd)
	if !triggered {
		return
	}
	if isCmd && (cmd == "image" || cmd == "draw" || cmd == "gen" || cmd == "video") {
		forceMode := imageStudioMediaImage
		if cmd == "video" {
			forceMode = imageStudioMediaVideo
		}
		if args == "" {
			_, _ = client.sendMessage(ctx, buf.chatID, buf.firstMsg.MessageID, "请在命令后附上提示词。", nil)
			return
		}
		s.startGeneration(ctx, client, buf.firstMsg, forceMode, args, buf.fileIDs, nil, isAdmin)
		return
	}
	prompt := strings.TrimSpace(cleaned)
	if prompt == "" {
		added := 0
		st := s.updateChatState(ctx, buf.chatID, func(st *tgChatState) {
			for i, fid := range buf.fileIDs {
				if len(st.StagedRefs)+len(st.PresetKeys) >= imageStudioMaxRefs {
					break
				}
				tid := ""
				if i < len(buf.thumbIDs) {
					tid = buf.thumbIDs[i]
				}
				st.StagedRefs = append(st.StagedRefs, tgStagedRef{Label: fmt.Sprintf("album_%d.jpg", i+1), FileID: fid, ThumbFileID: tid})
				added++
			}
		})
		total := len(st.StagedRefs) + len(st.PresetKeys)
		if added == 0 {
			_, _ = client.sendMessage(ctx, buf.chatID, buf.firstMsg.MessageID, fmt.Sprintf("最多暂存 %d 张参考图，请先发送提示词或 /clearrefs。", imageStudioMaxRefs), nil)
			return
		}
		_, _ = client.sendMessage(ctx, buf.chatID, buf.firstMsg.MessageID,
			fmt.Sprintf("📎 已暂存相册 <b>%d</b> 张参考图，按顺序为 <b>图%d</b> 至 <b>图%d</b>，直接发送提示词即可生成。", added, total-added+1, total),
			&tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{
				{{Text: "👁️ 查看参考图", CallbackData: "tg:rf:0"}, {Text: "🗑️ 清空参考图", CallbackData: "tg:clrref"}},
				{{Text: "⚙️ 参数设置", CallbackData: "tg:s:m"}},
			}},
		)
		return
	}
	s.startGeneration(ctx, client, buf.firstMsg, "", prompt, buf.fileIDs, nil, isAdmin)
}

func (s *TelegramMediaBotService) dispatchCommand(ctx context.Context, client *tgClient, msg *tgMessage, cmd, args string, isAdmin bool) {
	chatID := msg.Chat.ID
	fileID, _ := extractImageFileID(msg)
	var extraFileIDs []string
	if fileID != "" {
		extraFileIDs = append(extraFileIDs, fileID)
	}
	switch cmd {
	case "start", "help":
		s.sendHelp(ctx, client, msg, isAdmin)
	case "settings", "s":
		text, kb := s.renderSettingsMain(ctx, chatID, isAdmin)
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, text, kb)
	case "mode":
		st := s.getChatState(ctx, chatID)
		target := strings.ToLower(strings.TrimSpace(args))
		if target == "video" || target == "vid" || target == "视频" {
			st.MediaType = imageStudioMediaVideo
		} else if target == "image" || target == "img" || target == "图片" {
			st.MediaType = imageStudioMediaImage
		} else if st.MediaType == imageStudioMediaImage {
			st.MediaType = imageStudioMediaVideo
		} else {
			st.MediaType = imageStudioMediaImage
		}
		s.applyModeDefaults(ctx, st, isAdmin)
		s.saveChatState(ctx, chatID, st)
		label := "🖼️ 图片"
		if st.MediaType == imageStudioMediaVideo {
			label = "🎬 视频"
		}
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, fmt.Sprintf("已切换为 <b>%s</b> 模式。", label), nil)
	case "model":
		s.handleModelCommand(ctx, client, msg, args, isAdmin)
	case "image", "draw", "gen":
		if strings.TrimSpace(args) == "" {
			_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "用法：<code>/image 一只坐在窗边的橘猫</code>", nil)
			return
		}
		s.startGeneration(ctx, client, msg, imageStudioMediaImage, args, extraFileIDs, nil, isAdmin)
	case "video":
		if strings.TrimSpace(args) == "" {
			_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "用法：<code>/video 日落海面缓慢推进的镜头</code>", nil)
			return
		}
		s.startGeneration(ctx, client, msg, imageStudioMediaVideo, args, extraFileIDs, nil, isAdmin)
	case "new":
		s.startNewSession(ctx, client, chatID, msg.MessageID, 0, false)
	case "rename":
		s.handleRenameCommand(ctx, client, msg, args)
	case "sessions":
		s.showSessionsPanel(ctx, client, chatID, 0, msg.MessageID, false, msg.Chat.Type, isAdmin, parseTGPageArg(args), false)
	case "history":
		st := s.getChatState(ctx, chatID)
		if st.ActiveSessionID <= 0 {
			_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "当前没有活跃会话，请发送 /sessions 选择一个历史会话。", &tgInlineKeyboard{
				InlineKeyboard: [][]tgInlineButton{{{Text: "📂 历史会话", CallbackData: "tg:ss:0"}}},
			})
			return
		}
		if !s.canAccessSession(st, msg.Chat.Type, isAdmin, st.ActiveSessionID) {
			_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "🔒 无权查看当前会话。", nil)
			return
		}
		if !s.launchSessionReplay(ctx, client, chatID, st.ActiveSessionID, 0, isAdmin) {
			_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "⏳ 正在同步历史记录，请稍候…", nil)
		}
	case "presets", "preset":
		s.showPresetsPanel(ctx, client, chatID, 0, msg.MessageID, false, isAdmin, parseTGPageArg(args), "")
	case "refs", "ref":
		s.showRefsPanel(ctx, client, chatID, 0, msg.MessageID, false, isAdmin, parseTGPageArg(args))
	case "savepreset":
		s.handleSavePresetCommand(ctx, client, msg, args, isAdmin)
	case "clearrefs":
		st := s.getChatState(ctx, chatID)
		st.StagedRefs = nil
		st.PresetKeys = nil
		s.saveChatState(ctx, chatID, st)
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "🗑️ 已清空所有暂存参考图与已选预设。", nil)
	case "gallery":
		s.showGalleryPanel(ctx, client, chatID, 0, msg.MessageID, false, msg.Chat.Type, isAdmin, parseTGPageArg(args))
	case "allow", "revoke", "allowgroup", "revokegroup", "users":
		if !isAdmin {
			_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "🔒 仅管理员可执行该命令。", nil)
			return
		}
		s.handleAdminWhitelistCmd(ctx, client, msg, cmd, args)
	default:
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "未知命令，发送 /help 查看可用指令。", nil)
	}
}

func (s *TelegramMediaBotService) sendHelp(ctx context.Context, client *tgClient, msg *tgMessage, isAdmin bool) {
	var b strings.Builder
	b.WriteString("<b>🎨 媒体生成站 Telegram Bot</b>\n\n")
	b.WriteString("• 私聊直接发文字即可生成；发图+配文、多图相册或回复旧图即可垫图 / 改图 / 图生视频。\n")
	b.WriteString("• 仅发图片不带文字会先暂存为参考图，随后发文字一起提交。\n")
	b.WriteString("• 群聊中请使用命令（如 <code>/image</code>、<code>/video</code>）、@机器人 或回复机器人消息。\n\n")
	b.WriteString("<b>常用命令</b>\n")
	b.WriteString("<code>/settings</code> — 按钮调整全部参数\n")
	b.WriteString("<code>/image 提示词</code> · <code>/video 提示词</code> — 快速生图 / 生视频\n")
	b.WriteString("<code>/mode</code> — 切换图片 / 视频\n")
	b.WriteString("<code>/model 模型名</code> — 自定义模型（<code>auto</code> 清除）\n")
	b.WriteString("<code>/new</code> · <code>/sessions</code> · <code>/history</code> · <code>/rename 标题</code> — 会话与历史同步\n")
	b.WriteString("<code>/presets</code> · <code>/refs</code> · <code>/clearrefs</code> — 预设与参考图预览\n")
	b.WriteString("<code>/gallery [页码]</code> — 浏览可视媒体画廊（多页可点页码跳转）\n")
	b.WriteString("<code>/id</code> — 查看你的 ID 与群组 ID\n")
	if isAdmin {
		b.WriteString("\n<b>管理员命令</b>\n")
		b.WriteString("<code>/allow 用户ID</code> · <code>/revoke 用户ID</code>\n")
		b.WriteString("<code>/allowgroup [群ID]</code> · <code>/revokegroup [群ID]</code>\n")
		b.WriteString("<code>/users</code> — 查看白名单与状态\n")
		b.WriteString("<code>/savepreset 名称</code> — 回复图片存为预设\n")
	}
	kb := &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{
		{{Text: "⚙️ 参数设置", CallbackData: "tg:s:m"}, {Text: "🆕 新会话", CallbackData: "tg:new"}},
		{{Text: "📂 历史会话", CallbackData: "tg:ss:0"}, {Text: "🖼️ 媒体画廊", CallbackData: "tg:g:0"}},
		{{Text: "⭐ 预设参考图", CallbackData: "tg:pr:0"}, {Text: "📎 当前参考图", CallbackData: "tg:rf:0"}},
	}}
	_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, b.String(), kb)
}

func (s *TelegramMediaBotService) handleModelCommand(ctx context.Context, client *tgClient, msg *tgMessage, args string, isAdmin bool) {
	val := strings.TrimSpace(args)
	st := s.getChatState(ctx, msg.Chat.ID)
	if val == "" {
		cur := st.CustomModel
		if cur == "" {
			cur = st.Model
		}
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, fmt.Sprintf("当前模型：<code>%s</code>\n用法：<code>/model 模型名</code> 或 <code>/model auto</code>", tgEsc(cur)), nil)
		return
	}
	if strings.EqualFold(val, "auto") || strings.EqualFold(val, "reset") || val == "-" {
		st.CustomModel = ""
		s.saveChatState(ctx, msg.Chat.ID, st)
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "✅ 已清除自定义模型覆盖。", nil)
		return
	}
	cfg := s.currentConfig()
	if !isAdmin && len(cfg.AllowedModels) > 0 && !slices.Contains(cfg.AllowedModels, val) {
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "🔒 该模型不在管理员允许列表中，请在 /settings 里选择。", nil)
		return
	}
	st.CustomModel = val
	s.saveChatState(ctx, msg.Chat.ID, st)
	_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, fmt.Sprintf("✅ 已设置模型为 <code>%s</code>。", tgEsc(val)), nil)
}

func (s *TelegramMediaBotService) handleRenameCommand(ctx context.Context, client *tgClient, msg *tgMessage, args string) {
	title := strings.TrimSpace(args)
	if title == "" {
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "用法：<code>/rename 新标题</code>", nil)
		return
	}
	st := s.getChatState(ctx, msg.Chat.ID)
	if st.ActiveSessionID <= 0 {
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "当前没有活跃会话，请先生成一次。", nil)
		return
	}
	if _, err := s.studioSvc.UpdateSession(ctx, st.ActiveSessionID, &title, nil); err != nil {
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "❌ 重命名失败："+tgEsc(err.Error()), nil)
		return
	}
	_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, fmt.Sprintf("✅ 会话已重命名为：<b>%s</b>", tgEsc(title)), nil)
}

func (s *TelegramMediaBotService) handleSavePresetCommand(ctx context.Context, client *tgClient, msg *tgMessage, args string, isAdmin bool) {
	if !isAdmin {
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "🔒 仅管理员可保存预设参考图。", nil)
		return
	}
	name := strings.TrimSpace(args)
	var localKey string
	var fileID string
	if msg.ReplyToMessage != nil {
		if keys := s.lookupMsgAssets(msg.Chat.ID, msg.ReplyToMessage.MessageID); len(keys) > 0 {
			localKey = keys[0]
		} else {
			fileID, _ = extractImageFileID(msg.ReplyToMessage)
		}
	}
	if localKey == "" && fileID == "" {
		fileID, _ = extractImageFileID(msg)
	}
	if localKey == "" && fileID == "" {
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "请回复一张图片（或带图发送）并输入：<code>/savepreset 预设名</code>", nil)
		return
	}
	in := ImageStudioCreatePresetInput{Name: name, LocalKey: localKey}
	if localKey == "" {
		data, fname, err := client.downloadFile(ctx, fileID)
		if err != nil {
			_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "❌ 下载图片失败："+tgEsc(err.Error()), nil)
			return
		}
		if in.Name == "" {
			in.Name = fname
		}
		in.DataURL = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(data)
	}
	preset, err := s.studioSvc.CreatePreset(ctx, s.resolveActorUserID(ctx), in)
	if err != nil {
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "❌ 保存预设失败："+tgEsc(err.Error()), nil)
		return
	}
	_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, fmt.Sprintf("⭐ 已保存预设：<b>%s</b>（#%d）", tgEsc(preset.Name), preset.ID), nil)
}

func (s *TelegramMediaBotService) handleAdminWhitelistCmd(ctx context.Context, client *tgClient, msg *tgMessage, cmd, args string) {
	cfg := s.currentConfig()
	if cmd == "users" {
		_, username := s.botIdentity()
		text := fmt.Sprintf(
			"<b>📋 TG Bot 权限列表</b>\n\nBot：<code>@%s</code>\n管理员：<code>%v</code>\n白名单用户：<code>%v</code>\n允许群组：<code>%v</code>\n允许分组（非管理员）：<code>%v</code>",
			tgEsc(username), cfg.AdminUserIDs, cfg.AllowedUserIDs, cfg.AllowedChatIDs, cfg.AllowedGroupIDs,
		)
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, text, nil)
		return
	}
	var targetID int64
	if strings.TrimSpace(args) != "" {
		parsed, err := strconv.ParseInt(strings.TrimSpace(args), 10, 64)
		if err != nil || parsed == 0 {
			_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "❌ 请输入有效的数字 ID。", nil)
			return
		}
		targetID = parsed
	} else if cmd == "allowgroup" || cmd == "revokegroup" {
		if msg.Chat.Type == "private" {
			_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "私聊请指定群 ID，或在目标群内直接发送该命令。", nil)
			return
		}
		targetID = msg.Chat.ID
	} else {
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, fmt.Sprintf("用法：<code>/%s 123456789</code>", cmd), nil)
		return
	}

	switch cmd {
	case "allow":
		cfg.AllowedUserIDs = dedupeInt64(append(slices.Clone(cfg.AllowedUserIDs), targetID), false)
	case "revoke":
		cfg.AllowedUserIDs = removeInt64(cfg.AllowedUserIDs, targetID)
	case "allowgroup":
		cfg.AllowedChatIDs = dedupeInt64(append(slices.Clone(cfg.AllowedChatIDs), targetID), true)
	case "revokegroup":
		cfg.AllowedChatIDs = removeInt64(cfg.AllowedChatIDs, targetID)
	}
	if err := s.saveConfigToRepo(ctx, cfg); err != nil {
		_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, "❌ 保存失败："+tgEsc(err.Error()), nil)
		return
	}
	s.mu.Lock()
	s.botCfg = cfg
	s.mu.Unlock()
	_, _ = client.sendMessage(ctx, msg.Chat.ID, msg.MessageID, fmt.Sprintf("✅ 已执行 <code>/%s %d</code>。", cmd, targetID), nil)
}

func removeInt64(in []int64, target int64) []int64 {
	out := make([]int64, 0, len(in))
	for _, v := range in {
		if v != target {
			out = append(out, v)
		}
	}
	return out
}

func (s *TelegramMediaBotService) scopedCatalog(ctx context.Context, mediaType string, isAdmin bool) ([]ImageStudioCatalogGroup, []ImageStudioCatalogAccount, error) {
	cat, err := s.studioSvc.GetCatalog(ctx)
	if err != nil {
		return nil, nil, err
	}
	cfg := s.currentConfig()
	isVideo := mediaType == imageStudioMediaVideo
	groups := make([]ImageStudioCatalogGroup, 0, len(cat.Groups))
	for _, g := range cat.Groups {
		if isVideo && !g.SupportsVideo && len(g.VideoModels) == 0 {
			continue
		}
		if !isAdmin && len(cfg.AllowedGroupIDs) > 0 && !slices.Contains(cfg.AllowedGroupIDs, g.ID) {
			continue
		}
		cp := g
		if !isAdmin && len(cfg.AllowedModels) > 0 {
			cp.Models = filterStrings(cp.Models, cfg.AllowedModels)
			cp.VideoModels = filterStrings(cp.VideoModels, cfg.AllowedModels)
		}
		groups = append(groups, cp)
	}
	var accounts []ImageStudioCatalogAccount
	if isAdmin {
		for _, a := range cat.Accounts {
			if isVideo && !a.SupportsVideo && len(a.VideoModels) == 0 {
				continue
			}
			accounts = append(accounts, a)
		}
	}
	return groups, accounts, nil
}

func filterStrings(in, allow []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		if slices.Contains(allow, v) {
			out = append(out, v)
		}
	}
	return out
}

func (s *TelegramMediaBotService) resolveTargetAndModels(ctx context.Context, st *tgChatState, isAdmin bool) (groups []ImageStudioCatalogGroup, accounts []ImageStudioCatalogAccount, models []string, targetLabel string, err error) {
	groups, accounts, err = s.scopedCatalog(ctx, st.MediaType, isAdmin)
	if err != nil {
		return
	}
	if !isAdmin {
		st.RouteMode = imageStudioRouteGroup
		st.AccountID = nil
	}
	isVideo := st.MediaType == imageStudioMediaVideo
	if st.RouteMode == imageStudioRouteAccount {
		var cur *ImageStudioCatalogAccount
		for i := range accounts {
			if st.AccountID != nil && accounts[i].ID == *st.AccountID {
				cur = &accounts[i]
				break
			}
		}
		if cur == nil && len(accounts) > 0 {
			cur = &accounts[0]
			id := cur.ID
			st.AccountID = &id
		}
		if cur != nil {
			targetLabel = fmt.Sprintf("账号: %s", cur.Name)
			if isVideo {
				models = cur.VideoModels
			} else {
				models = cur.Models
			}
		}
	} else {
		var cur *ImageStudioCatalogGroup
		for i := range groups {
			if st.GroupID != nil && groups[i].ID == *st.GroupID {
				cur = &groups[i]
				break
			}
		}
		if cur == nil && len(groups) > 0 {
			cur = &groups[0]
			id := cur.ID
			st.GroupID = &id
		}
		if cur != nil {
			targetLabel = fmt.Sprintf("分组: %s", cur.Name)
			if isVideo {
				models = cur.VideoModels
			} else {
				models = cur.Models
			}
		}
	}
	if st.CustomModel == "" && (st.Model == "" || (len(models) > 0 && !slices.Contains(models, st.Model))) {
		if len(models) > 0 {
			st.Model = models[0]
		}
	}
	if targetLabel == "" {
		targetLabel = "未配置可用目标"
	}
	return
}

func (s *TelegramMediaBotService) applyModeDefaults(ctx context.Context, st *tgChatState, isAdmin bool) {
	cfg := s.currentConfig()
	st.CustomModel = ""
	if st.MediaType == imageStudioMediaVideo {
		if st.AspectRatio == "1:1" || st.AspectRatio == "auto" {
			st.AspectRatio = "16:9"
		}
		st.ImageSize = normalizeStudioVideoResolution(st.ImageSize)
		if cfg.DefaultVideoGroupID != nil {
			id := *cfg.DefaultVideoGroupID
			st.GroupID = &id
		}
		if cfg.DefaultVideoModel != "" {
			st.Model = cfg.DefaultVideoModel
		}
	} else {
		st.ImageSize = normalizeStudioImageSize(st.ImageSize)
		if cfg.DefaultGroupID != nil {
			id := *cfg.DefaultGroupID
			st.GroupID = &id
		}
		if cfg.DefaultModel != "" {
			st.Model = cfg.DefaultModel
		}
	}
	_, _, _, _, _ = s.resolveTargetAndModels(ctx, st, isAdmin)
}

func (s *TelegramMediaBotService) effectiveTGModel(st *tgChatState) string {
	if strings.TrimSpace(st.CustomModel) != "" {
		return strings.TrimSpace(st.CustomModel)
	}
	return strings.TrimSpace(st.Model)
}

func (s *TelegramMediaBotService) startGeneration(ctx context.Context, client *tgClient, msg *tgMessage, forceMode, prompt string, extraFileIDs, explicitRefKeys []string, isAdmin bool) {
	chatID := msg.Chat.ID
	st := s.getChatState(ctx, chatID)
	if forceMode != "" && forceMode != st.MediaType {
		st.MediaType = forceMode
		s.applyModeDefaults(ctx, st, isAdmin)
	}
	_, _, _, targetLabel, err := s.resolveTargetAndModels(ctx, st, isAdmin)
	if err != nil {
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "❌ 读取目录失败："+tgEsc(err.Error()), nil)
		return
	}
	if st.RouteMode == imageStudioRouteGroup && st.GroupID == nil {
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "❌ 当前没有可用的分组，请联系管理员配置。", nil)
		return
	}
	if st.RouteMode == imageStudioRouteAccount && st.AccountID == nil {
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "❌ 当前没有可用的账号。", nil)
		return
	}
	model := s.effectiveTGModel(st)
	if model == "" {
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "❌ 请先在 /settings 选择模型，或使用 <code>/model 模型名</code> 指定。", nil)
		return
	}
	cfg := s.currentConfig()
	if !isAdmin && len(cfg.AllowedModels) > 0 && !slices.Contains(cfg.AllowedModels, model) {
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "🔒 当前模型不在允许列表中，请打开 /settings 重新选择。", nil)
		return
	}

	// Save the resolved settings before the slow downloads below, so finishing
	// does not overwrite buttons pressed or photos staged in the meantime.
	s.saveChatState(ctx, chatID, st)
	submitted := slices.Clone(st.StagedRefs)

	// Same order as the /refs panel, so its numbers match "图N" in the prompt.
	var refs []ImageStudioReferenceInput
	addKey := func(k string) {
		if k != "" && len(refs) < imageStudioMaxRefs && !slices.ContainsFunc(refs, func(r ImageStudioReferenceInput) bool { return r.AssetKey == k }) {
			refs = append(refs, ImageStudioReferenceInput{AssetKey: k})
		}
	}
	downloadAndAdd := func(fid, label string) error {
		if len(refs) >= imageStudioMaxRefs {
			return nil
		}
		data, fname, dErr := client.downloadFile(ctx, fid)
		if dErr != nil {
			return dErr
		}
		if label == "" {
			label = fname
		}
		refs = append(refs, ImageStudioReferenceInput{
			Label:   label,
			DataURL: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(data),
		})
		return nil
	}

	if len(explicitRefKeys) > 0 {
		for _, k := range explicitRefKeys {
			addKey(k)
		}
	} else {
		if msg.ReplyToMessage != nil {
			if keys := s.lookupMsgAssets(chatID, msg.ReplyToMessage.MessageID); len(keys) > 0 {
				addKey(keys[0])
			} else if rFid, rName := extractImageFileID(msg.ReplyToMessage); rFid != "" {
				_ = downloadAndAdd(rFid, rName)
			}
		}
		if cfg.AllowUserPresets || isAdmin {
			for _, pk := range st.PresetKeys {
				addKey(pk)
			}
		}
		for _, sr := range st.StagedRefs {
			if sr.LocalKey != "" {
				addKey(sr.LocalKey)
			} else if sr.FileID != "" {
				if dErr := downloadAndAdd(sr.FileID, sr.Label); dErr != nil {
					_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "❌ 下载参考图失败："+tgEsc(dErr.Error()), nil)
					return
				}
			}
		}
		for i, fid := range extraFileIDs {
			if dErr := downloadAndAdd(fid, fmt.Sprintf("ref_%d.jpg", i+1)); dErr != nil {
				_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "❌ 下载参考图失败："+tgEsc(dErr.Error()), nil)
				return
			}
		}
	}

	isVideo := st.MediaType == imageStudioMediaVideo
	genIn := ImageStudioGenerateInput{
		SessionID:     st.ActiveSessionID,
		MediaType:     st.MediaType,
		Prompt:        strings.TrimSpace(prompt),
		RouteMode:     st.RouteMode,
		GroupID:       st.GroupID,
		AccountID:     st.AccountID,
		Model:         model,
		AspectRatio:   st.AspectRatio,
		ImageSize:     st.ImageSize,
		Duration:      st.VideoDuration,
		InputFidelity: st.InputFidelity,
		Count:         st.ImageCount,
		MultiTurn:     st.MultiTurn && !isVideo,
		References:    refs,
	}
	res, err := s.studioSvc.Generate(ctx, s.resolveActorUserID(ctx), genIn)
	if err != nil {
		_, _ = client.sendMessage(ctx, chatID, msg.MessageID, "❌ 提交生成失败："+tgEsc(err.Error()), nil)
		return
	}

	st = s.updateChatState(ctx, chatID, func(latest *tgChatState) {
		s.trackSession(latest, res.Session.ID)
		if len(explicitRefKeys) > 0 {
			return // A retry reuses its own references; keep what is staged.
		}
		// Photos staged while this request was being submitted belong to the next one.
		latest.StagedRefs = slices.DeleteFunc(latest.StagedRefs, func(r tgStagedRef) bool { return slices.Contains(submitted, r) })
	})

	spec := formatTGSpec(res.Turn)
	modeText := "🖼️ 图片"
	waitHint := ""
	if isVideo {
		modeText = "🎬 视频"
		waitHint = "\n预计耗时 1–5 分钟，请稍候…"
	}
	if len(res.Turn.ReferenceAssets) > 1 {
		names := make([]string, len(res.Turn.ReferenceAssets))
		for i, ref := range res.Turn.ReferenceAssets {
			names[i] = fmt.Sprintf("图%d %s", i+1, tgEsc(tgCleanInlineText(ref.Label, 16)))
		}
		waitHint = "\n参考图：" + strings.Join(names, " · ") + waitHint
	}
	statusText := fmt.Sprintf("⏳ 正在生成%s…\n模型：<code>%s</code>\n规格：<code>%s</code>\n路由：%s%s",
		modeText, tgEsc(res.Turn.Model), tgEsc(spec), tgEsc(targetLabel), waitHint)
	statusMsg, _ := client.sendMessage(ctx, chatID, msg.MessageID, statusText, &tgInlineKeyboard{
		InlineKeyboard: [][]tgInlineButton{{{Text: "❌ 取消生成", CallbackData: fmt.Sprintf("tg:c:%d", res.Turn.ID)}}},
	})
	var statusMsgID int64
	if statusMsg != nil {
		statusMsgID = statusMsg.MessageID
	}
	s.beginWatchTurn(res.Turn.ID)
	go s.watchTurnAndDeliver(ctx, client, chatID, msg.MessageID, statusMsgID, res.Turn.ID, st.DeliveryMode, isAdmin)
}

func (s *TelegramMediaBotService) watchTurnAndDeliver(ctx context.Context, client *tgClient, chatID, replyToID, statusMsgID, turnID int64, deliveryMode string, isAdmin bool) {
	defer s.endWatchTurn(turnID)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	lastAction := time.Time{}
	for {
		turn, err := s.studioSvc.GetTurn(ctx, turnID)
		if err != nil {
			if statusMsgID > 0 {
				_ = client.editMessageText(ctx, chatID, statusMsgID, "❌ 查询任务失败："+tgEsc(err.Error()), nil)
			}
			return
		}
		if turn.Status == imageStudioStatusRunning {
			if time.Since(lastAction) >= 6*time.Second {
				action := "upload_photo"
				if turn.MediaType == imageStudioMediaVideo {
					action = "upload_video"
				}
				client.sendChatAction(ctx, chatID, action)
				lastAction = time.Now()
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue
			}
		}
		if statusMsgID > 0 && turn.Status == imageStudioStatusSucceeded {
			client.deleteMessage(ctx, chatID, statusMsgID)
		}
		if turn.Status != imageStudioStatusSucceeded {
			if s.endWatchTurn(turn.ID) {
				return
			}
			kb := tgTurnRetryKB(turn.ID, turn.Prompt)
			msgText := "🛑 已取消生成。"
			if !isStudioTurnCancelled(turn) {
				errText := strings.TrimSpace(turn.ErrorMessage)
				if errText == "" {
					errText = "生成失败"
				}
				msgText = "❌ " + tgEsc(errText)
			}
			if statusMsgID > 0 {
				_ = client.editMessageText(ctx, chatID, statusMsgID, msgText, kb)
			} else {
				_, _ = client.sendMessage(ctx, chatID, replyToID, msgText, kb)
			}
			return
		}
		s.deliverTurnOutputs(ctx, client, chatID, replyToID, turn, deliveryMode, isAdmin)
		return
	}
}

func (s *TelegramMediaBotService) deliverTurnOutputs(ctx context.Context, client *tgClient, chatID, replyToID int64, turn *ImageStudioTurn, deliveryMode string, isAdmin bool) {
	if len(turn.OutputAssets) == 0 {
		_, _ = client.sendMessage(ctx, chatID, replyToID, "⚠️ 上游未返回任何媒体文件。", nil)
		return
	}
	caption := fmt.Sprintf("<code>%s</code> · <code>%s</code> · %.1fs",
		tgEsc(turn.Model), tgEsc(formatTGSpec(turn)), float64(turn.LatencyMs)/1000)
	if turn.ResponseText != "" {
		caption += "\n" + tgEsc(truncateStudioRunes(turn.ResponseText, 400))
	}

	if turn.MediaType == imageStudioMediaVideo || isStudioVideoMime(turn.OutputAssets[0].MimeType) {
		asset := turn.OutputAssets[0]
		vidRow := tgAppendCopyPromptButton([]tgInlineButton{
			{Text: "🔄 重新生成", CallbackData: fmt.Sprintf("tg:r:%d", turn.ID)},
		}, turn.ID, turn.Prompt)
		vidRow = append(vidRow, tgInlineButton{Text: "🗑️ 删除", CallbackData: fmt.Sprintf("tg:d:%d", turn.ID)})
		kb := &tgInlineKeyboard{InlineKeyboard: [][]tgInlineButton{vidRow}}
		fullPath, _, sizeBytes, err := s.studioSvc.ReadLocalAsset(asset.LocalKey)
		if err == nil && sizeBytes <= telegramMaxUploadBytes {
			sent, sErr := client.sendFile(ctx, "sendVideo", "video", chatID, replyToID, fullPath, caption, map[string]string{"supports_streaming": "true"}, kb)
			if sErr == nil {
				if sent != nil {
					s.recordMsgAssets(chatID, sent.MessageID, []string{asset.LocalKey})
				}
				return
			}
			logger.LegacyPrintf("service.telegram_media_bot", "sendVideo failed turn=%d: %v", turn.ID, sErr)
		}
		link := s.buildExternalAssetLink(asset)
		msgText := fmt.Sprintf("🎬 视频已生成（%.1f MB，超出 Telegram 50MB 直传限制或上传失败）\n%s", float64(sizeBytes)/(1024*1024), caption)
		if link != "" {
			msgText += fmt.Sprintf("\n\n<a href=\"%s\">⬇️ 下载视频</a>", tgEsc(link))
		}
		_, _ = client.sendMessage(ctx, chatID, replyToID, msgText, kb)
		return
	}

	if len(turn.OutputAssets) == 1 {
		asset := turn.OutputAssets[0]
		kb := tgSingleImageActionKB(turn.ID, 0, turn.Prompt, isAdmin)

		fullPath, _, sizeBytes, err := s.studioSvc.ReadLocalAsset(asset.LocalKey)
		if err != nil {
			_, _ = client.sendMessage(ctx, chatID, replyToID, "❌ 读取生成文件失败："+tgEsc(err.Error()), nil)
			return
		}
		sendDocOnly := deliveryMode == tgDeliveryDocument || sizeBytes > telegramMaxPhotoBytes
		if !sendDocOnly {
			sent, sErr := client.sendFile(ctx, "sendPhoto", "photo", chatID, replyToID, fullPath, caption, nil, kb)
			if sErr == nil && sent != nil {
				s.recordMsgAssets(chatID, sent.MessageID, []string{asset.LocalKey})
			} else if sErr != nil {
				sendDocOnly = true
			}
		}
		if sendDocOnly && sizeBytes <= telegramMaxUploadBytes {
			sent, _ := client.sendFile(ctx, "sendDocument", "document", chatID, replyToID, fullPath, caption, nil, kb)
			if sent != nil {
				s.recordMsgAssets(chatID, sent.MessageID, []string{asset.LocalKey})
			}
		} else if deliveryMode == tgDeliveryBoth && sizeBytes <= telegramMaxUploadBytes {
			_, _ = client.sendFile(ctx, "sendDocument", "document", chatID, replyToID, fullPath, "", nil, nil)
		}
		return
	}

	var photoPaths []string
	var keys []string
	for _, a := range turn.OutputAssets {
		if fp, _, sz, err := s.studioSvc.ReadLocalAsset(a.LocalKey); err == nil {
			if preview := s.resolvePreviewPhotoPath(a.LocalKey, fp, sz); preview != "" {
				photoPaths = append(photoPaths, preview)
				keys = append(keys, a.LocalKey)
			}
		}
	}
	if len(photoPaths) > 0 && deliveryMode != tgDeliveryDocument {
		if msgs, err := client.sendMediaGroup(ctx, chatID, replyToID, "photo", photoPaths, caption); err == nil {
			for i, m := range msgs {
				if i < len(keys) {
					s.recordMsgAssets(chatID, m.MessageID, []string{keys[i]})
				}
			}
		}
	}
	if deliveryMode == tgDeliveryDocument || deliveryMode == tgDeliveryBoth || len(photoPaths) == 0 {
		for _, a := range turn.OutputAssets {
			if fp, _, sz, err := s.studioSvc.ReadLocalAsset(a.LocalKey); err == nil && sz <= telegramMaxUploadBytes {
				if sent, err := client.sendFile(ctx, "sendDocument", "document", chatID, replyToID, fp, "", nil, nil); err == nil && sent != nil {
					s.recordMsgAssets(chatID, sent.MessageID, []string{a.LocalKey})
				}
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
	}, turn.ID, turn.Prompt)
	actionRow = append(actionRow, tgInlineButton{Text: "🗑️ 删除本轮", CallbackData: fmt.Sprintf("tg:d:%d", turn.ID)})
	rows := [][]tgInlineButton{origRow, refRow, actionRow}
	_, _ = client.sendMessage(ctx, chatID, replyToID, fmt.Sprintf("✅ 已生成 <b>%d</b> 张图片（%s）", len(turn.OutputAssets), caption), &tgInlineKeyboard{InlineKeyboard: rows})
}

func (s *TelegramMediaBotService) buildExternalAssetLink(asset ImageStudioAsset) string {
	u := s.studioSvc.SignAssetPublicURL(asset)
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		return u
	}
	base := s.currentConfig().PublicBaseURL
	if base == "" {
		return ""
	}
	return base + u
}

func parseTGPageArg(args string) int {
	fields := strings.Fields(args)
	if len(fields) == 0 {
		return 0
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil || n < 1 {
		return 0
	}
	return n - 1
}

func formatTGSpec(turn *ImageStudioTurn) string {
	base := fmt.Sprintf("%s · %s", turn.AspectRatio, turn.ImageSize)
	if turn.MediaType == imageStudioMediaVideo && turn.Duration > 0 {
		return fmt.Sprintf("%s · %ds", base, turn.Duration)
	}
	if turn.RequestedCount > 1 {
		return fmt.Sprintf("%s · %dx", base, turn.RequestedCount)
	}
	return base
}
