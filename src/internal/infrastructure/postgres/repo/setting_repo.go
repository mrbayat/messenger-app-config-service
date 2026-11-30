package repo

import (
	"context"

	"github.com/google/uuid"

	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
	domerr "app-config-service/internal/domain/errors"
)

const settingColumns = `id, bundle_id, platform, config, created_at, updated_at`

type SettingRepo struct {
	ex Executor
}

var _ port.SettingRepository = (*SettingRepo)(nil)

func NewSettingRepo(ex Executor) *SettingRepo {
	return &SettingRepo{ex: ex}
}

func (r *SettingRepo) Upsert(ctx context.Context, setting *config.Setting) (*config.Setting, error) {
	if setting == nil {
		return nil, domerr.Validation("setting is required")
	}
	const q = `
		INSERT INTO config_settings (bundle_id, platform, config)
		VALUES ($1, $2, $3)
		ON CONFLICT (bundle_id, platform)
		DO UPDATE SET config = EXCLUDED.config, updated_at = NOW()
		RETURNING ` + settingColumns

	out, err := scanSetting(queryRowWrite(ctx, r.ex, q,
		setting.BundleID,
		string(setting.Platform),
		defaultJSONObject(setting.Config),
	))
	if err != nil {
		return nil, mapPGError(err, "config setting")
	}
	return out, nil
}

func (r *SettingRepo) GetByBundleAndPlatform(ctx context.Context, bundleID uuid.UUID, platform config.Platform) (*config.Setting, error) {
	const q = `
		SELECT ` + settingColumns + `
		FROM config_settings
		WHERE bundle_id = $1 AND platform = $2`

	out, err := scanSetting(r.ex.QueryRow(ctx, q, bundleID, string(platform)))
	if err != nil {
		return nil, mapPGError(err, "config setting")
	}
	return out, nil
}

func (r *SettingRepo) ListByBundleID(ctx context.Context, bundleID uuid.UUID) ([]*config.Setting, error) {
	const q = `
		SELECT ` + settingColumns + `
		FROM config_settings
		WHERE bundle_id = $1
		ORDER BY platform ASC`

	rows, err := r.ex.Query(ctx, q, bundleID)
	if err != nil {
		return nil, mapPGError(err, "config setting")
	}
	defer rows.Close()

	result := make([]*config.Setting, 0)
	for rows.Next() {
		s, scanErr := scanSetting(rows)
		if scanErr != nil {
			return nil, mapPGError(scanErr, "config setting")
		}
		result = append(result, s)
	}
	if err := rows.Err(); err != nil {
		return nil, mapPGError(err, "config setting")
	}
	return result, nil
}

func (r *SettingRepo) DeleteByBundleAndPlatform(ctx context.Context, bundleID uuid.UUID, platform config.Platform) error {
	const q = `DELETE FROM config_settings WHERE bundle_id = $1 AND platform = $2`

	tag, err := r.ex.Exec(ctx, q, bundleID, string(platform))
	if err != nil {
		return mapPGError(err, "config setting")
	}
	if tag.RowsAffected() == 0 {
		return domerr.NotFound("config setting not found")
	}
	return nil
}

func scanSetting(s rowScanner) (*config.Setting, error) {
	var (
		out      config.Setting
		platform string
		cfgBytes []byte
	)
	err := s.Scan(
		&out.ID,
		&out.BundleID,
		&platform,
		&cfgBytes,
		&out.CreatedAt,
		&out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	out.Platform = config.Platform(platform)
	out.Config = cfgBytes
	return &out, nil
}
