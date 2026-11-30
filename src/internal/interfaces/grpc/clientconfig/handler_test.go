package clientconfig

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"

	clientconfigv1 "app-config-service/gen/proto/clientconfig/v1"
	appclientconfig "app-config-service/internal/application/clientconfig"
	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
	domerr "app-config-service/internal/domain/errors"
)

type fakeActiveVersionRepo struct {
	bundle *config.Bundle
	err    error
}

var _ port.ActiveVersionRepository = (*fakeActiveVersionRepo)(nil)

func (f *fakeActiveVersionRepo) GetByPlatform(context.Context, config.Platform) (*config.ActiveVersion, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeActiveVersionRepo) GetActiveBundleByPlatform(context.Context, config.Platform) (*config.Bundle, error) {
	return f.bundle, f.err
}

func (f *fakeActiveVersionRepo) ListAll(context.Context) ([]*config.ActiveVersion, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeActiveVersionRepo) Upsert(context.Context, config.Platform, uuid.UUID) (*config.ActiveVersion, error) {
	return nil, errors.New("not implemented")
}

func ctxWithPlatform(platform string) context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-client-platform", platform))
}

func TestHandler_GetActiveClientConfig(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	android := config.PlatformAndroid
	rawCfg := json.RawMessage(`{"general":{"app_name":"quantum"}}`)
	bundle := &config.Bundle{
		Version:     3,
		Platform:    &android,
		Status:      config.StatusPublished,
		Config:      rawCfg,
		UpdatedAt:   now,
		PublishedAt: &now,
	}

	t.Run("full config response", func(t *testing.T) {
		t.Parallel()
		h := NewHandler(appclientconfig.NewGetActive(&fakeActiveVersionRepo{bundle: bundle}, nil))
		resp, err := h.GetActiveClientConfig(ctxWithPlatform("android"), &clientconfigv1.GetActiveClientConfigRequest{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.GetNotModified() {
			t.Fatalf("expected NotModified == false")
		}
		if resp.GetEtag() != `"config-3"` || resp.GetVersion() != 3 || resp.GetPlatform() != "android" {
			t.Fatalf("unexpected metadata: %+v", resp)
		}
		if resp.GetPublishedAt() == nil || !resp.GetPublishedAt().AsTime().Equal(now) {
			t.Fatalf("unexpected PublishedAt: %v", resp.GetPublishedAt())
		}
		if !bytes.Equal(resp.GetConfigJson(), rawCfg) {
			t.Fatalf("unexpected ConfigJson: %s", resp.GetConfigJson())
		}
	})

	t.Run("not modified response", func(t *testing.T) {
		t.Parallel()
		h := NewHandler(appclientconfig.NewGetActive(&fakeActiveVersionRepo{bundle: bundle}, nil))
		resp, err := h.GetActiveClientConfig(ctxWithPlatform("android"), &clientconfigv1.GetActiveClientConfigRequest{
			IfNoneMatchVersion: 3,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !resp.GetNotModified() {
			t.Fatalf("expected NotModified == true")
		}
		if resp.GetEtag() != `"config-3"` || resp.GetVersion() != 3 || resp.GetPlatform() != "android" {
			t.Fatalf("unexpected metadata: %+v", resp)
		}
		if resp.GetPublishedAt() != nil || resp.GetConfigJson() != nil {
			t.Fatalf("expected nil PublishedAt and ConfigJson, got publishedAt=%v config=%s", resp.GetPublishedAt(), resp.GetConfigJson())
		}
	})

	t.Run("nil request returns validation error", func(t *testing.T) {
		t.Parallel()
		h := NewHandler(appclientconfig.NewGetActive(&fakeActiveVersionRepo{bundle: bundle}, nil))
		_, err := h.GetActiveClientConfig(ctxWithPlatform("android"), nil)
		if err == nil || domerr.KindOf(err) != domerr.KindValidation {
			t.Fatalf("expected validation error, got %v", err)
		}
	})

	t.Run("missing x-client-platform header returns validation error", func(t *testing.T) {
		t.Parallel()
		h := NewHandler(appclientconfig.NewGetActive(&fakeActiveVersionRepo{bundle: bundle}, nil))
		_, err := h.GetActiveClientConfig(context.Background(), &clientconfigv1.GetActiveClientConfigRequest{})
		if err == nil || domerr.KindOf(err) != domerr.KindValidation {
			t.Fatalf("expected validation error, got %v", err)
		}
	})

	t.Run("invalid platform header returns validation error", func(t *testing.T) {
		t.Parallel()
		h := NewHandler(appclientconfig.NewGetActive(&fakeActiveVersionRepo{bundle: bundle}, nil))
		_, err := h.GetActiveClientConfig(ctxWithPlatform("all"), &clientconfigv1.GetActiveClientConfigRequest{})
		if err == nil || domerr.KindOf(err) != domerr.KindValidation {
			t.Fatalf("expected validation error, got %v", err)
		}
	})

	t.Run("missing active bundle returns not found", func(t *testing.T) {
		t.Parallel()
		h := NewHandler(appclientconfig.NewGetActive(&fakeActiveVersionRepo{err: domerr.NotFound("missing")}, nil))
		_, err := h.GetActiveClientConfig(ctxWithPlatform("ios"), &clientconfigv1.GetActiveClientConfigRequest{})
		if err == nil || domerr.KindOf(err) != domerr.KindNotFound {
			t.Fatalf("expected not found error, got %v", err)
		}
	})
}
