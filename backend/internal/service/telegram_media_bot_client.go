package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	telegramAPIBaseURL        = "https://api.telegram.org"
	telegramMaxDownloadBytes  = 20 << 20
	telegramMaxPhotoBytes     = 10 << 20
	telegramMaxUploadBytes    = 50 << 20
	telegramPollTimeoutSecond = 30
	telegramMaxCopyTextUTF16  = 256
)

type tgClient struct {
	token      string
	apiBase    string
	httpClient *http.Client
	pollClient *http.Client
}

func newTGClient(token, proxyURL string) (*tgClient, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if raw := strings.TrimSpace(proxyURL); raw != "" {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5" && u.Scheme != "socks5h") || u.Host == "" {
			return nil, fmt.Errorf("invalid proxy_url: expected http(s):// or socks5(h)://")
		}
		transport.Proxy = http.ProxyURL(u)
	}
	return &tgClient{
		token:      strings.TrimSpace(token),
		apiBase:    telegramAPIBaseURL,
		httpClient: &http.Client{Transport: transport, Timeout: 2 * time.Minute},
		pollClient: &http.Client{Transport: transport, Timeout: time.Duration(telegramPollTimeoutSecond+20) * time.Second},
	}, nil
}

type tgAPIResponse struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
	ErrorCode   int             `json:"error_code"`
}

type tgUser struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

type tgChat struct {
	ID    int64  `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
}

type tgPhotoSize struct {
	FileID   string `json:"file_id"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	FileSize int64  `json:"file_size"`
}

type tgDocument struct {
	FileID   string `json:"file_id"`
	FileName string `json:"file_name"`
	MimeType string `json:"mime_type"`
	FileSize int64  `json:"file_size"`
}

type tgMessage struct {
	MessageID      int64         `json:"message_id"`
	From           *tgUser       `json:"from"`
	Chat           tgChat        `json:"chat"`
	Text           string        `json:"text"`
	Caption        string        `json:"caption"`
	Photo          []tgPhotoSize `json:"photo"`
	Document       *tgDocument   `json:"document"`
	Video          *tgDocument   `json:"video"`
	MediaGroupID   string        `json:"media_group_id"`
	ReplyToMessage *tgMessage    `json:"reply_to_message"`
}

func (m *tgMessage) hasMedia() bool {
	return m != nil && (len(m.Photo) > 0 || m.Video != nil || m.Document != nil)
}

type tgCallbackQuery struct {
	ID      string     `json:"id"`
	From    tgUser     `json:"from"`
	Message *tgMessage `json:"message"`
	Data    string     `json:"data"`
}

type tgUpdate struct {
	UpdateID      int64            `json:"update_id"`
	Message       *tgMessage       `json:"message"`
	CallbackQuery *tgCallbackQuery `json:"callback_query"`
}

type tgCopyTextButton struct {
	Text string `json:"text"`
}

type tgForceReply struct {
	ForceReply            bool   `json:"force_reply"`
	InputFieldPlaceholder string `json:"input_field_placeholder,omitempty"`
	Selective             bool   `json:"selective,omitempty"`
}

type tgInlineButton struct {
	Text         string            `json:"text"`
	CallbackData string            `json:"callback_data,omitempty"`
	URL          string            `json:"url,omitempty"`
	CopyText     *tgCopyTextButton `json:"copy_text,omitempty"`
}

type tgInlineKeyboard struct {
	InlineKeyboard [][]tgInlineButton `json:"inline_keyboard"`
}

type tgBotCommand struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

type tgFile struct {
	FileID   string `json:"file_id"`
	FileSize int64  `json:"file_size"`
	FilePath string `json:"file_path"`
}

