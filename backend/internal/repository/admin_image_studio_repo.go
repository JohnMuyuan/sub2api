package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type adminImageStudioRepository struct {
	db *sql.DB
}

func NewAdminImageStudioRepository(db *sql.DB) service.AdminImageStudioRepository {
	return &adminImageStudioRepository{db: db}
}

func (r *adminImageStudioRepository) CreateSession(ctx context.Context, session *service.ImageStudioSession) (*service.ImageStudioSession, error) {
	const query = `
		INSERT INTO admin_image_studio_sessions
			(user_id, title, media_type, route_mode, group_id, account_id, model, aspect_ratio, image_size, duration, image_count, multi_turn)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at
	`
	out := *session
	if out.MediaType == "" {
		out.MediaType = "image"
	}
	err := r.db.QueryRowContext(
		ctx,
		query,
		out.UserID,
		out.Title,
		out.MediaType,
		out.RouteMode,
		out.GroupID,
		out.AccountID,
		out.Model,
		out.AspectRatio,
		out.ImageSize,
		out.Duration,
		out.ImageCount,
		out.MultiTurn,
	).Scan(&out.ID, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *adminImageStudioRepository) GetSession(ctx context.Context, id int64) (*service.ImageStudioSession, error) {
	const query = `
		SELECT
			s.id, s.user_id, s.title, s.media_type, s.route_mode, s.group_id, s.account_id,
			s.model, s.aspect_ratio, s.image_size, s.duration, s.image_count, s.multi_turn,
			s.created_at, s.updated_at,
			COALESCE(stats.turn_count, 0),
			COALESCE(stats.running_count, 0),
			COALESCE(stats.last_model, ''),
			COALESCE(stats.cover_assets, '[]'::jsonb)
		FROM admin_image_studio_sessions s
		LEFT JOIN LATERAL (
			SELECT
				COUNT(*)::int AS turn_count,
				COUNT(*) FILTER (WHERE t.status = 'running')::int AS running_count,
				(SELECT t2.model FROM admin_image_studio_turns t2 WHERE t2.session_id = s.id ORDER BY t2.id DESC LIMIT 1) AS last_model,
				(SELECT t3.output_assets FROM admin_image_studio_turns t3 WHERE t3.session_id = s.id AND jsonb_array_length(t3.output_assets) > 0 ORDER BY t3.id DESC LIMIT 1) AS cover_assets
			FROM admin_image_studio_turns t
			WHERE t.session_id = s.id
		) stats ON TRUE
		WHERE s.id = $1
	`
	return scanStudioSessionRow(r.db.QueryRowContext(ctx, query, id))
}

func escapeStudioILIKE(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "%%"
	}
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return "%" + s + "%"
}

