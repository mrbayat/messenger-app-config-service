package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"app-config-service/internal/application/port"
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
	ex Executor
}

func newTxRepoSet(ex Executor) *txRepoSet {
	return &txRepoSet{ex: ex}
}
