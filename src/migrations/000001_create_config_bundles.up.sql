CREATE SEQUENCE config_bundle_version_seq AS BIGINT START WITH 1 INCREMENT BY 1 NO CYCLE;

CREATE TABLE config_bundles (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    version          BIGINT NOT NULL UNIQUE DEFAULT nextval('config_bundle_version_seq'),
    platform         VARCHAR(20),
    source_bundle_id UUID REFERENCES config_bundles(id) ON DELETE SET NULL,
    config           JSONB NOT NULL DEFAULT '{}'::jsonb,
    status           VARCHAR(20) NOT NULL DEFAULT 'draft',
    description      TEXT NOT NULL DEFAULT '',
    lock_version     INTEGER NOT NULL DEFAULT 0,
    created_by       UUID,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at     TIMESTAMPTZ,

    CONSTRAINT chk_config_bundles_status
        CHECK (status IN ('draft', 'published', 'archived')),
    CONSTRAINT chk_config_bundles_platform
        CHECK (platform IS NULL OR platform IN ('android', 'ios', 'web', 'desktop')),
    CONSTRAINT chk_config_bundles_platform_by_status
        CHECK (
            (status = 'draft' AND platform IS NULL)
            OR (status IN ('published', 'archived') AND platform IS NOT NULL)
        ),
    CONSTRAINT chk_config_bundles_config_object
        CHECK (jsonb_typeof(config) = 'object'),
    CONSTRAINT chk_config_bundles_published_at
        CHECK (
            (status = 'published' AND published_at IS NOT NULL)
            OR status <> 'published'
        ),
    CONSTRAINT chk_config_bundles_lock_version
        CHECK (lock_version >= 0)
);

CREATE INDEX idx_config_bundles_status
    ON config_bundles (status);

CREATE INDEX idx_config_bundles_platform_status
    ON config_bundles (platform, status, version DESC);

CREATE INDEX idx_config_bundles_created_at
    ON config_bundles (created_at DESC);

CREATE INDEX idx_config_bundles_source_bundle_id
    ON config_bundles (source_bundle_id)
    WHERE source_bundle_id IS NOT NULL;