func (r *adminImageStudioRepository) ListSessions(ctx context.Context, search string, limit int) ([]*service.ImageStudioSession, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	pattern := escapeStudioILIKE(search)
	const query = `
		SELECT
			s.id, s.user_id, s.title, s.media_type, s.route_mode, s.group_id, s.account_id,
			s.model, s.aspect_ratio, s.image_size, s.duration, s.image_count, s.multi_turn,
			s.created_at, s.updated_at,
			COALESCE(stats.turn_count, 0),
			COALESCE(stats.running_count, 0),
			COALESCE(stats.last_model, ''),
			COALESCE(stats.cover_assets, '[]'::jsonb)
		FROM admin_image_studio_sessions s
		LEFT JOIN LATERAL (
			SELECT
				COUNT(*)::int AS turn_count,
				COUNT(*) FILTER (WHERE t.status = 'running')::int AS running_count,
				(SELECT t2.model FROM admin_image_studio_turns t2 WHERE t2.session_id = s.id ORDER BY t2.id DESC LIMIT 1) AS last_model,
				(SELECT t3.output_assets FROM admin_image_studio_turns t3 WHERE t3.session_id = s.id AND jsonb_array_length(t3.output_assets) > 0 ORDER BY t3.id DESC LIMIT 1) AS cover_assets
			FROM admin_image_studio_turns t
			WHERE t.session_id = s.id
		) stats ON TRUE
		WHERE ($1 = '%%' OR s.title ILIKE $1 ESCAPE '\' OR EXISTS (
			SELECT 1 FROM admin_image_studio_turns tm
			WHERE tm.session_id = s.id AND (
				tm.prompt ILIKE $1 ESCAPE '\' OR
				tm.model ILIKE $1 ESCAPE '\' OR
				tm.account_name ILIKE $1 ESCAPE '\' OR
				tm.group_name ILIKE $1 ESCAPE '\'
			)
		))
		ORDER BY s.updated_at DESC, s.id DESC
		LIMIT $2
	`
	rows, err := r.db.QueryContext(ctx, query, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]*service.ImageStudioSession, 0)
	for rows.Next() {
		item, scanErr := scanStudioSessionRows(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *adminImageStudioRepository) UpdateSession(ctx context.Context, session *service.ImageStudioSession) (*service.ImageStudioSession, error) {
	const query = `
		UPDATE admin_image_studio_sessions
		SET title = $2,
			media_type = $3,
			route_mode = $4,
			group_id = $5,
			account_id = $6,
			model = $7,
			aspect_ratio = $8,
			image_size = $9,
			duration = $10,
			image_count = $11,
			multi_turn = $12,
			updated_at = NOW()
		WHERE id = $1
	`
	mediaType := session.MediaType
	if mediaType == "" {
		mediaType = "image"
	}
	res, err := r.db.ExecContext(
		ctx,
		query,
		session.ID,
		session.Title,
		mediaType,
		session.RouteMode,
		session.GroupID,
		session.AccountID,
		session.Model,
		session.AspectRatio,
		session.ImageSize,
		session.Duration,
		session.ImageCount,
		session.MultiTurn,
	)
	if err != nil {
		return nil, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, service.ErrImageStudioSessionNotFound
	}
	return r.GetSession(ctx, session.ID)
}

func (r *adminImageStudioRepository) DeleteSession(ctx context.Context, id int64) ([]service.ImageStudioAsset, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `DELETE FROM admin_image_studio_turns WHERE session_id = $1 RETURNING reference_assets, output_assets`, id)
	if err != nil {
		return nil, err
	}
	var assets []service.ImageStudioAsset
	for rows.Next() {
		var refRaw, outRaw []byte
		if scanErr := rows.Scan(&refRaw, &outRaw); scanErr != nil {
			_ = rows.Close()
			return nil, scanErr
		}
		var refs, outs []service.ImageStudioAsset
		_ = json.Unmarshal(refRaw, &refs)
		_ = json.Unmarshal(outRaw, &outs)
		assets = append(assets, refs...)
		assets = append(assets, outs...)
	}
	if rowErr := rows.Err(); rowErr != nil {
		_ = rows.Close()
		return nil, rowErr
	}
	_ = rows.Close()

	res, err := tx.ExecContext(ctx, `DELETE FROM admin_image_studio_sessions WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, service.ErrImageStudioSessionNotFound
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return assets, nil
}

func (r *adminImageStudioRepository) CreateTurn(ctx context.Context, turn *service.ImageStudioTurn) (*service.ImageStudioTurn, error) {
	refJSON, err := json.Marshal(nonNilStudioAssets(turn.ReferenceAssets))
	if err != nil {
		return nil, err
	}
	outJSON, err := json.Marshal(nonNilStudioAssets(turn.OutputAssets))
	if err != nil {
		return nil, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	const insertSQL = `
		INSERT INTO admin_image_studio_turns (
			session_id, user_id, media_type, prompt, model, upstream_model,
			route_mode, group_id, group_name, account_id, account_name, platform,
			aspect_ratio, image_size, duration, requested_count, status,
			response_text, error_message, latency_ms, reference_assets, output_assets
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17,
			$18, $19, $20, $21::jsonb, $22::jsonb
		)
		RETURNING id, created_at
	`
	saved := *turn
	if saved.MediaType == "" {
		saved.MediaType = "image"
	}
	saved.ReferenceAssets = nonNilStudioAssets(turn.ReferenceAssets)
	saved.OutputAssets = nonNilStudioAssets(turn.OutputAssets)
	err = tx.QueryRowContext(
		ctx,
		insertSQL,
		saved.SessionID,
		saved.UserID,
		saved.MediaType,
		saved.Prompt,
		saved.Model,
		saved.UpstreamModel,
		saved.RouteMode,
		saved.GroupID,
		saved.GroupName,
		saved.AccountID,
		saved.AccountName,
		saved.Platform,
		saved.AspectRatio,
		saved.ImageSize,
		saved.Duration,
		saved.RequestedCount,
		saved.Status,
		saved.ResponseText,
		saved.ErrorMessage,
		saved.LatencyMs,
		string(refJSON),
		string(outJSON),
	).Scan(&saved.ID, &saved.CreatedAt)
	if err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE admin_image_studio_sessions
		SET media_type = $2,
			route_mode = $3,
			group_id = $4,
			account_id = $5,
			model = $6,
			aspect_ratio = $7,
			image_size = $8,
			duration = $9,
			image_count = $10,
			updated_at = NOW()
		WHERE id = $1
	`, saved.SessionID, saved.MediaType, saved.RouteMode, saved.GroupID, saved.AccountID, saved.Model, saved.AspectRatio, saved.ImageSize, saved.Duration, saved.RequestedCount)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &saved, nil
}

