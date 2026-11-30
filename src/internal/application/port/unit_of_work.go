package port

import "context"

type TxRepos interface{}

type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context, repos TxRepos) error) error
}
