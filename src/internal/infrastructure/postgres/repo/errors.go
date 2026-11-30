package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	domerr "app-config-service/internal/domain/errors"
)

type Executor interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type rowScanner interface {
	Scan(dest ...any) error
}

func mapPGError(err error, resource string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domerr.NotFound(resource + " not found")
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domerr.Conflict(resource + " already exists")
		case "23503":
			return domerr.Precondition(resource + " reference constraint violated")
		case "23514":
			return domerr.Validation(resource + " failed constraint check")
		case "22P02":
			return domerr.Validation("invalid " + resource + " format")
		case "P0001":
			msg := pgErr.Message
			if msg == "" {
				msg = resource + " precondition failed"
			}
			return domerr.Precondition(msg)
		}
	}

	return &domerr.Error{
		Kind:    domerr.KindInternal,
		Message: "database error for " + resource,
		Err:     err,
	}
}
