package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"app-config-service/internal/domain/config"
	domerr "app-config-service/internal/domain/errors"
)

type stubRow struct {
	scanFn func(dest ...any) error
}

func (r stubRow) Scan(dest ...any) error {
	return r.scanFn(dest...)
}

type stubExecutor struct {
	row pgx.Row
}

func (e stubExecutor) QueryRow(context.Context, string, ...any) pgx.Row {
	return e.row
}

func TestActiveVersionRepo_GetActiveBundleByPlatform(t *testing.T) {
	t.Parallel()

	t.Run("returns scanned bundle", func(t *testing.T) {
		t.Parallel()
		id := uuid.New()
		now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
		plat := "android"

		repo := NewActiveVersionRepo(stubExecutor{
			row: stubRow{scanFn: func(dest ...any) error {
				*(dest[0].(*uuid.UUID)) = id
				*(dest[1].(*int64)) = 4
				*(dest[2].(**string)) = &plat
				*(dest[4].(*[]byte)) = []byte(`{"general":{"app_name":"quantum"}}`)
				*(dest[5].(*string)) = "published"
				*(dest[6].(*string)) = "seed"
				*(dest[7].(*int32)) = 0
				*(dest[9].(*time.Time)) = now
				*(dest[10].(*time.Time)) = now
				*(dest[11].(**time.Time)) = &now
				return nil
			}},
		})

		b, err := repo.GetActiveBundleByPlatform(context.Background(), config.PlatformAndroid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if b.ID != id || b.Version != 4 || b.Platform == nil || *b.Platform != config.PlatformAndroid || b.Status != config.StatusPublished {
			t.Fatalf("unexpected bundle: %+v", b)
		}
	})

	t.Run("maps pgx.ErrNoRows to NotFound", func(t *testing.T) {
		t.Parallel()
		repo := NewActiveVersionRepo(stubExecutor{
			row: stubRow{scanFn: func(...any) error { return pgx.ErrNoRows }},
		})
		_, err := repo.GetActiveBundleByPlatform(context.Background(), config.PlatformIOS)
		if err == nil || domerr.KindOf(err) != domerr.KindNotFound {
			t.Fatalf("expected NotFound, got %v", err)
		}
	})

	t.Run("maps unexpected error to Internal", func(t *testing.T) {
		t.Parallel()
		repo := NewActiveVersionRepo(stubExecutor{
			row: stubRow{scanFn: func(...any) error { return errors.New("connection lost") }},
		})
		_, err := repo.GetActiveBundleByPlatform(context.Background(), config.PlatformWeb)
		if err == nil || domerr.KindOf(err) != domerr.KindInternal {
			t.Fatalf("expected Internal, got %v", err)
		}
	})
}
