# Task — Seed Initial `config_bundles` & `config_active_versions` (Migrations `000010` & `000011`)

> Service: `app-config-service` (`messenger-app-config-service`)
> Prerequisites: Migrations `000001`–`000009` are committed on `main`.
> Target files:
> - `src/migrations/000010_seed_initial_config_bundles.up.sql`
> - `src/migrations/000010_seed_initial_config_bundles.down.sql`
> - `src/migrations/000011_seed_initial_active_versions.up.sql`
> - `src/migrations/000011_seed_initial_active_versions.down.sql`

---

## 1. Objective

Seed the initial published Config Bundles (one per client platform: `android`, `ios`, `web`, `desktop`) and point `config_active_versions` to them so `GetActiveClientConfig` can serve all four platforms immediately.

---

## 2. Deterministic Bundle IDs & Platform Feature Flags

Use the following deterministic UUIDs for the 4 initial published bundles:

| Platform | Bundle `id` | `features` values |
|---|---|---|
| `android` | `20000000-0000-4000-8000-000000000001` | all 15 flags `true` |
| `ios` | `20000000-0000-4000-8000-000000000002` | all 15 flags `false` |
| `web` | `20000000-0000-4000-8000-000000000003` | all 15 flags `true` |
| `desktop` | `20000000-0000-4000-8000-000000000004` | all 15 flags `false` |

> Why `true` for `android`/`web` and `false` for `ios`/`desktop`? This matches migration `000009_seed_feature_flags`, where `platforms = '["android", "web"]'::jsonb`.

---

## 3. Approved Config JSON Payload

For `android` and `web` (all 15 `features` are `true`):

```json
{
  "general": {
    "app_name": "Messenger"
  },
  "messaging": {
    "max_message_length": 10000,
    "direct": {
      "max_edit_time": 86400,
      "max_delete_time": 172800
    },
    "group": {
      "max_edit_time": 86400,
      "max_delete_time": 172800,
      "max_members": 500,
      "message_info_window_days": 7
    }
  },
  "media": {
    "image": {
      "max_size": 10485760,
      "max_width": 4096,
      "max_height": 4096,
      "allowed_formats": ["jpg", "jpeg", "png", "webp"]
    },
    "video": {
      "max_size": 104857600,
      "max_duration": 300,
      "max_width": 4096,
      "max_height": 2160,
      "allowed_formats": ["mp4", "mov"]
    },
    "audio": {
      "max_size": 52428800,
      "max_duration": 3600,
      "allowed_formats": ["mp3", "m4a", "aac", "ogg"]
    },
    "voice": {
      "max_size": 20971520,
      "max_duration": 600,
      "allowed_formats": ["ogg", "m4a"]
    },
    "file": {
      "max_size": 52428800,
      "retention_days": 60,
      "allowed_formats": ["pdf", "doc", "docx", "xls", "xlsx", "zip", "rar", "txt"]
    }
  },
  "contacts": {
    "max_phone_numbers": 300
  },
  "socket": {
    "heartbeat_interval_ms": 15402,
    "initial_delay_ms": 1000,
    "max_delay_ms": 2000,
    "backoff_multiplier": 2,
    "jitter_percentage": 20,
    "max_attempts": 0
  },
  "links": {
    "website": "https://example.com",
    "help": "https://example.com/help",
    "support": "https://example.com/support",
    "terms": "https://example.com/terms",
    "privacy": "https://example.com/privacy"
  },
  "features": {
    "group_polls": true,
    "group_creation": true,
    "chat_lock": true,
    "direct_message_edit": true,
    "group_message_edit": true,
    "direct_message_delete": true,
    "group_message_delete": true,
    "direct_message_forward": true,
    "group_message_forward": true,
    "direct_voice_call": true,
    "group_voice_call": true,
    "direct_video_call": true,
    "group_video_call": true,
    "direct_file_upload": true,
    "group_file_upload": true
  }
}
```

For `ios` and `desktop`: identical JSON, except every key inside `"features"` is `false`.

---

## 4. Migration Specifications

### 4.1 `000010_seed_initial_config_bundles.up.sql`

- Insert the 4 rows into `config_bundles (id, platform, config, status, description, published_at)` with:
  - `status = 'published'`
  - `published_at = NOW()`
  - `description = 'Initial seed config bundle for <platform>'`
  - `version` left to `DEFAULT nextval('config_bundle_version_seq')`
  - `ON CONFLICT (id) DO NOTHING`
- Use `::jsonb` cast on the JSON literals.

### 4.2 `000010_seed_initial_config_bundles.down.sql`

> **Important**: Trigger `trg_config_bundles_immutability` (`000007`) forbids direct `DELETE` on rows with `status = 'published'`, and only allows transitioning `published -> archived` once the row is no longer referenced in `config_active_versions` (`000011.down.sql` runs first).

Therefore, `000010.down.sql` must execute two statements in order:

```sql
UPDATE config_bundles
SET status = 'archived', updated_at = NOW()
WHERE id IN (
    '20000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000002',
    '20000000-0000-4000-8000-000000000003',
    '20000000-0000-4000-8000-000000000004'
)
AND status = 'published';

DELETE FROM config_bundles
WHERE id IN (
    '20000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000002',
    '20000000-0000-4000-8000-000000000003',
    '20000000-0000-4000-8000-000000000004'
);
```

### 4.3 `000011_seed_initial_active_versions.up.sql`

- Insert the 4 rows into `config_active_versions (platform, bundle_id)`:
  - `('android', '20000000-0000-4000-8000-000000000001')`
  - `('ios',     '20000000-0000-4000-8000-000000000002')`
  - `('web',     '20000000-0000-4000-8000-000000000003')`
  - `('desktop', '20000000-0000-4000-8000-000000000004')`
- Use `ON CONFLICT (platform) DO NOTHING`.

### 4.4 `000011_seed_initial_active_versions.down.sql`

- Delete **only** the rows whose `bundle_id` is one of the 4 seeded UUIDs (so if a platform was later pointed to a newer bundle, rollback does not clobber it):

```sql
DELETE FROM config_active_versions
WHERE bundle_id IN (
    '20000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000002',
    '20000000-0000-4000-8000-000000000003',
    '20000000-0000-4000-8000-000000000004'
);
```

---

## 5. Definition of Done

- [ ] All 4 migration files (`000010` up/down, `000011` up/down) exist under `src/migrations/`.
- [ ] All JSON literals are valid JSON objects matching the approved schema.
- [ ] `android` and `web` have all 15 `features` set to `true`; `ios` and `desktop` have all 15 `features` set to `false`.
- [ ] `000010.down.sql` archives before deleting to satisfy `trg_config_bundles_immutability`.
- [ ] `000011.down.sql` only deletes pointers to the 4 seeded `bundle_id`s.
- [ ] No unrelated files are modified.
