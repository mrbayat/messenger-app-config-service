CREATE TABLE feature_flags (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    definition_id UUID NOT NULL REFERENCES feature_flag_definitions(id) ON DELETE RESTRICT,
    is_enabled    BOOLEAN NOT NULL DEFAULT FALSE,
    platforms     JSONB NOT NULL DEFAULT '["android", "ios", "web", "desktop"]'::jsonb,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_feature_flags_definition
        UNIQUE (definition_id),
    CONSTRAINT chk_feature_flags_platforms_array
        CHECK (jsonb_typeof(platforms) = 'array')
);
