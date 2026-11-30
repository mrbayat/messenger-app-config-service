package repo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
	domerr "app-config-service/internal/domain/errors"
)

const bundleColumns = `id, version, platform, source_bundle_id, config, status, description, lock_version, created_by, created_at, updated_at, published_at`

type BundleRepo struct {
	ex Executor
}

var _ port.BundleRepository = (*BundleRepo)(nil)

func NewBundleRepo(ex Executor) *BundleRepo { return &BundleRepo{ex: ex} }

func (r *BundleRepo) CreateDraft(ctx context.Context, bundle *config.Bundle) (*config.Bundle, error) {
	if bundle == nil {
		return nil, domerr.Validation("bundle is required")
	}
	const q = `INSERT INTO config_bundles (platform, source_bundle_id, config, status, description, created_by)
		VALUES (NULL, $1, $2, 'draft', $3, $4) RETURNING ` + bundleColumns

	out, err := scanBundle(queryRowWrite(ctx, r.ex, q, bundle.SourceBundleID, defaultJSONObject(bundle.Config), bundle.Description, bundle.CreatedBy))
	if err != nil {
		return nil, mapPGError(err, "config bundle")
	}
	return out, nil
}

func (r *BundleRepo) CreatePublished(ctx context.Context, bundle *config.Bundle) (*config.Bundle, error) {
	if bundle == nil {
		return nil, domerr.Validation("bundle is required")
	}
	var platform *string
	if bundle.Platform != nil {
		s := string(*bundle.Platform)
		platform = &s
	}
	const q = `INSERT INTO config_bundles (platform, source_bundle_id, config, status, description, created_by, published_at)
		VALUES ($1, $2, $3, 'published', $4, $5, COALESCE($6, NOW())) RETURNING ` + bundleColumns

	out, err := scanBundle(queryRowWrite(ctx, r.ex, q, platform, bundle.SourceBundleID, defaultJSONObject(bundle.Config), bundle.Description, bundle.CreatedBy, bundle.PublishedAt))
	if err != nil {
		return nil, mapPGError(err, "config bundle")
	}
	return out, nil
}

func (r *BundleRepo) GetByID(ctx context.Context, id uuid.UUID) (*config.Bundle, error) {
	const q = `SELECT ` + bundleColumns + ` FROM config_bundles WHERE id = $1`
	out, err := scanBundle(r.ex.QueryRow(ctx, q, id))
	if err != nil {
		return nil, mapPGError(err, "config bundle")
	}
	return out, nil
}

func (r *BundleRepo) GetByVersion(ctx context.Context, version int64) (*config.Bundle, error) {
	const q = `SELECT ` + bundleColumns + ` FROM config_bundles WHERE version = $1`
	out, err := scanBundle(r.ex.QueryRow(ctx, q, version))
	if err != nil {
		return nil, mapPGError(err, "config bundle")
	}
	return out, nil
}

func (r *BundleRepo) ListPublished(ctx context.Context, platform *config.Platform, limit, offset int) ([]*config.Bundle, error) {
	limit, offset = normalizePagination(limit, offset)

	var (
		rows pgx.Rows
		err  error
	)
	if platform != nil {
		const q = `SELECT ` + bundleColumns + ` FROM config_bundles WHERE status = 'published' AND platform = $1 ORDER BY version DESC LIMIT $2 OFFSET $3`
		rows, err = r.ex.Query(ctx, q, string(*platform), limit, offset)
	} else {
		const q = `SELECT ` + bundleColumns + ` FROM config_bundles WHERE status = 'published' ORDER BY version DESC LIMIT $1 OFFSET $2`
		rows, err = r.ex.Query(ctx, q, limit, offset)
	}
	if err != nil {
		return nil, mapPGError(err, "config bundle")
	}
	defer rows.Close()

	result := make([]*config.Bundle, 0)
	for rows.Next() {
		b, scanErr := scanBundle(rows)
		if scanErr != nil {
			return nil, mapPGError(scanErr, "config bundle")
		}
		result = append(result, b)
	}
	if err := rows.Err(); err != nil {
		return nil, mapPGError(err, "config bundle")
	}
	return result, nil
}

func (r *BundleRepo) TouchDraftWithLock(ctx context.Context, id uuid.UUID, expectedLockVersion int32, description *string) (*config.Bundle, error) {
	const q = `UPDATE config_bundles
		SET lock_version = lock_version + 1, updated_at = NOW(), description = COALESCE($3, description)
		WHERE id = $1 AND status = 'draft' AND lock_version = $2
		RETURNING ` + bundleColumns

	out, err := scanBundle(queryRowWrite(ctx, r.ex, q, id, expectedLockVersion, description))
	if err == nil {
		return out, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, mapPGError(err, "config bundle")
	}

	var status string
	if checkErr := r.ex.QueryRow(ctx, `SELECT status FROM config_bundles WHERE id = $1`, id).Scan(&status); checkErr != nil {
		return nil, mapPGError(checkErr, "config bundle")
	}
	if config.BundleStatus(status) != config.StatusDraft {
		return nil, domerr.Precondition("only draft config bundles can be modified")
	}
	return nil, domerr.Conflict("config bundle was modified concurrently")
}

func (r *BundleRepo) Archive(ctx context.Context, id uuid.UUID) error {
	const q = `UPDATE config_bundles SET status = 'archived', updated_at = NOW() WHERE id = $1 AND status = 'published'`
	tag, err := r.ex.Exec(ctx, q, id)
	if err != nil {
		return mapPGError(err, "config bundle")
	}
	if tag.RowsAffected() > 0 {
		return nil
	}

	var status string
	if checkErr := r.ex.QueryRow(ctx, `SELECT status FROM config_bundles WHERE id = $1`, id).Scan(&status); checkErr != nil {
		return mapPGError(checkErr, "config bundle")
	}
	return domerr.Precondition("only published config bundles can be archived")
}

type rowScanner interface {
	Scan(dest ...any) error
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
