package port

import "context"

type TxRepos interface {
	Bundles() BundleRepository
	Settings() SettingRepository
	Revisions() RevisionRepository
	ActiveVersions() ActiveVersionRepository
	FeatureFlags() FeatureFlagRepository
}

type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context, repos TxRepos) error) error
}
