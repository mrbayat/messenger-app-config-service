package port

import (
	"context"

	"github.com/google/uuid"

	"app-config-service/internal/domain/config"
)

type BundleRepository interface {
	CreateDraft(ctx context.Context, bundle *config.Bundle) (*config.Bundle, error)
	CreatePublished(ctx context.Context, bundle *config.Bundle) (*config.Bundle, error)
	GetByID(ctx context.Context, id uuid.UUID) (*config.Bundle, error)
	GetByVersion(ctx context.Context, version int64) (*config.Bundle, error)
	ListPublished(ctx context.Context, platform *config.Platform, limit, offset int) ([]*config.Bundle, error)
	TouchDraftWithLock(ctx context.Context, id uuid.UUID, expectedLockVersion int32, description *string) (*config.Bundle, error)
	Archive(ctx context.Context, id uuid.UUID) error
}

type SettingRepository interface {
	Upsert(ctx context.Context, setting *config.Setting) (*config.Setting, error)
	GetByBundleAndPlatform(ctx context.Context, bundleID uuid.UUID, platform config.Platform) (*config.Setting, error)
	ListByBundleID(ctx context.Context, bundleID uuid.UUID) ([]*config.Setting, error)
	DeleteByBundleAndPlatform(ctx context.Context, bundleID uuid.UUID, platform config.Platform) error
}

type RevisionRepository interface {
	Create(ctx context.Context, revision *config.Revision) (*config.Revision, error)
	NextRevisionNumber(ctx context.Context, bundleID uuid.UUID) (int32, error)
	ListByBundleID(ctx context.Context, bundleID uuid.UUID, limit, offset int) ([]*config.Revision, error)
}

type ActiveVersionRepository interface {
	GetByPlatform(ctx context.Context, platform config.Platform) (*config.ActiveVersion, error)
	GetActiveBundleByPlatform(ctx context.Context, platform config.Platform) (*config.Bundle, error)
	ListAll(ctx context.Context) ([]*config.ActiveVersion, error)
	Upsert(ctx context.Context, platform config.Platform, bundleID uuid.UUID) (*config.ActiveVersion, error)
}

type FeatureFlagRepository interface {
	CreateDefinition(ctx context.Context, def *config.FeatureFlagDefinition) (*config.FeatureFlagDefinition, error)
	GetDefinitionByID(ctx context.Context, id uuid.UUID) (*config.FeatureFlagDefinition, error)
	GetDefinitionByKey(ctx context.Context, flagKey string) (*config.FeatureFlagDefinition, error)
	ListDefinitions(ctx context.Context) ([]*config.FeatureFlagDefinition, error)
	UpdateDefinition(ctx context.Context, def *config.FeatureFlagDefinition) (*config.FeatureFlagDefinition, error)
	UpsertFlag(ctx context.Context, flag *config.FeatureFlag) (*config.FeatureFlag, error)
	GetFlagByDefinitionID(ctx context.Context, definitionID uuid.UUID) (*config.FeatureFlag, error)
	ListAllWithDefinitions(ctx context.Context) ([]*config.FeatureFlagWithDefinition, error)
}
