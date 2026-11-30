# Task — Seed `feature_flags` (Migration `000009`)

> Service: `app-config-service` (`messenger-app-config-service`)
> Prerequisite: Migration `000008_seed_feature_flag_definitions`
> Target files:
> - `src/migrations/000009_seed_feature_flags.up.sql`
> - `src/migrations/000009_seed_feature_flags.down.sql`

---

## 1. Objective

Add migration `000009` to seed the initial `feature_flags` status records for all 15 feature flag definitions created in `000008`, enabled (`is_enabled = TRUE`) for `["android", "web"]`.

This migration **only** seeds `feature_flags` (do not touch `config_bundles` or `config_active_versions`).

---

## 2. Seed Specification (`000009_seed_feature_flags.up.sql`)

Insert 15 rows into `feature_flags (definition_id, is_enabled, platforms)` by resolving `definition_id` from `feature_flag_definitions` via `flag_key` (so it stays resilient even if definition UUIDs differ across environments), using `ON CONFLICT (definition_id) DO NOTHING`:

- `is_enabled`: `TRUE` for all 15 flags
- `platforms`: `'["android", "web"]'::jsonb` for all 15 flags
- Target `flag_key` values:
  1. `group_polls`
  2. `group_creation`
  3. `chat_lock`
  4. `direct_message_edit`
  5. `group_message_edit`
  6. `direct_message_delete`
  7. `group_message_delete`
  8. `direct_message_forward`
  9. `group_message_forward`
  10. `direct_voice_call`
  11. `group_voice_call`
  12. `direct_video_call`
  13. `group_video_call`
  14. `direct_file_upload`
  15. `group_file_upload`

---

## 3. Rollback (`000009_seed_feature_flags.down.sql`)

Delete **only** the `feature_flags` rows corresponding to those 15 `flag_key` values:

```sql
DELETE FROM feature_flags
WHERE definition_id IN (
    SELECT id FROM feature_flag_definitions
    WHERE flag_key IN (...)
);
```

---

## 4. Verification & Definition of Done

- [ ] `src/migrations/000009_seed_feature_flags.up.sql` inserts all 15 rows with `is_enabled = TRUE`, `platforms = '["android", "web"]'::jsonb`, and `ON CONFLICT (definition_id) DO NOTHING`.
- [ ] `src/migrations/000009_seed_feature_flags.down.sql` deletes only those 15 rows cleanly (and allows `000008.down.sql` to run afterward without FK violation on `ON DELETE RESTRICT`).
- [ ] No unrelated files are modified.