func (r *adminImageStudioRepository) GetTurn(ctx context.Context, turnID int64) (*service.ImageStudioTurn, error) {
	const query = `
		SELECT
			id, session_id, user_id, media_type, prompt, model, upstream_model,
			route_mode, group_id, group_name, account_id, account_name, platform,
			aspect_ratio, image_size, duration, requested_count, status,
			response_text, error_message, latency_ms, reference_assets, output_assets, created_at
		FROM admin_image_studio_turns
		WHERE id = $1
	`
	turn, err := scanStudioTurn(r.db.QueryRowContext(ctx, query, turnID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return turn, err
}

func (r *adminImageStudioRepository) UpdateTurn(ctx context.Context, turn *service.ImageStudioTurn) (*service.ImageStudioTurn, error) {
	outJSON, err := json.Marshal(nonNilStudioAssets(turn.OutputAssets))
	if err != nil {
		return nil, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// During a rolling restart the new worker marks this turn failed while the
	// draining worker is still generating it; the real result replaces that.
	const updateSQL = `
		UPDATE admin_image_studio_turns
		SET upstream_model = $2,
			group_id = $3,
			group_name = $4,
			account_id = $5,
			account_name = $6,
			platform = $7,
			status = $8,
			response_text = $9,
			error_message = $10,
			latency_ms = $11,
			output_assets = $12::jsonb
		WHERE id = $1 AND (status = 'running' OR (status = 'failed' AND error_message = $13))
		RETURNING
			id, session_id, user_id, media_type, prompt, model, upstream_model,
			route_mode, group_id, group_name, account_id, account_name, platform,
			aspect_ratio, image_size, duration, requested_count, status,
			response_text, error_message, latency_ms, reference_assets, output_assets, created_at
	`
	updated, err := scanStudioTurn(tx.QueryRowContext(
		ctx,
		updateSQL,
		turn.ID,
		turn.UpstreamModel,
		turn.GroupID,
		turn.GroupName,
		turn.AccountID,
		turn.AccountName,
		turn.Platform,
		turn.Status,
		turn.ResponseText,
		turn.ErrorMessage,
		turn.LatencyMs,
		string(outJSON),
		service.ImageStudioRestartReason,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE admin_image_studio_sessions SET updated_at = NOW() WHERE id = $1`, updated.SessionID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *adminImageStudioRepository) FailRunningTurns(ctx context.Context, reason string) error {
	const query = `
		UPDATE admin_image_studio_turns
		SET status = 'failed',
			error_message = $1,
			latency_ms = GREATEST(0, (EXTRACT(EPOCH FROM (NOW() - created_at)) * 1000)::bigint)
		WHERE status = 'running'
	`
	_, err := r.db.ExecContext(ctx, query, reason)
	return err
}

func (r *adminImageStudioRepository) FailRunningTurnsBefore(ctx context.Context, reason string, before time.Time) error {
	const query = `
		UPDATE admin_image_studio_turns
		SET status = 'failed',
			error_message = $1,
			latency_ms = GREATEST(0, (EXTRACT(EPOCH FROM (NOW() - created_at)) * 1000)::bigint)
		WHERE status = 'running' AND created_at < $2
	`
	_, err := r.db.ExecContext(ctx, query, reason, before)
	return err
}

func (r *adminImageStudioRepository) ListTurnsBySession(ctx context.Context, sessionID int64) ([]*service.ImageStudioTurn, error) {
	const query = `
		SELECT
			id, session_id, user_id, media_type, prompt, model, upstream_model,
			route_mode, group_id, group_name, account_id, account_name, platform,
			aspect_ratio, image_size, duration, requested_count, status,
			response_text, error_message, latency_ms, reference_assets, output_assets, created_at
		FROM admin_image_studio_turns
		WHERE session_id = $1
		ORDER BY id ASC
	`
	rows, err := r.db.QueryContext(ctx, query, sessionID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	turns := make([]*service.ImageStudioTurn, 0)
	for rows.Next() {
		turn, scanErr := scanStudioTurn(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		turns = append(turns, turn)
	}
	return turns, rows.Err()
}

func (r *adminImageStudioRepository) DeleteTurn(ctx context.Context, turnID int64) ([]service.ImageStudioAsset, error) {
	var refRaw, outRaw []byte
	err := r.db.QueryRowContext(
		ctx,
		`DELETE FROM admin_image_studio_turns WHERE id = $1 RETURNING reference_assets, output_assets`,
		turnID,
	).Scan(&refRaw, &outRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrImageStudioTurnNotFound
	}
	if err != nil {
		return nil, err
	}
	var refs, outs []service.ImageStudioAsset
	_ = json.Unmarshal(refRaw, &refs)
	_ = json.Unmarshal(outRaw, &outs)
	return append(refs, outs...), nil
}

func (r *adminImageStudioRepository) ListGalleryTurns(ctx context.Context, search string, offset, limit int) ([]*service.ImageStudioGalleryTurnRow, int64, error) {
	if limit <= 0 || limit > 120 {
		limit = 60
	}
	if offset < 0 {
		offset = 0
	}
	pattern := escapeStudioILIKE(search)
	const countSQL = `
		SELECT COUNT(*)
		FROM admin_image_studio_turns t
		JOIN admin_image_studio_sessions s ON s.id = t.session_id
		WHERE t.status = 'succeeded'
			AND jsonb_array_length(t.output_assets) > 0
			AND ($1 = '%%' OR t.prompt ILIKE $1 ESCAPE '\' OR t.model ILIKE $1 ESCAPE '\' OR t.account_name ILIKE $1 ESCAPE '\' OR t.group_name ILIKE $1 ESCAPE '\' OR s.title ILIKE $1 ESCAPE '\')
	`
	var total int64
	if err := r.db.QueryRowContext(ctx, countSQL, pattern).Scan(&total); err != nil {
		return nil, 0, err
	}

	const listSQL = `
		SELECT
			t.id, t.session_id, s.title, t.user_id, t.media_type, t.prompt, t.model, t.upstream_model,
			t.route_mode, t.group_id, t.group_name, t.account_id, t.account_name, t.platform,
			t.aspect_ratio, t.image_size, t.duration, t.requested_count, t.status,
			t.response_text, t.error_message, t.latency_ms, t.reference_assets, t.output_assets, t.created_at
		FROM admin_image_studio_turns t
		JOIN admin_image_studio_sessions s ON s.id = t.session_id
		WHERE t.status = 'succeeded'
			AND jsonb_array_length(t.output_assets) > 0
			AND ($1 = '%%' OR t.prompt ILIKE $1 ESCAPE '\' OR t.model ILIKE $1 ESCAPE '\' OR t.account_name ILIKE $1 ESCAPE '\' OR t.group_name ILIKE $1 ESCAPE '\' OR s.title ILIKE $1 ESCAPE '\')
		ORDER BY t.created_at DESC, t.id DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, listSQL, pattern, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]*service.ImageStudioGalleryTurnRow, 0)
	for rows.Next() {
		var row service.ImageStudioGalleryTurnRow
		var refRaw, outRaw []byte
		err := rows.Scan(
			&row.Turn.ID,
			&row.Turn.SessionID,
			&row.SessionTitle,
			&row.Turn.UserID,
			&row.Turn.MediaType,
			&row.Turn.Prompt,
			&row.Turn.Model,
			&row.Turn.UpstreamModel,
			&row.Turn.RouteMode,
			&row.Turn.GroupID,
			&row.Turn.GroupName,
			&row.Turn.AccountID,
			&row.Turn.AccountName,
			&row.Turn.Platform,
			&row.Turn.AspectRatio,
			&row.Turn.ImageSize,
			&row.Turn.Duration,
			&row.Turn.RequestedCount,
			&row.Turn.Status,
			&row.Turn.ResponseText,
			&row.Turn.ErrorMessage,
			&row.Turn.LatencyMs,
			&refRaw,
			&outRaw,
			&row.Turn.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		_ = json.Unmarshal(refRaw, &row.Turn.ReferenceAssets)
		_ = json.Unmarshal(outRaw, &row.Turn.OutputAssets)
		items = append(items, &row)
	}
	return items, total, rows.Err()
}

func (r *adminImageStudioRepository) ListPresets(ctx context.Context) ([]*service.ImageStudioPreset, error) {
	const query = `
		SELECT id, user_id, name, asset_id, mime_type, size_bytes, local_key, remote_url, sha256, created_at, updated_at
		FROM admin_image_studio_presets
		ORDER BY updated_at DESC, id DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]*service.ImageStudioPreset, 0)
	for rows.Next() {
		item, scanErr := scanStudioPreset(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *adminImageStudioRepository) CreatePreset(ctx context.Context, preset *service.ImageStudioPreset) (*service.ImageStudioPreset, error) {
	const query = `
		INSERT INTO admin_image_studio_presets
			(user_id, name, asset_id, mime_type, size_bytes, local_key, remote_url, sha256)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`
	out := *preset
	err := r.db.QueryRowContext(
		ctx,
		query,
		out.UserID,
		out.Name,
		out.AssetID,
		out.MimeType,
		out.SizeBytes,
		out.LocalKey,
		out.RemoteURL,
		out.SHA256,
	).Scan(&out.ID, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *adminImageStudioRepository) UpdatePresetName(ctx context.Context, id int64, name string) (*service.ImageStudioPreset, error) {
	const query = `
		UPDATE admin_image_studio_presets
		SET name = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, user_id, name, asset_id, mime_type, size_bytes, local_key, remote_url, sha256, created_at, updated_at
	`
	item, err := scanStudioPreset(r.db.QueryRowContext(ctx, query, id, name))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrImageStudioPresetNotFound
	}
	return item, err
}

func (r *adminImageStudioRepository) DeletePreset(ctx context.Context, id int64) (*service.ImageStudioPreset, error) {
	const query = `
		DELETE FROM admin_image_studio_presets
		WHERE id = $1
		RETURNING id, user_id, name, asset_id, mime_type, size_bytes, local_key, remote_url, sha256, created_at, updated_at
	`
	item, err := scanStudioPreset(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrImageStudioPresetNotFound
	}
	return item, err
}

func (r *adminImageStudioRepository) FindPresetByLocalKey(ctx context.Context, localKey string) (*service.ImageStudioPreset, error) {
	const query = `
		SELECT id, user_id, name, asset_id, mime_type, size_bytes, local_key, remote_url, sha256, created_at, updated_at
		FROM admin_image_studio_presets
		WHERE local_key = $1
		ORDER BY id DESC
		LIMIT 1
	`
	item, err := scanStudioPreset(r.db.QueryRowContext(ctx, query, localKey))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return item, err
}

func (r *adminImageStudioRepository) FindPresetBySHA256(ctx context.Context, sum string) (*service.ImageStudioPreset, error) {
	if strings.TrimSpace(sum) == "" {
		return nil, nil
	}
	const query = `
		SELECT id, user_id, name, asset_id, mime_type, size_bytes, local_key, remote_url, sha256, created_at, updated_at
		FROM admin_image_studio_presets
		WHERE sha256 = $1
		ORDER BY id DESC
		LIMIT 1
	`
	item, err := scanStudioPreset(r.db.QueryRowContext(ctx, query, sum))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return item, err
}

func (r *adminImageStudioRepository) ListReferencedLocalKeys(ctx context.Context, keys []string) (map[string]struct{}, error) {
	result := make(map[string]struct{})
	if len(keys) == 0 {
		return result, nil
	}
	const query = `
		SELECT DISTINCT key FROM (
			SELECT local_key AS key
			FROM admin_image_studio_presets
			WHERE local_key = ANY($1)
			UNION
			SELECT elem->>'local_key' AS key
			FROM admin_image_studio_turns t
			CROSS JOIN LATERAL jsonb_array_elements(t.reference_assets) AS elem
			WHERE elem->>'local_key' = ANY($1)
			UNION
			SELECT elem->>'local_key' AS key
			FROM admin_image_studio_turns t
			CROSS JOIN LATERAL jsonb_array_elements(t.output_assets) AS elem
			WHERE elem->>'local_key' = ANY($1)
		) refs
	`
	rows, err := r.db.QueryContext(ctx, query, pq.Array(keys))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		if key != "" {
			result[key] = struct{}{}
		}
	}
	return result, rows.Err()
}

func scanStudioPreset(scanner studioRowScanner) (*service.ImageStudioPreset, error) {
	var p service.ImageStudioPreset
	err := scanner.Scan(
		&p.ID,
		&p.UserID,
		&p.Name,
		&p.AssetID,
		&p.MimeType,
		&p.SizeBytes,
		&p.LocalKey,
		&p.RemoteURL,
		&p.SHA256,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

type studioRowScanner interface {
	Scan(dest ...any) error
}

func scanStudioSessionRow(row *sql.Row) (*service.ImageStudioSession, error) {
	item, err := scanStudioSessionScanner(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return item, err
}

func scanStudioSessionRows(rows *sql.Rows) (*service.ImageStudioSession, error) {
	return scanStudioSessionScanner(rows)
}

func scanStudioSessionScanner(scanner studioRowScanner) (*service.ImageStudioSession, error) {
	var s service.ImageStudioSession
	var coverRaw []byte
	err := scanner.Scan(
		&s.ID,
		&s.UserID,
		&s.Title,
		&s.MediaType,
		&s.RouteMode,
		&s.GroupID,
		&s.AccountID,
		&s.Model,
		&s.AspectRatio,
		&s.ImageSize,
		&s.Duration,
		&s.ImageCount,
		&s.MultiTurn,
		&s.CreatedAt,
		&s.UpdatedAt,
		&s.TurnCount,
		&s.RunningCount,
		&s.LastModel,
		&coverRaw,
	)
	if err != nil {
		return nil, err
	}
	var coverAssets []service.ImageStudioAsset
	if len(coverRaw) > 0 {
		_ = json.Unmarshal(coverRaw, &coverAssets)
		if len(coverAssets) > 0 {
			s.CoverAsset = &coverAssets[0]
		}
	}
	return &s, nil
}

func scanStudioTurn(scanner studioRowScanner) (*service.ImageStudioTurn, error) {
	var t service.ImageStudioTurn
	var refRaw, outRaw []byte
	err := scanner.Scan(
		&t.ID,
		&t.SessionID,
		&t.UserID,
		&t.MediaType,
		&t.Prompt,
		&t.Model,
		&t.UpstreamModel,
		&t.RouteMode,
		&t.GroupID,
		&t.GroupName,
		&t.AccountID,
		&t.AccountName,
		&t.Platform,
		&t.AspectRatio,
		&t.ImageSize,
		&t.Duration,
		&t.RequestedCount,
		&t.Status,
		&t.ResponseText,
		&t.ErrorMessage,
		&t.LatencyMs,
		&refRaw,
		&outRaw,
		&t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(refRaw, &t.ReferenceAssets)
	_ = json.Unmarshal(outRaw, &t.OutputAssets)
	t.ReferenceAssets = nonNilStudioAssets(t.ReferenceAssets)
	t.OutputAssets = nonNilStudioAssets(t.OutputAssets)
	return &t, nil
}

func nonNilStudioAssets(in []service.ImageStudioAsset) []service.ImageStudioAsset {
	if in == nil {
		return []service.ImageStudioAsset{}
	}
	return in
}
