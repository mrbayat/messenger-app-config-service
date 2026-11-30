# Task — Seed `feature_flag_definitions` (Migration `000008`)

> Service: `app-config-service` (`messenger-app-config-service`)
> Target files:
> - `src/migrations/000008_seed_feature_flag_definitions.up.sql`
> - `src/migrations/000008_seed_feature_flag_definitions.down.sql`

---

## 1. Objective

Add migration `000008` to seed the initial 15 `feature_flag_definitions` records into PostgreSQL.

This migration **only** seeds `feature_flag_definitions` (do not insert into `feature_flags`, `config_bundles`, or `config_active_versions` in this task).

---

## 2. Records to Seed

Insert the following 15 records into `feature_flag_definitions (id, title, flag_key, description)` using deterministic UUIDs and `ON CONFLICT (flag_key) DO NOTHING`:

| # | `id` | `flag_key` | `title` | `description` |
|---|---|---|---|---|
| 1 | `10000000-0000-4000-8000-000000000001` | `group_polls` | نظرسنجی گروهی | فعال‌سازی قابلیت ساخت و شرکت در نظرسنجی در گروه‌ها |
| 2 | `10000000-0000-4000-8000-000000000002` | `group_creation` | ساخت گروه | امکان ایجاد گروه جدید توسط کاربر |
| 3 | `10000000-0000-4000-8000-000000000003` | `chat_lock` | قفل گفتگو | فعال‌سازی قفل گفتگو با رمز یا بیومتریک |
| 4 | `10000000-0000-4000-8000-000000000004` | `direct_message_edit` | ویرایش پیام در گفتگوی مستقیم | امکان ویرایش پیام‌های ارسال‌شده در گفتگوی مستقیم |
| 5 | `10000000-0000-4000-8000-000000000005` | `group_message_edit` | ویرایش پیام در گروه | امکان ویرایش پیام‌های ارسال‌شده در گروه |
| 6 | `10000000-0000-4000-8000-000000000006` | `direct_message_delete` | حذف پیام در گفتگوی مستقیم | امکان حذف پیام در گفتگوی مستقیم |
| 7 | `10000000-0000-4000-8000-000000000007` | `group_message_delete` | حذف پیام در گروه | امکان حذف پیام در گروه |
| 8 | `10000000-0000-4000-8000-000000000008` | `direct_message_forward` | فوروارد پیام در گفتگوی مستقیم | امکان فوروارد پیام در گفتگوی مستقیم |
| 9 | `10000000-0000-4000-8000-000000000009` | `group_message_forward` | فوروارد پیام در گروه | امکان فوروارد پیام در گروه |
| 10 | `10000000-0000-4000-8000-000000000010` | `direct_voice_call` | تماس صوتی در گفتگوی مستقیم | فعال‌سازی تماس صوتی در گفتگوی مستقیم |
| 11 | `10000000-0000-4000-8000-000000000011` | `group_voice_call` | تماس صوتی گروهی | فعال‌سازی تماس صوتی در گروه |
| 12 | `10000000-0000-4000-8000-000000000012` | `direct_video_call` | تماس تصویری در گفتگوی مستقیم | فعال‌سازی تماس تصویری در گفتگوی مستقیم |
| 13 | `10000000-0000-4000-8000-000000000013` | `group_video_call` | تماس تصویری گروهی | فعال‌سازی تماس تصویری در گروه |
| 14 | `10000000-0000-4000-8000-000000000014` | `direct_file_upload` | ارسال فایل در گفتگوی مستقیم | امکان بارگذاری و ارسال فایل در گفتگوی مستقیم |
| 15 | `10000000-0000-4000-8000-000000000015` | `group_file_upload` | ارسال فایل در گروه | امکان بارگذاری و ارسال فایل در گروه |

---

## 3. Rollback (`000008_seed_feature_flag_definitions.down.sql`)

Delete **only** the 15 seeded records by their exact `flag_key` values using `DELETE FROM feature_flag_definitions WHERE flag_key IN (...);`.

---

## 4. Verification & Definition of Done

- [ ] `src/migrations/000008_seed_feature_flag_definitions.up.sql` exists, inserts all 15 records with deterministic UUIDs and `ON CONFLICT (flag_key) DO NOTHING`.
- [ ] `src/migrations/000008_seed_feature_flag_definitions.down.sql` exists and deletes only those 15 `flag_key` values.
- [ ] All `flag_key` values are unique and ≤ 150 chars; all `title` values are ≤ 150 chars.
- [ ] No unrelated files are modified.
