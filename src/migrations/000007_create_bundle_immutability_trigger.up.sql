CREATE OR REPLACE FUNCTION enforce_config_bundle_immutability()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.status = 'published' THEN
            RAISE EXCEPTION 'published config bundle cannot be deleted'
                USING ERRCODE = 'P0001';
        END IF;
        RETURN OLD;
    END IF;

    IF TG_OP = 'UPDATE' AND OLD.status = 'published' THEN
        IF NEW.version IS DISTINCT FROM OLD.version
            OR NEW.platform IS DISTINCT FROM OLD.platform
            OR NEW.source_bundle_id IS DISTINCT FROM OLD.source_bundle_id
            OR NEW.config IS DISTINCT FROM OLD.config
            OR NEW.published_at IS DISTINCT FROM OLD.published_at
            OR NEW.created_by IS DISTINCT FROM OLD.created_by
            OR NEW.created_at IS DISTINCT FROM OLD.created_at
        THEN
            RAISE EXCEPTION 'published config bundle fields are immutable'
                USING ERRCODE = 'P0001';
        END IF;

        IF NEW.status IS DISTINCT FROM 'archived' THEN
            RAISE EXCEPTION 'published config bundle can only transition to archived'
                USING ERRCODE = 'P0001';
        END IF;

        IF EXISTS (
            SELECT 1 FROM config_active_versions WHERE bundle_id = OLD.id
        ) THEN
            RAISE EXCEPTION 'active published config bundle cannot be archived'
                USING ERRCODE = 'P0001';
        END IF;
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER trg_config_bundles_immutability
    BEFORE UPDATE OR DELETE ON config_bundles
    FOR EACH ROW
    EXECUTE FUNCTION enforce_config_bundle_immutability();