func (c *tgClient) callJSON(ctx context.Context, client *http.Client, method string, payload any, out any) error {
	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(raw)
	}
	endpoint := fmt.Sprintf("%s/bot%s/%s", c.apiBase, c.token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bodyReader)
	if err != nil {
		return err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return err
	}
	var apiResp tgAPIResponse
	if err := json.Unmarshal(data, &apiResp); err != nil {
		return fmt.Errorf("telegram %s status %d: %s", method, resp.StatusCode, truncateStudioRunes(string(data), 200))
	}
	if !apiResp.OK {
		return fmt.Errorf("telegram %s error %d: %s", method, apiResp.ErrorCode, apiResp.Description)
	}
	if out != nil && len(apiResp.Result) > 0 {
		return json.Unmarshal(apiResp.Result, out)
	}
	return nil
}

func (c *tgClient) callMultipart(ctx context.Context, method string, fields map[string]string, fileField, fileName string, fileReader io.Reader, out any) error {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		if v != "" {
			_ = w.WriteField(k, v)
		}
	}
	if fileField != "" && fileReader != nil {
		part, err := w.CreateFormFile(fileField, fileName)
		if err != nil {
			return err
		}
		if _, err := io.Copy(part, fileReader); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	endpoint := fmt.Sprintf("%s/bot%s/%s", c.apiBase, c.token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return err
	}
	var apiResp tgAPIResponse
	if err := json.Unmarshal(data, &apiResp); err != nil {
		return fmt.Errorf("telegram %s status %d: %s", method, resp.StatusCode, truncateStudioRunes(string(data), 200))
	}
	if !apiResp.OK {
		return fmt.Errorf("telegram %s error %d: %s", method, apiResp.ErrorCode, apiResp.Description)
	}
	if out != nil && len(apiResp.Result) > 0 {
		return json.Unmarshal(apiResp.Result, out)
	}
	return nil
}

