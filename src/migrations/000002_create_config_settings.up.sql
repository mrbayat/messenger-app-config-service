CREATE TABLE config_settings (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bundle_id  UUID NOT NULL REFERENCES config_bundles(id) ON DELETE CASCADE,
    platform   VARCHAR(20) NOT NULL,
    config     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_config_settings_bundle_platform
        UNIQUE (bundle_id, platform),
    CONSTRAINT chk_config_settings_platform
        CHECK (platform IN ('all', 'android', 'ios', 'web', 'desktop')),
    CONSTRAINT chk_config_settings_config_object
        CHECK (jsonb_typeof(config) = 'object')
);

CREATE INDEX idx_config_settings_bundle_id
    ON config_settings (bundle_id);
