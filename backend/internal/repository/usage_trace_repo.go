package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagetrace"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type usageTraceRepository struct {
	db *sql.DB
}

func NewUsageTraceRepository(db *sql.DB) service.UsageTraceRepository {
	return &usageTraceRepository{db: db}
}

func (r *usageTraceRepository) Save(ctx context.Context, rec *usagetrace.Record) error {
	if r == nil || r.db == nil || rec == nil {
		return nil
	}
	mediaJSON, _ := json.Marshal(rec.MediaAssets)
	if len(mediaJSON) == 0 {
		mediaJSON = []byte("[]")
	}
	inboundJSON := ensureValidJSONBytes(rec.InboundPayload, "{}")
	upReqJSON := ensureValidJSONBytes(rec.UpstreamRequest, "{}")
	upRespJSON := ensureValidJSONBytes(rec.UpstreamResponse, "{}")

	var usageLogID any
	if rec.UsageLogID > 0 {
		usageLogID = rec.UsageLogID
	}
	createdAt := rec.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO usage_request_traces (
			usage_log_id, request_id, api_key_id, user_id, account_id,
			model, upstream_model, inbound_endpoint, upstream_url, http_method,
			upstream_status, prompt, response_text,
			inbound_payload, upstream_request, upstream_response, media_assets, created_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13,
			$14::jsonb, $15::jsonb, $16::jsonb, $17::jsonb, $18
		)`,
		usageLogID,
		truncateTraceVarchar(rec.RequestID, 160),
		rec.APIKeyID,
		rec.UserID,
		rec.AccountID,
		truncateTraceVarchar(rec.Model, 160),
		truncateTraceVarchar(rec.UpstreamModel, 160),
		truncateTraceVarchar(rec.InboundEndpoint, 255),
		rec.UpstreamURL,
		truncateTraceVarchar(rec.HTTPMethod, 16),
		rec.UpstreamStatus,
		rec.Prompt,
		rec.ResponseText,
		string(inboundJSON),
		string(upReqJSON),
		string(upRespJSON),
		string(mediaJSON),
		createdAt,
	)
	return err
}

func (r *usageTraceRepository) FindByUsageLogOrRequest(ctx context.Context, usageLogID int64, requestID string, apiKeyID int64) (*usagetrace.Record, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	const selectCols = `
		usage_log_id, request_id, api_key_id, user_id, account_id,
		model, upstream_model, inbound_endpoint, upstream_url, http_method,
		upstream_status, prompt, response_text,
		inbound_payload, upstream_request, upstream_response, media_assets, created_at`

	scanRow := func(row *sql.Row) (*usagetrace.Record, error) {
		var (
			rec            usagetrace.Record
			uid            sql.NullInt64
			inBytes        []byte
			upReqBytes     []byte
			upRespBytes    []byte
			mediaBytes     []byte
		)
		err := row.Scan(
			&uid, &rec.RequestID, &rec.APIKeyID, &rec.UserID, &rec.AccountID,
			&rec.Model, &rec.UpstreamModel, &rec.InboundEndpoint, &rec.UpstreamURL, &rec.HTTPMethod,
			&rec.UpstreamStatus, &rec.Prompt, &rec.ResponseText,
			&inBytes, &upReqBytes, &upRespBytes, &mediaBytes, &rec.CreatedAt,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if uid.Valid {
			rec.UsageLogID = uid.Int64
		}
		rec.InboundPayload = ensureValidJSONBytes(inBytes, "{}")
		rec.UpstreamRequest = ensureValidJSONBytes(upReqBytes, "{}")
		rec.UpstreamResponse = ensureValidJSONBytes(upRespBytes, "{}")
		if len(mediaBytes) > 0 {
			_ = json.Unmarshal(mediaBytes, &rec.MediaAssets)
		}
		return &rec, nil
	}

	if usageLogID > 0 {
		rec, err := scanRow(r.db.QueryRowContext(ctx,
			`SELECT `+selectCols+` FROM usage_request_traces WHERE usage_log_id = $1 ORDER BY id DESC LIMIT 1`,
			usageLogID,
		))
		if err != nil || rec != nil {
			return rec, err
		}
	}

	reqID := strings.TrimSpace(requestID)
	if reqID == "" {
		return nil, nil
	}
	if apiKeyID > 0 {
		return scanRow(r.db.QueryRowContext(ctx,
			`SELECT `+selectCols+` FROM usage_request_traces WHERE request_id = $1 AND api_key_id = $2 ORDER BY id DESC LIMIT 1`,
			reqID, apiKeyID,
		))
	}
	return scanRow(r.db.QueryRowContext(ctx,
		`SELECT `+selectCols+` FROM usage_request_traces WHERE request_id = $1 ORDER BY id DESC LIMIT 1`,
		reqID,
	))
}

func (r *usageTraceRepository) PruneOlderThan(ctx context.Context, cutoff time.Time) ([]string, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	const pruneBatchLimit = 1000
	var traceKeys []string
	for {
		rows, err := r.db.QueryContext(ctx, `
			DELETE FROM usage_request_traces
			WHERE id IN (
				SELECT id FROM usage_request_traces
				WHERE created_at < $1
				ORDER BY id
				LIMIT $2
			)
			RETURNING media_assets`,
			cutoff, pruneBatchLimit,
		)
		if err != nil {
			return traceKeys, err
		}
		deleted := 0
		for rows.Next() {
			deleted++
			var mediaBytes []byte
			if scanErr := rows.Scan(&mediaBytes); scanErr != nil {
				continue
			}
			var assets []usagetrace.MediaAsset
			if json.Unmarshal(mediaBytes, &assets) == nil {
				for _, a := range assets {
					if strings.HasPrefix(a.LocalKey, "traces/") {
						traceKeys = append(traceKeys, a.LocalKey)
					}
				}
			}
		}
		rowErr := rows.Err()
		_ = rows.Close()
		if rowErr != nil {
			return traceKeys, rowErr
		}
		if deleted < pruneBatchLimit {
			break
		}
	}
	return traceKeys, nil
}

func truncateTraceVarchar(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}

func ensureValidJSONBytes(raw []byte, fallback string) json.RawMessage {
	if len(raw) == 0 || !json.Valid(raw) {
		return json.RawMessage(fallback)
	}
	return json.RawMessage(append([]byte(nil), raw...))
}
