package clientconfig

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"app-config-service/internal/domain/config"
	domerr "app-config-service/internal/domain/errors"
)

func TestGetActive_Execute(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	updatedAt := now.Add(-10 * time.Minute)
	rawCfg := json.RawMessage(`{"feature_flags":{"chat_lock":true}}`)
	android := config.PlatformAndroid

	published := &config.Bundle{
		Version: 7, Platform: &android, Status: config.StatusPublished,
		Config: rawCfg, UpdatedAt: updatedAt, PublishedAt: &now,
	}
	nilPubAt := &config.Bundle{
		Version: 7, Platform: &android, Status: config.StatusPublished,
		Config: rawCfg, UpdatedAt: updatedAt,
	}

	cases := []struct {
		name          string
		input         GetActiveInput
		bundle        *config.Bundle
		repoErr       error
		wantErr       bool
		wantKind      domerr.Kind
		wantCalled    bool
		wantNotMod    bool
		wantPublished time.Time
	}{
		{name: "valid android no etag", input: GetActiveInput{Platform: "android"}, bundle: published, wantCalled: true, wantPublished: now},
		{name: "valid matching etag", input: GetActiveInput{Platform: "android", IfNoneMatchVersion: 7}, bundle: published, wantCalled: true, wantNotMod: true},
		{name: "valid differing etag", input: GetActiveInput{Platform: "android", IfNoneMatchVersion: 6}, bundle: published, wantCalled: true, wantPublished: now},
		{name: "platform uppercase and spaces", input: GetActiveInput{Platform: " ANDROID "}, bundle: published, wantCalled: true, wantPublished: now},
		{name: "invalid platform", input: GetActiveInput{Platform: "linux"}, wantErr: true, wantKind: domerr.KindValidation},
		{name: "platform all rejected", input: GetActiveInput{Platform: "all"}, wantErr: true, wantKind: domerr.KindValidation},
		{name: "empty platform rejected", input: GetActiveInput{Platform: ""}, wantErr: true, wantKind: domerr.KindValidation},
		{name: "nil bundle returns not found", input: GetActiveInput{Platform: "android"}, wantErr: true, wantKind: domerr.KindNotFound, wantCalled: true},
		{name: "repo not found propagated", input: GetActiveInput{Platform: "android"}, repoErr: domerr.NotFound("missing"), wantErr: true, wantKind: domerr.KindNotFound, wantCalled: true},
		{name: "repo generic error is internal", input: GetActiveInput{Platform: "android"}, repoErr: errors.New("db failure"), wantErr: true, wantKind: domerr.KindInternal, wantCalled: true},
		{name: "nil published_at uses updated_at", input: GetActiveInput{Platform: "android"}, bundle: nilPubAt, wantCalled: true, wantPublished: updatedAt},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeActiveVersionRepo{bundle: tc.bundle, err: tc.repoErr}
			out, err := NewGetActive(repo, nil).Execute(context.Background(), tc.input)

			if repo.called != tc.wantCalled {
				t.Fatalf("repo.called = %v, want %v", repo.called, tc.wantCalled)
			}
			if tc.wantErr {
				if err == nil || domerr.KindOf(err) != tc.wantKind {
					t.Fatalf("err = %v (kind=%v), want kind %v", err, domerr.KindOf(err), tc.wantKind)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out.NotModified != tc.wantNotMod || out.Platform != android || out.Version != 7 || out.ETag != `"config-7"` {
				t.Fatalf("unexpected output: %+v", out)
			}
			if tc.wantNotMod {
				if out.Config != nil {
					t.Fatalf("expected nil Config when NotModified, got %s", out.Config)
				}
				return
			}
			if !out.PublishedAt.Equal(tc.wantPublished) || !bytes.Equal(out.Config, rawCfg) {
				t.Fatalf("unexpected body: publishedAt=%v config=%s", out.PublishedAt, out.Config)
			}
		})
	}
}

func TestGetActive_CacheBehavior(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	android := config.PlatformAndroid
	rawCfg := json.RawMessage(`{"general":{"app_name":"Messenger"}}`)
	bundle := &config.Bundle{
		Version: 5, Platform: &android, Status: config.StatusPublished,
		Config: rawCfg, UpdatedAt: now, PublishedAt: &now,
	}

	cases := []struct {
		name           string
		input          GetActiveInput
		cache          *fakeActiveConfigCache
		wantRepoCalled bool
		wantSetCalls   int
		wantNotMod     bool
	}{
		{
			name:  "cache hit bypasses repo",
			input: GetActiveInput{Platform: "android"},
			cache: &fakeActiveConfigCache{bundle: bundle, hit: true},
		},
		{
			name:       "cache hit with matching etag returns not modified without repo",
			input:      GetActiveInput{Platform: "android", IfNoneMatchVersion: 5},
			cache:      &fakeActiveConfigCache{bundle: bundle, hit: true},
			wantNotMod: true,
		},
		{
			name:           "cache miss queries repo and populates cache",
			input:          GetActiveInput{Platform: "android"},
			cache:          &fakeActiveConfigCache{hit: false},
			wantRepoCalled: true,
			wantSetCalls:   1,
		},
		{
			name:           "cache get error falls back to repo and populates cache",
			input:          GetActiveInput{Platform: "android"},
			cache:          &fakeActiveConfigCache{getErr: errors.New("redis down")},
			wantRepoCalled: true,
			wantSetCalls:   1,
		},
		{
			name:           "cache set error does not fail read",
			input:          GetActiveInput{Platform: "android"},
			cache:          &fakeActiveConfigCache{setErr: errors.New("redis write error")},
			wantRepoCalled: true,
			wantSetCalls:   1,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeActiveVersionRepo{bundle: bundle}
			out, err := NewGetActive(repo, tc.cache).Execute(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.called != tc.wantRepoCalled {
				t.Fatalf("repo.called = %v, want %v", repo.called, tc.wantRepoCalled)
			}
			if tc.cache.setCalls != tc.wantSetCalls {
				t.Fatalf("cache.setCalls = %d, want %d", tc.cache.setCalls, tc.wantSetCalls)
			}
			if out.NotModified != tc.wantNotMod || out.Version != 5 || out.ETag != `"config-5"` {
				t.Fatalf("unexpected output: %+v", out)
			}
			if tc.wantNotMod && out.Config != nil {
				t.Fatalf("expected nil Config when NotModified")
			}
		})
	}
}
