CREATE TABLE config_revisions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bundle_id       UUID NOT NULL REFERENCES config_bundles(id) ON DELETE CASCADE,
    revision_number INTEGER NOT NULL,
    config          JSONB NOT NULL,
    changed_by      UUID,
    description     TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_config_revisions_bundle_number
        UNIQUE (bundle_id, revision_number),
    CONSTRAINT chk_config_revisions_number
        CHECK (revision_number > 0),
    CONSTRAINT chk_config_revisions_config_object
        CHECK (jsonb_typeof(config) = 'object')
);

CREATE INDEX idx_config_revisions_bundle_created
    ON config_revisions (bundle_id, revision_number DESC);
