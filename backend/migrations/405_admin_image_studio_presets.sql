CREATE TABLE IF NOT EXISTS admin_image_studio_presets (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    name VARCHAR(120) NOT NULL DEFAULT '',
    asset_id VARCHAR(64) NOT NULL DEFAULT '',
    mime_type VARCHAR(64) NOT NULL DEFAULT 'image/png',
    size_bytes BIGINT NOT NULL DEFAULT 0,
    local_key VARCHAR(255) NOT NULL,
    remote_url TEXT NOT NULL DEFAULT '',
    sha256 VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_admin_image_studio_presets_updated_at
    ON admin_image_studio_presets (updated_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_admin_image_studio_presets_local_key
    ON admin_image_studio_presets (local_key);

CREATE INDEX IF NOT EXISTS idx_admin_image_studio_presets_sha256
    ON admin_image_studio_presets (sha256)
    WHERE sha256 <> '';
