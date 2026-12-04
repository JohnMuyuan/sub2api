CREATE TABLE IF NOT EXISTS usage_request_traces (
    id BIGSERIAL PRIMARY KEY,
    usage_log_id BIGINT,
    request_id VARCHAR(160) NOT NULL DEFAULT '',
    api_key_id BIGINT NOT NULL DEFAULT 0,
    user_id BIGINT NOT NULL DEFAULT 0,
    account_id BIGINT NOT NULL DEFAULT 0,
    model VARCHAR(160) NOT NULL DEFAULT '',
    upstream_model VARCHAR(160) NOT NULL DEFAULT '',
    inbound_endpoint VARCHAR(255) NOT NULL DEFAULT '',
    upstream_url TEXT NOT NULL DEFAULT '',
    http_method VARCHAR(16) NOT NULL DEFAULT '',
    upstream_status INT NOT NULL DEFAULT 0,
    prompt TEXT NOT NULL DEFAULT '',
    response_text TEXT NOT NULL DEFAULT '',
    inbound_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    upstream_request JSONB NOT NULL DEFAULT '{}'::jsonb,
    upstream_response JSONB NOT NULL DEFAULT '{}'::jsonb,
    media_assets JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_usage_request_traces_usage_log_id
    ON usage_request_traces (usage_log_id)
    WHERE usage_log_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_usage_request_traces_request_id_created
    ON usage_request_traces (request_id, created_at DESC)
    WHERE request_id <> '';

CREATE INDEX IF NOT EXISTS idx_usage_request_traces_created_at
    ON usage_request_traces (created_at DESC);
