DELETE FROM feature_flags
WHERE definition_id IN (
    SELECT id FROM feature_flag_definitions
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
);
