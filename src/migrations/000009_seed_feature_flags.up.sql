INSERT INTO feature_flags (definition_id, is_enabled, platforms)
SELECT id, TRUE, '["android", "web"]'::jsonb
FROM feature_flag_definitions
WHERE flag_key IN (
    'group_polls',
    'group_creation',
    'chat_lock',
    'direct_message_edit',
    'group_message_edit',
    'direct_message_delete',
    'group_message_delete',
    'direct_message_forward',
    'group_message_forward',
    'direct_voice_call',
    'group_voice_call',
    'direct_video_call',
    'group_video_call',
    'direct_file_upload',
    'group_file_upload'
)
ON CONFLICT (definition_id) DO NOTHING;
