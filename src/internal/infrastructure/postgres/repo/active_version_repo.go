package repo

import (
	"context"

	"github.com/google/uuid"

	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
)

const activeVersionColumns = `platform, bundle_id, updated_at`

type ActiveVersionRepo struct {
	ex Executor
}

var _ port.ActiveVersionRepository = (*ActiveVersionRepo)(nil)

func NewActiveVersionRepo(ex Executor) *ActiveVersionRepo {
	return &ActiveVersionRepo{ex: ex}
}

func (r *ActiveVersionRepo) GetByPlatform(ctx context.Context, platform config.Platform) (*config.ActiveVersion, error) {
	const q = `
		SELECT ` + activeVersionColumns + `
		FROM config_active_versions
		WHERE platform = $1`

	out, err := scanActiveVersion(r.ex.QueryRow(ctx, q, string(platform)))
	if err != nil {
		return nil, mapPGError(err, "active config version")
	}
	return out, nil
}

func (r *ActiveVersionRepo) GetActiveBundleByPlatform(ctx context.Context, platform config.Platform) (*config.Bundle, error) {
	const q = `
		SELECT b.id, b.version, b.platform, b.source_bundle_id, b.config, b.status,
		       b.description, b.lock_version, b.created_by, b.created_at, b.updated_at, b.published_at
		FROM config_active_versions av
		INNER JOIN config_bundles b ON b.id = av.bundle_id
		WHERE av.platform = $1 AND b.status = 'published'`

	out, err := scanBundle(r.ex.QueryRow(ctx, q, string(platform)))
	if err != nil {
		return nil, mapPGError(err, "active config bundle")
	}
	return out, nil
}

func (r *ActiveVersionRepo) ListAll(ctx context.Context) ([]*config.ActiveVersion, error) {
	const q = `
		SELECT ` + activeVersionColumns + `
		FROM config_active_versions
		ORDER BY platform ASC`

	rows, err := r.ex.Query(ctx, q)
	if err != nil {
		return nil, mapPGError(err, "active config version")
	}
	defer rows.Close()

	result := make([]*config.ActiveVersion, 0)
	for rows.Next() {
		av, scanErr := scanActiveVersion(rows)
		if scanErr != nil {
			return nil, mapPGError(scanErr, "active config version")
		}
		result = append(result, av)
	}
	if err := rows.Err(); err != nil {
		return nil, mapPGError(err, "active config version")
	}
	return result, nil
}

func (r *ActiveVersionRepo) Upsert(ctx context.Context, platform config.Platform, bundleID uuid.UUID) (*config.ActiveVersion, error) {
	const q = `
		INSERT INTO config_active_versions (platform, bundle_id)
		VALUES ($1, $2)
		ON CONFLICT (platform)
		DO UPDATE SET bundle_id = EXCLUDED.bundle_id, updated_at = NOW()
		RETURNING ` + activeVersionColumns

	out, err := scanActiveVersion(queryRowWrite(ctx, r.ex, q, string(platform), bundleID))
	if err != nil {
		return nil, mapPGError(err, "active config version")
	}
	return out, nil
}

func scanActiveVersion(s rowScanner) (*config.ActiveVersion, error) {
	var (
		out      config.ActiveVersion
		platform string
	)
	if err := s.Scan(&platform, &out.BundleID, &out.UpdatedAt); err != nil {
		return nil, err
	}
	out.Platform = config.Platform(platform)
	return &out, nil
}
