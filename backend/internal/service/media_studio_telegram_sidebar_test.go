//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeSidebarHiddenItems(t *testing.T) {
	require.Equal(t, []string{"/admin/ops", "/admin/orders"}, NormalizeAdminSidebarHiddenItems([]string{
		" /admin/ops ", "/admin/settings", "", "/admin/ops", "/admin/orders",
	}))
	require.Equal(t, []string{"/purchase", "/lottery"}, NormalizeUserSidebarHiddenItems([]string{
		"/dashboard", "/login", "/purchase", "/purchase", "/lottery",
	}))
}

func TestStudioVideoHelpers(t *testing.T) {
	require.Equal(t, 5, normalizeStudioVideoDuration(0))
	require.Equal(t, 5, normalizeStudioVideoDuration(-3))
	require.Equal(t, 12, normalizeStudioVideoDuration(12))
	require.Equal(t, 30, normalizeStudioVideoDuration(99))

	require.Equal(t, "480p", normalizeStudioVideoResolution("480P"))
	require.Equal(t, "720p", normalizeStudioVideoResolution("1K"))
	require.Equal(t, "1080p", normalizeStudioVideoResolution("4K"))

	require.Equal(t, "1280x720", studioOpenAIVideoSize("16:9", "720p"))
	require.Equal(t, "720x1280", studioOpenAIVideoSize("9:16", "720p"))
	require.Equal(t, "1920x1080", studioOpenAIVideoSize("16:9", "1080p"))
	require.Equal(t, "480x480", studioOpenAIVideoSize("1:1", "480p"))

	require.True(t, looksLikeStudioVideoModel("sora-2"))
	require.True(t, looksLikeStudioVideoModel("grok-imagine-video-1.5"))
	require.True(t, looksLikeStudioVideoModel("veo-3.1-fast"))
	require.False(t, looksLikeStudioVideoModel("gpt-image-1.5"))
	require.False(t, looksLikeStudioVideoModel("gemini-3-pro-image"))

	body := []byte(`{"status":"completed","video":{"url":"https://cdn.example.com/out.mp4"}}`)
	require.Equal(t, "completed", extractStudioVideoStatus(body))
	require.Equal(t, "https://cdn.example.com/out.mp4", extractStudioVideoDownloadURL(body))
}

func TestTelegramMediaBotAuthAndTriggers(t *testing.T) {
	svc := NewTelegramMediaBotService(nil, nil, nil, nil, nil, nil)
	cfg := TelegramMediaBotConfig{
		AdminUserIDs:   []int64{100},
		AllowedUserIDs: []int64{200},
		AllowedChatIDs: []int64{-100999},
	}

	require.True(t, svc.isAuthorized(cfg, 100, "private", 100))
	require.True(t, svc.isAuthorized(cfg, 200, "private", 200))
	require.False(t, svc.isAuthorized(cfg, 300, "private", 300))
	require.True(t, svc.isAuthorized(cfg, -100999, "supergroup", 999))
	require.False(t, svc.isAuthorized(cfg, -100888, "supergroup", 999))
	require.True(t, svc.isAuthorized(cfg, -100888, "supergroup", 100))

	cmd, args, isCmd, forOther := svc.parseCommand("/video@MyBot sunset waves", "mybot")
	require.True(t, isCmd)
	require.False(t, forOther)
	require.Equal(t, "video", cmd)
	require.Equal(t, "sunset waves", args)

	_, _, isCmd, forOther = svc.parseCommand("/video@OtherBot hi", "mybot")
	require.True(t, isCmd)
	require.True(t, forOther)

	groupMsg := &tgMessage{Chat: tgChat{ID: -100999, Type: "supergroup"}}
	ok, _ := svc.isGroupTriggered(groupMsg, "just chatting", 777, "mybot", false)
	require.False(t, ok)

	ok, cleaned := svc.isGroupTriggered(groupMsg, "@MyBot draw a cat", 777, "mybot", false)
	require.True(t, ok)
	require.Equal(t, "draw a cat", cleaned)

	replyMsg := &tgMessage{
		Chat:           tgChat{ID: -100999, Type: "supergroup"},
		ReplyToMessage: &tgMessage{From: &tgUser{ID: 777}},
	}
	ok, cleaned = svc.isGroupTriggered(replyMsg, "make it sunny", 777, "mybot", false)
	require.True(t, ok)
	require.Equal(t, "make it sunny", cleaned)

	view, err := svc.GetConfigView(context.Background())
	require.NoError(t, err)
	require.False(t, view.Running)
	require.False(t, view.HasBotToken)
	require.Equal(t, "123456...wxyz", maskTelegramToken("123456:abcdef-wxyz"))
}
