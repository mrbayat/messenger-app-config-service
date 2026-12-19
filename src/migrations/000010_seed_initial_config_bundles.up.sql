INSERT INTO config_bundles (id, platform, config, status, description, published_at)
VALUES
(
    '20000000-0000-4000-8000-000000000001',
    'android',
    '{
      "general": {
        "app_name": "quantum"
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
      "device_sync": {
        "direct": {
          "tiers": [
            { "max_age_days": 15, "message_count": 40 },
            { "max_age_days": 30, "message_count": 25 },
            { "max_age_days": 60, "message_count": 15 }
          ],
          "default_message_count": 2
        },
        "group": {
          "tiers": [
            { "max_age_days": 15, "message_count": 40 },
            { "max_age_days": 30, "message_count": 25 },
            { "max_age_days": 60, "message_count": 15 }
          ],
          "default_message_count": 2
        }
      },
      "media": {
        "image": {
          "max_size": 31457280,
          "allowed_formats": ["jpg", "jpeg", "png", "webp"]
        },
        "video": {
          "max_size": 104857600,
          "allowed_formats": ["mp4", "mov"]
        },
        "audio": {
          "max_size": 104857600,
          "allowed_formats": ["mp3", "m4a", "aac", "ogg"]
        },
        "voice": {
          "max_size": 104857600,
          "allowed_formats": ["ogg", "m4a"]
        },
        "file": {
          "max_size": 104857600,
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
        "website": "https://qmsgr.ir/",
        "help": "https://qmsgr.ir/",
        "support": "https://qmsgr.ir/",
        "terms": "https://qmsgr.ir/",
        "privacy": "https://qmsgr.ir/"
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
    }'::jsonb,
    'published',
    'Initial seed config bundle for android',
    NOW()
),
(
    '20000000-0000-4000-8000-000000000002',
    'ios',
    '{
      "general": {
        "app_name": "quantum"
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
      "device_sync": {
        "direct": {
          "tiers": [
            { "max_age_days": 15, "message_count": 40 },
            { "max_age_days": 30, "message_count": 25 },
            { "max_age_days": 60, "message_count": 15 }
          ],
          "default_message_count": 2
        },
        "group": {
          "tiers": [
            { "max_age_days": 15, "message_count": 40 },
            { "max_age_days": 30, "message_count": 25 },
            { "max_age_days": 60, "message_count": 15 }
          ],
          "default_message_count": 2
        }
      },
      "media": {
        "image": {
          "max_size": 31457280,
          "allowed_formats": ["jpg", "jpeg", "png", "webp"]
        },
        "video": {
          "max_size": 104857600,
          "allowed_formats": ["mp4", "mov"]
        },
        "audio": {
          "max_size": 104857600,
          "allowed_formats": ["mp3", "m4a", "aac", "ogg"]
        },
        "voice": {
          "max_size": 104857600,
          "allowed_formats": ["ogg", "m4a"]
        },
        "file": {
          "max_size": 104857600,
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
        "website": "https://qmsgr.ir/",
        "help": "https://qmsgr.ir/",
        "support": "https://qmsgr.ir/",
        "terms": "https://qmsgr.ir/",
        "privacy": "https://qmsgr.ir/"
      },
      "features": {
        "group_polls": false,
        "group_creation": false,
        "chat_lock": false,
        "direct_message_edit": false,
        "group_message_edit": false,
        "direct_message_delete": false,
        "group_message_delete": false,
        "direct_message_forward": false,
        "group_message_forward": false,
        "direct_voice_call": false,
        "group_voice_call": false,
        "direct_video_call": false,
        "group_video_call": false,
        "direct_file_upload": false,
        "group_file_upload": false
      }
    }'::jsonb,
    'published',
    'Initial seed config bundle for ios',
    NOW()
),
(
    '20000000-0000-4000-8000-000000000003',
    'web',
    '{
      "general": {
        "app_name": "quantum"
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
      "device_sync": {
        "direct": {
          "tiers": [
            { "max_age_days": 15, "message_count": 40 },
            { "max_age_days": 30, "message_count": 25 },
            { "max_age_days": 60, "message_count": 15 }
          ],
          "default_message_count": 2
        },
        "group": {
          "tiers": [
            { "max_age_days": 15, "message_count": 40 },
            { "max_age_days": 30, "message_count": 25 },
            { "max_age_days": 60, "message_count": 15 }
          ],
          "default_message_count": 2
        }
      },
      "media": {
        "image": {
          "max_size": 31457280,
          "allowed_formats": ["jpg", "jpeg", "png", "webp"]
        },
        "video": {
          "max_size": 104857600,
          "allowed_formats": ["mp4", "mov"]
        },
        "audio": {
          "max_size": 104857600,
          "allowed_formats": ["mp3", "m4a", "aac", "ogg"]
        },
        "voice": {
          "max_size": 104857600,
          "allowed_formats": ["ogg", "m4a"]
        },
        "file": {
          "max_size": 104857600,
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
        "website": "https://qmsgr.ir/",
        "help": "https://qmsgr.ir/",
        "support": "https://qmsgr.ir/",
        "terms": "https://qmsgr.ir/",
        "privacy": "https://qmsgr.ir/"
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
    }'::jsonb,
    'published',
    'Initial seed config bundle for web',
    NOW()
),
(
    '20000000-0000-4000-8000-000000000004',
    'desktop',
    '{
      "general": {
        "app_name": "quantum"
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
      "device_sync": {
        "direct": {
          "tiers": [
            { "max_age_days": 15, "message_count": 40 },
            { "max_age_days": 30, "message_count": 25 },
            { "max_age_days": 60, "message_count": 15 }
          ],
          "default_message_count": 2
        },
        "group": {
          "tiers": [
            { "max_age_days": 15, "message_count": 40 },
            { "max_age_days": 30, "message_count": 25 },
            { "max_age_days": 60, "message_count": 15 }
          ],
          "default_message_count": 2
        }
      },
      "media": {
        "image": {
          "max_size": 31457280,
          "allowed_formats": ["jpg", "jpeg", "png", "webp"]
        },
        "video": {
          "max_size": 104857600,
          "allowed_formats": ["mp4", "mov"]
        },
        "audio": {
          "max_size": 104857600,
          "allowed_formats": ["mp3", "m4a", "aac", "ogg"]
        },
        "voice": {
          "max_size": 104857600,
          "allowed_formats": ["ogg", "m4a"]
        },
        "file": {
          "max_size": 104857600,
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
        "website": "https://qmsgr.ir/",
        "help": "https://qmsgr.ir/",
        "support": "https://qmsgr.ir/",
        "terms": "https://qmsgr.ir/",
        "privacy": "https://qmsgr.ir/"
      },
      "features": {
        "group_polls": false,
        "group_creation": false,
        "chat_lock": false,
        "direct_message_edit": false,
        "group_message_edit": false,
        "direct_message_delete": false,
        "group_message_delete": false,
        "direct_message_forward": false,
        "group_message_forward": false,
        "direct_voice_call": false,
        "group_voice_call": false,
        "direct_video_call": false,
        "group_video_call": false,
        "direct_file_upload": false,
        "group_file_upload": false
      }
    }'::jsonb,
    'published',
    'Initial seed config bundle for desktop',
    NOW()
)
ON CONFLICT (id) DO NOTHING;
