package repo

import (
	"context"

	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
)

type ActiveVersionRepo struct {
	ex Executor
}

var _ port.ActiveVersionRepository = (*ActiveVersionRepo)(nil)

func NewActiveVersionRepo(ex Executor) *ActiveVersionRepo {
	return &ActiveVersionRepo{ex: ex}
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

func scanBundle(s rowScanner) (*config.Bundle, error) {
	var (
		b        config.Bundle
		platform *string
		status   string
		cfgBytes []byte
	)
	if err := s.Scan(
		&b.ID, &b.Version, &platform, &b.SourceBundleID, &cfgBytes, &status,
		&b.Description, &b.LockVersion, &b.CreatedBy, &b.CreatedAt, &b.UpdatedAt, &b.PublishedAt,
	); err != nil {
		return nil, err
	}
	if platform != nil {
		p := config.Platform(*platform)
		b.Platform = &p
	}
	b.Status = config.BundleStatus(status)
	b.Config = cfgBytes
	return &b, nil
}
