package repo

import (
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
		{name: "nil error", err: nil, wantNil: true},
		{name: "pgx ErrNoRows", err: pgx.ErrNoRows, wantKind: domerr.KindNotFound},
		{name: "unique violation 23505", err: &pgconn.PgError{Code: "23505"}, wantKind: domerr.KindConflict},
		{name: "foreign key violation 23503", err: &pgconn.PgError{Code: "23503"}, wantKind: domerr.KindPrecondition},
		{name: "check violation 23514", err: &pgconn.PgError{Code: "23514"}, wantKind: domerr.KindValidation},
		{name: "invalid text representation 22P02", err: &pgconn.PgError{Code: "22P02"}, wantKind: domerr.KindValidation},
		{name: "immutability trigger P0001", err: &pgconn.PgError{Code: "P0001", Message: "published config bundle cannot be deleted"}, wantKind: domerr.KindPrecondition},
		{name: "unmapped pg error", err: &pgconn.PgError{Code: "40001"}, wantKind: domerr.KindInternal},
		{name: "unknown generic error", err: stderrors.New("connection reset"), wantKind: domerr.KindInternal},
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
