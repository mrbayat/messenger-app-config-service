package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"app-config-service/internal/application/port"
	"app-config-service/internal/infrastructure/postgres/repo"
)

type UnitOfWork struct {
	db *DB
}

var _ port.UnitOfWork = (*UnitOfWork)(nil)

func NewUnitOfWork(db *DB) *UnitOfWork {
	return &UnitOfWork{db: db}
}

func (u *UnitOfWork) Do(ctx context.Context, fn func(ctx context.Context, repos port.TxRepos) error) error {
	return u.db.WithTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, newTxRepoSet(tx))
	})
}

type txRepoSet struct {
	bundles        *repo.BundleRepo
	settings       *repo.SettingRepo
	revisions      *repo.RevisionRepo
	activeVersions *repo.ActiveVersionRepo
	featureFlags   *repo.FeatureFlagRepo
}

var _ port.TxRepos = (*txRepoSet)(nil)

func newTxRepoSet(ex repo.Executor) *txRepoSet {
	return &txRepoSet{
		bundles:        repo.NewBundleRepo(ex),
		settings:       repo.NewSettingRepo(ex),
		revisions:      repo.NewRevisionRepo(ex),
		activeVersions: repo.NewActiveVersionRepo(ex),
		featureFlags:   repo.NewFeatureFlagRepo(ex),
	}
}

func (s *txRepoSet) Bundles() port.BundleRepository               { return s.bundles }
func (s *txRepoSet) Settings() port.SettingRepository             { return s.settings }
func (s *txRepoSet) Revisions() port.RevisionRepository           { return s.revisions }
func (s *txRepoSet) ActiveVersions() port.ActiveVersionRepository { return s.activeVersions }
func (s *txRepoSet) FeatureFlags() port.FeatureFlagRepository     { return s.featureFlags }
