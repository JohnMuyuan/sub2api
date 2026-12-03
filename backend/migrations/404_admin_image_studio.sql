CREATE TABLE IF NOT EXISTS admin_image_studio_sessions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT '',
    route_mode VARCHAR(32) NOT NULL DEFAULT 'group',
    group_id BIGINT NULL,
    account_id BIGINT NULL,
    model VARCHAR(255) NOT NULL DEFAULT '',
    aspect_ratio VARCHAR(32) NOT NULL DEFAULT '1:1',
    image_size VARCHAR(32) NOT NULL DEFAULT '1K',
    image_count INT NOT NULL DEFAULT 1,
    multi_turn BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_admin_image_studio_sessions_updated_at
    ON admin_image_studio_sessions (updated_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS admin_image_studio_turns (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT NOT NULL REFERENCES admin_image_studio_sessions(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL,
    prompt TEXT NOT NULL,
    model VARCHAR(255) NOT NULL,
    upstream_model VARCHAR(255) NOT NULL DEFAULT '',
    route_mode VARCHAR(32) NOT NULL DEFAULT 'group',
    group_id BIGINT NULL,
    group_name VARCHAR(255) NOT NULL DEFAULT '',
    account_id BIGINT NULL,
    account_name VARCHAR(255) NOT NULL DEFAULT '',
    platform VARCHAR(64) NOT NULL DEFAULT '',
    aspect_ratio VARCHAR(32) NOT NULL DEFAULT '',
    image_size VARCHAR(32) NOT NULL DEFAULT '',
    requested_count INT NOT NULL DEFAULT 1,
    status VARCHAR(32) NOT NULL DEFAULT 'succeeded',
    response_text TEXT NOT NULL DEFAULT '',
    error_message TEXT NOT NULL DEFAULT '',
    latency_ms BIGINT NOT NULL DEFAULT 0,
    reference_assets JSONB NOT NULL DEFAULT '[]'::jsonb,
    output_assets JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_admin_image_studio_turns_session_id
    ON admin_image_studio_turns (session_id, id ASC);

CREATE INDEX IF NOT EXISTS idx_admin_image_studio_turns_created_at
    ON admin_image_studio_turns (created_at DESC, id DESC);
