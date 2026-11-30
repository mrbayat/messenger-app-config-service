package repo

import (
	"context"
	stderrors "errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	domerr "app-config-service/internal/domain/errors"
)

func TestMapPGError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		err      error
		wantKind domerr.Kind
		wantNil  bool
	}{
		{
			name:    "nil error",
			err:     nil,
			wantNil: true,
		},
		{
			name:     "pgx ErrNoRows",
			err:      pgx.ErrNoRows,
			wantKind: domerr.KindNotFound,
		},
		{
			name:     "unique violation 23505",
			err:      &pgconn.PgError{Code: "23505"},
			wantKind: domerr.KindConflict,
		},
		{
			name:     "foreign key violation 23503",
			err:      &pgconn.PgError{Code: "23503"},
			wantKind: domerr.KindPrecondition,
		},
		{
			name:     "check violation 23514",
			err:      &pgconn.PgError{Code: "23514"},
			wantKind: domerr.KindValidation,
		},
		{
			name:     "invalid text representation 22P02",
			err:      &pgconn.PgError{Code: "22P02"},
			wantKind: domerr.KindValidation,
		},
		{
			name:     "immutability trigger P0001",
			err:      &pgconn.PgError{Code: "P0001", Message: "published config bundle cannot be deleted"},
			wantKind: domerr.KindPrecondition,
		},
		{
			name:     "unmapped pg error",
			err:      &pgconn.PgError{Code: "40001"},
			wantKind: domerr.KindInternal,
		},
		{
			name:     "unknown generic error",
			err:      stderrors.New("connection reset"),
			wantKind: domerr.KindInternal,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := mapPGError(tc.err, "config bundle")
			if tc.wantNil {
				if got != nil {
					t.Fatalf("expected nil, got %v", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("expected error, got nil")
			}
			if kind := domerr.KindOf(got); kind != tc.wantKind {
				t.Fatalf("KindOf(%v) = %v, want %v", got, kind, tc.wantKind)
			}
		})
	}
}

func TestNormalizePagination(t *testing.T) {
	t.Parallel()

	l, o := normalizePagination(0, -5)
	if l != defaultPageLimit || o != 0 {
		t.Fatalf("normalizePagination(0, -5) = (%d, %d), want (%d, 0)", l, o, defaultPageLimit)
	}

	l, o = normalizePagination(999, 10)
	if l != maxPageLimit || o != 10 {
		t.Fatalf("normalizePagination(999, 10) = (%d, %d), want (%d, 10)", l, o, maxPageLimit)
	}
}

type stubExecutor struct {
	queryRowCalls int
}

func (s *stubExecutor) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (s *stubExecutor) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, nil }
func (s *stubExecutor) QueryRow(context.Context, string, ...any) pgx.Row {
	s.queryRowCalls++
	return nil
}
func (s *stubExecutor) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults { return nil }
func (s *stubExecutor) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, nil
}

type stubPrimaryExecutor struct {
	stubExecutor
	primaryCalls int
}

func (s *stubPrimaryExecutor) QueryRowPrimary(context.Context, string, ...any) pgx.Row {
	s.primaryCalls++
	return nil
}

func TestQueryRowWrite_RoutesToPrimaryWhenSupported(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	plain := &stubExecutor{}
	queryRowWrite(ctx, plain, "INSERT INTO t VALUES (1) RETURNING id")
	if plain.queryRowCalls != 1 {
		t.Fatalf("expected fallback QueryRow call, got %d", plain.queryRowCalls)
	}

	primary := &stubPrimaryExecutor{}
	queryRowWrite(ctx, primary, "INSERT INTO t VALUES (1) RETURNING id")
	if primary.primaryCalls != 1 || primary.queryRowCalls != 0 {
		t.Fatalf("expected QueryRowPrimary=1 QueryRow=0, got primary=%d queryRow=%d", primary.primaryCalls, primary.queryRowCalls)
	}
}
