INSERT INTO config_active_versions (platform, bundle_id)
VALUES
    ('android', '20000000-0000-4000-8000-000000000001'),
    ('web', '20000000-0000-4000-8000-000000000003')
ON CONFLICT (platform) DO NOTHING;
