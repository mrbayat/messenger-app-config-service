package repo

import (
	"context"

	"github.com/google/uuid"

	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
	domerr "app-config-service/internal/domain/errors"
)

const revisionColumns = `id, bundle_id, revision_number, config, changed_by, description, created_at`

type RevisionRepo struct {
	ex Executor
}

var _ port.RevisionRepository = (*RevisionRepo)(nil)

func NewRevisionRepo(ex Executor) *RevisionRepo {
	return &RevisionRepo{ex: ex}
}

func (r *RevisionRepo) Create(ctx context.Context, revision *config.Revision) (*config.Revision, error) {
	if revision == nil {
		return nil, domerr.Validation("revision is required")
	}
	const q = `
		INSERT INTO config_revisions (bundle_id, revision_number, config, changed_by, description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + revisionColumns

	out, err := scanRevision(queryRowWrite(ctx, r.ex, q,
		revision.BundleID,
		revision.RevisionNumber,
		defaultJSONObject(revision.Config),
		revision.ChangedBy,
		revision.Description,
	))
	if err != nil {
		return nil, mapPGError(err, "config revision")
	}
	return out, nil
}

func (r *RevisionRepo) NextRevisionNumber(ctx context.Context, bundleID uuid.UUID) (int32, error) {
	const q = `SELECT COALESCE(MAX(revision_number), 0) + 1 FROM config_revisions WHERE bundle_id = $1`

	var next int32
	if err := r.ex.QueryRow(ctx, q, bundleID).Scan(&next); err != nil {
		return 0, mapPGError(err, "config revision")
	}
	return next, nil
}

func (r *RevisionRepo) ListByBundleID(ctx context.Context, bundleID uuid.UUID, limit, offset int) ([]*config.Revision, error) {
	limit, offset = normalizePagination(limit, offset)

	const q = `
		SELECT ` + revisionColumns + `
		FROM config_revisions
		WHERE bundle_id = $1
		ORDER BY revision_number DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.ex.Query(ctx, q, bundleID, limit, offset)
	if err != nil {
		return nil, mapPGError(err, "config revision")
	}
	defer rows.Close()

	result := make([]*config.Revision, 0)
	for rows.Next() {
		rev, scanErr := scanRevision(rows)
		if scanErr != nil {
			return nil, mapPGError(scanErr, "config revision")
		}
		result = append(result, rev)
	}
	if err := rows.Err(); err != nil {
		return nil, mapPGError(err, "config revision")
	}
	return result, nil
}

func scanRevision(s rowScanner) (*config.Revision, error) {
	var (
		out      config.Revision
		cfgBytes []byte
	)
	err := s.Scan(
		&out.ID,
		&out.BundleID,
		&out.RevisionNumber,
		&cfgBytes,
		&out.ChangedBy,
		&out.Description,
		&out.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	out.Config = cfgBytes
	return &out, nil
}