func (c *tgClient) getMe(ctx context.Context) (*tgUser, error) {
	var u tgUser
	if err := c.callJSON(ctx, c.httpClient, "getMe", nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (c *tgClient) setMyCommands(ctx context.Context, cmds []tgBotCommand) error {
	return c.callJSON(ctx, c.httpClient, "setMyCommands", map[string]any{"commands": cmds}, nil)
}

func (c *tgClient) getUpdates(ctx context.Context, offset int64) ([]tgUpdate, error) {
	var updates []tgUpdate
	payload := map[string]any{
		"offset":          offset,
		"timeout":         telegramPollTimeoutSecond,
		"allowed_updates": []string{"message", "callback_query"},
	}
	if err := c.callJSON(ctx, c.pollClient, "getUpdates", payload, &updates); err != nil {
		return nil, err
	}
	return updates, nil
}

func (c *tgClient) downloadFile(ctx context.Context, fileID string) ([]byte, string, error) {
	var f tgFile
	if err := c.callJSON(ctx, c.httpClient, "getFile", map[string]any{"file_id": fileID}, &f); err != nil {
		return nil, "", err
	}
	if f.FilePath == "" {
		return nil, "", fmt.Errorf("telegram file path empty")
	}
	if f.FileSize > telegramMaxDownloadBytes {
		return nil, "", fmt.Errorf("file exceeds 20MB Telegram download limit")
	}
	dlURL := fmt.Sprintf("%s/file/bot%s/%s", c.apiBase, c.token, strings.TrimLeft(f.FilePath, "/"))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dlURL, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return nil, "", fmt.Errorf("telegram file download returned %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, telegramMaxDownloadBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > telegramMaxDownloadBytes {
		return nil, "", fmt.Errorf("file exceeds 20MB Telegram download limit")
	}
	return data, filepath.Base(f.FilePath), nil
}

func (c *tgClient) sendMessage(ctx context.Context, chatID, replyTo int64, text string, kb *tgInlineKeyboard) (*tgMessage, error) {
	var markup any
	if kb != nil {
		markup = kb
	}
	return c.sendMessageWithMarkup(ctx, chatID, replyTo, text, markup)
}

func (c *tgClient) sendForceReply(ctx context.Context, chatID, replyTo int64, text, placeholder string, selective bool) (*tgMessage, error) {
	return c.sendMessageWithMarkup(ctx, chatID, replyTo, text, &tgForceReply{
		ForceReply:            true,
		InputFieldPlaceholder: truncateStudioRunes(placeholder, 64),
		Selective:             selective,
	})
}

func (c *tgClient) sendMessageWithMarkup(ctx context.Context, chatID, replyTo int64, text string, replyMarkup any) (*tgMessage, error) {
	payload := map[string]any{
		"chat_id":    chatID,
		"text":       truncateStudioRunes(text, 4000),
		"parse_mode": "HTML",
	}
	if replyTo > 0 {
		payload["reply_parameters"] = map[string]any{"message_id": replyTo, "allow_sending_without_reply": true}
	}
	if replyMarkup != nil {
		payload["reply_markup"] = replyMarkup
	}
	var msg tgMessage
	if err := c.callJSON(ctx, c.httpClient, "sendMessage", payload, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func (c *tgClient) editMessageText(ctx context.Context, chatID, messageID int64, text string, kb *tgInlineKeyboard) error {
	payload := map[string]any{
		"chat_id":    chatID,
		"message_id": messageID,
		"text":       truncateStudioRunes(text, 4000),
		"parse_mode": "HTML",
	}
	if kb != nil {
		payload["reply_markup"] = kb
	}
	err := c.callJSON(ctx, c.httpClient, "editMessageText", payload, nil)
	if err != nil && strings.Contains(err.Error(), "message is not modified") {
		return nil
	}
	return err
}

func (c *tgClient) editMessageCaption(ctx context.Context, chatID, messageID int64, caption string, kb *tgInlineKeyboard) error {
	payload := map[string]any{
		"chat_id":    chatID,
		"message_id": messageID,
		"caption":    truncateStudioRunes(caption, 1024),
		"parse_mode": "HTML",
	}
	if kb != nil {
		payload["reply_markup"] = kb
	}
	err := c.callJSON(ctx, c.httpClient, "editMessageCaption", payload, nil)
	if err != nil && strings.Contains(err.Error(), "message is not modified") {
		return nil
	}
	return err
}

func (c *tgClient) deleteMessage(ctx context.Context, chatID, messageID int64) {
	_ = c.callJSON(ctx, c.httpClient, "deleteMessage", map[string]any{"chat_id": chatID, "message_id": messageID}, nil)
}

func (c *tgClient) answerCallback(ctx context.Context, callbackID, text string, alert bool) {
	payload := map[string]any{"callback_query_id": callbackID}
	if text != "" {
		payload["text"] = truncateStudioRunes(text, 180)
	}
	if alert {
		payload["show_alert"] = true
	}
	_ = c.callJSON(ctx, c.httpClient, "answerCallbackQuery", payload, nil)
}

func (c *tgClient) sendChatAction(ctx context.Context, chatID int64, action string) {
	_ = c.callJSON(ctx, c.httpClient, "sendChatAction", map[string]any{"chat_id": chatID, "action": action}, nil)
}

func (c *tgClient) sendFile(ctx context.Context, method, field string, chatID, replyTo int64, filePath, caption string, extra map[string]string, kb *tgInlineKeyboard) (*tgMessage, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	fields := map[string]string{
		"chat_id":    strconv.FormatInt(chatID, 10),
		"parse_mode": "HTML",
	}
	if caption != "" {
		fields["caption"] = truncateStudioRunes(caption, 1000)
	}
	if replyTo > 0 {
		fields["reply_parameters"] = fmt.Sprintf(`{"message_id":%d,"allow_sending_without_reply":true}`, replyTo)
	}
	for k, v := range extra {
		fields[k] = v
	}
	if kb != nil {
		if raw, mErr := json.Marshal(kb); mErr == nil {
			fields["reply_markup"] = string(raw)
		}
	}
	var msg tgMessage
	if err := c.callMultipart(ctx, method, fields, field, filepath.Base(filePath), f, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func (c *tgClient) sendMediaBytes(ctx context.Context, method, field string, chatID, replyTo int64, fileName string, data []byte, caption string, extra map[string]string, kb *tgInlineKeyboard) (*tgMessage, error) {
	fields := map[string]string{
		"chat_id":    strconv.FormatInt(chatID, 10),
		"parse_mode": "HTML",
	}
	if caption != "" {
		fields["caption"] = truncateStudioRunes(caption, 1024)
	}
	if replyTo > 0 {
		fields["reply_parameters"] = fmt.Sprintf(`{"message_id":%d,"allow_sending_without_reply":true}`, replyTo)
	}
	for k, v := range extra {
		fields[k] = v
	}
	if kb != nil {
		if raw, mErr := json.Marshal(kb); mErr == nil {
			fields["reply_markup"] = string(raw)
		}
	}
	var msg tgMessage
	if err := c.callMultipart(ctx, method, fields, field, fileName, bytes.NewReader(data), &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func (c *tgClient) editMessageMediaReader(ctx context.Context, chatID, messageID int64, mediaType, fileName string, r io.Reader, caption string, extra map[string]any, kb *tgInlineKeyboard) (*tgMessage, error) {
	media := map[string]any{
		"type":  mediaType,
		"media": "attach://media",
	}
	if caption != "" {
		media["caption"] = truncateStudioRunes(caption, 1024)
		media["parse_mode"] = "HTML"
	}
	for k, v := range extra {
		media[k] = v
	}
	mediaJSON, err := json.Marshal(media)
	if err != nil {
		return nil, err
	}
	fields := map[string]string{
		"chat_id":    strconv.FormatInt(chatID, 10),
		"message_id": strconv.FormatInt(messageID, 10),
		"media":      string(mediaJSON),
	}
	if kb != nil {
		if raw, mErr := json.Marshal(kb); mErr == nil {
			fields["reply_markup"] = string(raw)
		}
	}
	var msg tgMessage
	if err := c.callMultipart(ctx, "editMessageMedia", fields, "media", fileName, r, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func (c *tgClient) editMessageMediaBytes(ctx context.Context, chatID, messageID int64, mediaType, fileName string, data []byte, caption string, extra map[string]any, kb *tgInlineKeyboard) (*tgMessage, error) {
	return c.editMessageMediaReader(ctx, chatID, messageID, mediaType, fileName, bytes.NewReader(data), caption, extra, kb)
}

func (c *tgClient) editMessageMediaFile(ctx context.Context, chatID, messageID int64, mediaType, filePath, caption string, extra map[string]any, kb *tgInlineKeyboard) (*tgMessage, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return c.editMessageMediaReader(ctx, chatID, messageID, mediaType, filepath.Base(filePath), f, caption, extra, kb)
}

type tgMediaGroupItem struct {
	Type     string // "photo" or "video"
	FilePath string
	FileID   string
	FileName string
	Bytes    []byte
	Caption  string
}

func (c *tgClient) sendMediaGroupItems(ctx context.Context, chatID, replyTo int64, entries []tgMediaGroupItem) ([]tgMessage, error) {
	valid := make([]tgMediaGroupItem, 0, len(entries))
	for _, it := range entries {
		if len(it.Bytes) > 0 || it.FilePath != "" || it.FileID != "" {
			valid = append(valid, it)
		}
	}
	if len(valid) == 0 {
		return nil, nil
	}
	entries = valid
	var all []tgMessage
	for start := 0; start < len(entries); start += 10 {
		end := min(start+10, len(entries))
		chunk := entries[start:end]
		curReply := int64(0)
		if start == 0 {
			curReply = replyTo
		}
		if len(chunk) == 1 {
			it := chunk[0]
			method, field := "sendPhoto", "photo"
			var extra map[string]string
			if it.Type == "video" {
				method, field = "sendVideo", "video"
				extra = map[string]string{"supports_streaming": "true"}
			}
			var (
				msg *tgMessage
				err error
			)
			if len(it.Bytes) > 0 {
				name := it.FileName
				if name == "" {
					name = "media.jpg"
				}
				msg, err = c.sendMediaBytes(ctx, method, field, chatID, curReply, name, it.Bytes, it.Caption, extra, nil)
			} else if it.FilePath != "" {
				msg, err = c.sendFile(ctx, method, field, chatID, curReply, it.FilePath, it.Caption, extra, nil)
			} else if it.FileID != "" {
				payload := map[string]any{
					"chat_id":    chatID,
					field:        it.FileID,
					"parse_mode": "HTML",
				}
				if it.Caption != "" {
					payload["caption"] = truncateStudioRunes(it.Caption, 1024)
				}
				if curReply > 0 {
					payload["reply_parameters"] = map[string]any{"message_id": curReply, "allow_sending_without_reply": true}
				}
				var m tgMessage
				if err = c.callJSON(ctx, c.httpClient, method, payload, &m); err == nil {
					msg = &m
				}
			}
			if err != nil {
				return all, err
			}
			if msg != nil {
				all = append(all, *msg)
			}
			continue
		}

		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		_ = w.WriteField("chat_id", strconv.FormatInt(chatID, 10))
		if curReply > 0 {
			_ = w.WriteField("reply_parameters", fmt.Sprintf(`{"message_id":%d,"allow_sending_without_reply":true}`, curReply))
		}
		items := make([]map[string]any, 0, len(chunk))
		for i, it := range chunk {
			mt := it.Type
			if mt == "" {
				mt = "photo"
			}
			item := map[string]any{"type": mt}
			if mt == "video" {
				item["supports_streaming"] = true
			}
			if it.Caption != "" {
				item["caption"] = truncateStudioRunes(it.Caption, 1024)
				item["parse_mode"] = "HTML"
			}
			if len(it.Bytes) > 0 || it.FilePath != "" {
				attach := fmt.Sprintf("file%d", i)
				item["media"] = "attach://" + attach
				name := it.FileName
				if name == "" && it.FilePath != "" {
					name = filepath.Base(it.FilePath)
				}
				if name == "" {
					name = attach + ".jpg"
				}
				part, pErr := w.CreateFormFile(attach, name)
				if pErr != nil {
					return all, pErr
				}
				if len(it.Bytes) > 0 {
					if _, cErr := part.Write(it.Bytes); cErr != nil {
						return all, cErr
					}
				} else {
					f, err := os.Open(it.FilePath)
					if err != nil {
						return all, err
					}
					_, cErr := io.Copy(part, f)
					_ = f.Close()
					if cErr != nil {
						return all, cErr
					}
				}
			} else if it.FileID != "" {
				item["media"] = it.FileID
			} else {
				continue
			}
			items = append(items, item)
		}
		if len(items) == 0 {
			continue
		}
		mediaJSON, err := json.Marshal(items)
		if err != nil {
			return all, err
		}
		_ = w.WriteField("media", string(mediaJSON))
		if err := w.Close(); err != nil {
			return all, err
		}
		endpoint := fmt.Sprintf("%s/bot%s/sendMediaGroup", c.apiBase, c.token)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
		if err != nil {
			return all, err
		}
		req.Header.Set("Content-Type", w.FormDataContentType())
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return all, err
		}
		data, rErr := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		_ = resp.Body.Close()
		if rErr != nil {
			return all, rErr
		}
		var apiResp tgAPIResponse
		if err := json.Unmarshal(data, &apiResp); err != nil {
			return all, fmt.Errorf("telegram sendMediaGroup status %d", resp.StatusCode)
		}
		if !apiResp.OK {
			return all, fmt.Errorf("telegram sendMediaGroup error %d: %s", apiResp.ErrorCode, apiResp.Description)
		}
		var msgs []tgMessage
		if err := json.Unmarshal(apiResp.Result, &msgs); err != nil {
			return all, err
		}
		all = append(all, msgs...)
	}
	return all, nil
}

func (c *tgClient) sendMediaGroup(ctx context.Context, chatID, replyTo int64, mediaType string, filePaths []string, caption string) ([]tgMessage, error) {
	entries := make([]tgMediaGroupItem, 0, len(filePaths))
	for i, p := range filePaths {
		it := tgMediaGroupItem{Type: mediaType, FilePath: p}
		if i == 0 {
			it.Caption = caption
		}
		entries = append(entries, it)
	}
	return c.sendMediaGroupItems(ctx, chatID, replyTo, entries)
}
