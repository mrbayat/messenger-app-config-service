CREATE TABLE config_active_versions (
    platform   VARCHAR(20) PRIMARY KEY,
    bundle_id  UUID NOT NULL REFERENCES config_bundles(id) ON DELETE RESTRICT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_config_active_versions_platform
        CHECK (platform IN ('android', 'ios', 'web', 'desktop'))
);

CREATE INDEX idx_config_active_versions_bundle_id
    ON config_active_versions (bundle_id);
