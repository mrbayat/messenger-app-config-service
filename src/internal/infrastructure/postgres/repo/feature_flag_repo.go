package repo

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
	domerr "app-config-service/internal/domain/errors"
)

const (
	flagDefColumns = `id, title, flag_key, description, created_at, updated_at`
	flagColumns    = `id, definition_id, is_enabled, platforms, created_at, updated_at`
)

type FeatureFlagRepo struct {
	ex Executor
}

var _ port.FeatureFlagRepository = (*FeatureFlagRepo)(nil)

func NewFeatureFlagRepo(ex Executor) *FeatureFlagRepo { return &FeatureFlagRepo{ex: ex} }

func (r *FeatureFlagRepo) CreateDefinition(ctx context.Context, def *config.FeatureFlagDefinition) (*config.FeatureFlagDefinition, error) {
	if def == nil {
		return nil, domerr.Validation("feature flag definition is required")
	}
	const q = `INSERT INTO feature_flag_definitions (title, flag_key, description) VALUES ($1, $2, $3) RETURNING ` + flagDefColumns
	out, err := scanFlagDefinition(queryRowWrite(ctx, r.ex, q, def.Title, def.FlagKey, def.Description))
	if err != nil {
		return nil, mapPGError(err, "feature flag definition")
	}
	return out, nil
}

func (r *FeatureFlagRepo) GetDefinitionByID(ctx context.Context, id uuid.UUID) (*config.FeatureFlagDefinition, error) {
	const q = `SELECT ` + flagDefColumns + ` FROM feature_flag_definitions WHERE id = $1`
	out, err := scanFlagDefinition(r.ex.QueryRow(ctx, q, id))
	if err != nil {
		return nil, mapPGError(err, "feature flag definition")
	}
	return out, nil
}

func (r *FeatureFlagRepo) GetDefinitionByKey(ctx context.Context, flagKey string) (*config.FeatureFlagDefinition, error) {
	const q = `SELECT ` + flagDefColumns + ` FROM feature_flag_definitions WHERE flag_key = $1`
	out, err := scanFlagDefinition(r.ex.QueryRow(ctx, q, flagKey))
	if err != nil {
		return nil, mapPGError(err, "feature flag definition")
	}
	return out, nil
}

func (r *FeatureFlagRepo) ListDefinitions(ctx context.Context) ([]*config.FeatureFlagDefinition, error) {
	const q = `SELECT ` + flagDefColumns + ` FROM feature_flag_definitions ORDER BY flag_key ASC`
	rows, err := r.ex.Query(ctx, q)
	if err != nil {
		return nil, mapPGError(err, "feature flag definition")
	}
	defer rows.Close()

	result := make([]*config.FeatureFlagDefinition, 0)
	for rows.Next() {
		d, scanErr := scanFlagDefinition(rows)
		if scanErr != nil {
			return nil, mapPGError(scanErr, "feature flag definition")
		}
		result = append(result, d)
	}
	if err := rows.Err(); err != nil {
		return nil, mapPGError(err, "feature flag definition")
	}
	return result, nil
}

func (r *FeatureFlagRepo) UpdateDefinition(ctx context.Context, def *config.FeatureFlagDefinition) (*config.FeatureFlagDefinition, error) {
	if def == nil {
		return nil, domerr.Validation("feature flag definition is required")
	}
	const q = `UPDATE feature_flag_definitions SET title = $2, description = $3, updated_at = NOW() WHERE id = $1 RETURNING ` + flagDefColumns
	out, err := scanFlagDefinition(queryRowWrite(ctx, r.ex, q, def.ID, def.Title, def.Description))
	if err != nil {
		return nil, mapPGError(err, "feature flag definition")
	}
	return out, nil
}

func (r *FeatureFlagRepo) UpsertFlag(ctx context.Context, flag *config.FeatureFlag) (*config.FeatureFlag, error) {
	if flag == nil {
		return nil, domerr.Validation("feature flag is required")
	}
	platforms := flag.Platforms
	if platforms == nil {
		platforms = []config.Platform{}
	}
	platformsJSON, err := json.Marshal(platforms)
	if err != nil {
		return nil, domerr.Validation("invalid feature flag platforms")
	}

	const q = `INSERT INTO feature_flags (definition_id, is_enabled, platforms)
		VALUES ($1, $2, $3)
		ON CONFLICT (definition_id)
		DO UPDATE SET is_enabled = EXCLUDED.is_enabled, platforms = EXCLUDED.platforms, updated_at = NOW()
		RETURNING ` + flagColumns

	out, err := scanFlag(queryRowWrite(ctx, r.ex, q, flag.DefinitionID, flag.IsEnabled, platformsJSON))
	if err != nil {
		return nil, mapPGError(err, "feature flag")
	}
	return out, nil
}

func (r *FeatureFlagRepo) GetFlagByDefinitionID(ctx context.Context, definitionID uuid.UUID) (*config.FeatureFlag, error) {
	const q = `SELECT ` + flagColumns + ` FROM feature_flags WHERE definition_id = $1`
	out, err := scanFlag(r.ex.QueryRow(ctx, q, definitionID))
	if err != nil {
		return nil, mapPGError(err, "feature flag")
	}
	return out, nil
}

func (r *FeatureFlagRepo) ListAllWithDefinitions(ctx context.Context) ([]*config.FeatureFlagWithDefinition, error) {
	const q = `SELECT d.id, d.title, d.flag_key, d.description, d.created_at, d.updated_at,
		       f.id, f.definition_id, f.is_enabled, f.platforms, f.created_at, f.updated_at
		FROM feature_flag_definitions d
		INNER JOIN feature_flags f ON f.definition_id = d.id
		ORDER BY d.flag_key ASC`

	rows, err := r.ex.Query(ctx, q)
	if err != nil {
		return nil, mapPGError(err, "feature flag")
	}
	defer rows.Close()

	result := make([]*config.FeatureFlagWithDefinition, 0)
	for rows.Next() {
		var (
			item          config.FeatureFlagWithDefinition
			platformsJSON []byte
		)
		if scanErr := rows.Scan(
			&item.Definition.ID, &item.Definition.Title, &item.Definition.FlagKey,
			&item.Definition.Description, &item.Definition.CreatedAt, &item.Definition.UpdatedAt,
			&item.Flag.ID, &item.Flag.DefinitionID, &item.Flag.IsEnabled,
			&platformsJSON, &item.Flag.CreatedAt, &item.Flag.UpdatedAt,
		); scanErr != nil {
			return nil, mapPGError(scanErr, "feature flag")
		}
		if err := json.Unmarshal(platformsJSON, &item.Flag.Platforms); err != nil {
			return nil, &domerr.Error{Kind: domerr.KindInternal, Message: "decode feature flag platforms", Err: err}
		}
		result = append(result, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, mapPGError(err, "feature flag")
	}
	return result, nil
}

func scanFlagDefinition(s rowScanner) (*config.FeatureFlagDefinition, error) {
	var d config.FeatureFlagDefinition
	if err := s.Scan(&d.ID, &d.Title, &d.FlagKey, &d.Description, &d.CreatedAt, &d.UpdatedAt); err != nil {
		return nil, err
	}
	return &d, nil
}

func scanFlag(s rowScanner) (*config.FeatureFlag, error) {
	var (
		f             config.FeatureFlag
		platformsJSON []byte
	)
	if err := s.Scan(&f.ID, &f.DefinitionID, &f.IsEnabled, &platformsJSON, &f.CreatedAt, &f.UpdatedAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(platformsJSON, &f.Platforms); err != nil {
		return nil, err
	}
	return &f, nil
}
