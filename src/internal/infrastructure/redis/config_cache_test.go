package redis

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"app-config-service/internal/domain/config"
)

func TestActiveConfigKey(t *testing.T) {
	t.Parallel()

	if got := activeConfigKey(config.PlatformAndroid); got != "appcfg:active:android" {
		t.Fatalf("activeConfigKey(android) = %q, want %q", got, "appcfg:active:android")
	}
	if got := activeConfigKey(config.PlatformWeb); got != "appcfg:active:web" {
		t.Fatalf("activeConfigKey(web) = %q, want %q", got, "appcfg:active:web")
	}
}

func TestNewConfigCache_TTL(t *testing.T) {
	t.Parallel()

	c := NewConfigCache(nil, 0)
	if c.ttl != DefaultActiveConfigTTL {
		t.Fatalf("default ttl = %v, want %v", c.ttl, DefaultActiveConfigTTL)
	}

	custom := NewConfigCache(nil, 5*time.Minute)
	if custom.ttl != 5*time.Minute {
		t.Fatalf("custom ttl = %v, want %v", custom.ttl, 5*time.Minute)
	}
}

func TestConfigCache_NilClientSafe(t *testing.T) {
	t.Parallel()

	c := NewConfigCache(nil, 0)
	ctx := context.Background()

	bundle, hit, err := c.GetActiveBundle(ctx, config.PlatformAndroid)
	if bundle != nil || hit || err != nil {
		t.Fatalf("GetActiveBundle(nil client) = (%v, %v, %v), want (nil, false, nil)", bundle, hit, err)
	}

	if err := c.SetActiveBundle(ctx, config.PlatformAndroid, &config.Bundle{Version: 1}); err != nil {
		t.Fatalf("SetActiveBundle(nil client) = %v, want nil", err)
	}
	if err := c.DeleteActiveBundle(ctx, config.PlatformAndroid); err != nil {
		t.Fatalf("DeleteActiveBundle(nil client) = %v, want nil", err)
	}
}

func TestConfigCache_BundleJSONRoundTrip(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	android := config.PlatformAndroid
	orig := &config.Bundle{
		Version:     9,
		Platform:    &android,
		Status:      config.StatusPublished,
		Config:      json.RawMessage(`{"general":{"app_name":"Messenger"}}`),
		UpdatedAt:   now,
		PublishedAt: &now,
	}

	raw, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded config.Bundle
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Version != orig.Version || decoded.Platform == nil || *decoded.Platform != android || string(decoded.Config) != string(orig.Config) {
		t.Fatalf("round-trip mismatch: got %+v", decoded)
	}
}
