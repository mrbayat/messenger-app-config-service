package repo

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	domerr "app-config-service/internal/domain/errors"
)

const (
	defaultPageLimit = 50
	maxPageLimit     = 200
)

type Executor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
	CopyFrom(ctx context.Context, table pgx.Identifier, cols []string, src pgx.CopyFromSource) (int64, error)
}

type primaryRowQuerier interface {
	QueryRowPrimary(ctx context.Context, sql string, args ...any) pgx.Row
}

func queryRowWrite(ctx context.Context, ex Executor, sql string, args ...any) pgx.Row {
	if pq, ok := ex.(primaryRowQuerier); ok {
		return pq.QueryRowPrimary(ctx, sql, args...)
	}
	return ex.QueryRow(ctx, sql, args...)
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

func normalizePagination(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = defaultPageLimit
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func defaultJSONObject(raw json.RawMessage) []byte {
	if len(raw) == 0 {
		return []byte("{}")
	}
	return raw
}
