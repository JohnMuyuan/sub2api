package admin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGroupHandler_AccountsAndBulkUpdateRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	stub := newStubAdminService()
	h := NewGroupHandler(stub, nil, nil)
	r := gin.New()
	r.POST("/groups", h.Create)
	r.POST("/groups/bulk-update", h.BulkUpdate)
	r.POST("/groups/:id/accounts", h.AddAccounts)
	r.POST("/groups/:id/accounts/remove", h.RemoveAccounts)
	r.DELETE("/groups/:id/accounts/:account_id", h.RemoveAccount)

	t.Run("create group passes explicit account_ids", func(t *testing.T) {
		body := `{"name":"g1","platform":"openai","rate_multiplier":1,"account_ids":[11,12]}`
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.NotEmpty(t, stub.createdGroups)
		require.Equal(t, []int64{11, 12}, stub.createdGroups[len(stub.createdGroups)-1].AccountIDs)
	})

	t.Run("add accounts to group", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/groups/5/accounts", bytes.NewBufferString(`{"account_ids":[1,2]}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var resp struct {
			Data struct {
				GroupID       int64 `json:"group_id"`
				AffectedCount int64 `json:"affected_count"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Equal(t, int64(5), resp.Data.GroupID)
		require.Equal(t, int64(2), resp.Data.AffectedCount)
	})

	t.Run("remove accounts batch and single", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/groups/5/accounts/remove", bytes.NewBufferString(`{"account_ids":[1,2]}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		wSingle := httptest.NewRecorder()
		reqSingle := httptest.NewRequest(http.MethodDelete, "/groups/5/accounts/9", nil)
		r.ServeHTTP(wSingle, reqSingle)
		require.Equal(t, http.StatusOK, wSingle.Code, wSingle.Body.String())
	})

	t.Run("bulk update groups", func(t *testing.T) {
		body := `{"group_ids":[1,2],"model_allowlist":{"mode":"replace","models":["gpt-5.4","gpt-*-codex"]},"add_account_ids":[7]}`
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/groups/bulk-update", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var resp struct {
			Data struct {
				Success int `json:"success"`
				Failed  int `json:"failed"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Equal(t, 2, resp.Data.Success)
		require.Equal(t, 0, resp.Data.Failed)
	})

	t.Run("bulk update rejected in simple mode", func(t *testing.T) {
		simpleHandler := NewGroupHandlerWithConfig(stub, nil, nil, &config.Config{RunMode: config.RunModeSimple})
		sr := gin.New()
		sr.POST("/groups/bulk-update", simpleHandler.BulkUpdate)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/groups/bulk-update", bytes.NewBufferString(`{"group_ids":[1],"model_allowlist":{"mode":"disable"}}`))
		req.Header.Set("Content-Type", "application/json")
		sr.ServeHTTP(w, req)
		require.Equal(t, http.StatusForbidden, w.Code)
	})
}
