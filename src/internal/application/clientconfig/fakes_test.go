package clientconfig

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
)

type fakeActiveVersionRepo struct {
	bundle         *config.Bundle
	err            error
	called         bool
	calledPlatform config.Platform
}

var _ port.ActiveVersionRepository = (*fakeActiveVersionRepo)(nil)

func (f *fakeActiveVersionRepo) GetByPlatform(context.Context, config.Platform) (*config.ActiveVersion, error) {
	return nil, errors.New("not implemented in fake")
}

func (f *fakeActiveVersionRepo) GetActiveBundleByPlatform(_ context.Context, platform config.Platform) (*config.Bundle, error) {
	f.called = true
	f.calledPlatform = platform
	return f.bundle, f.err
}

func (f *fakeActiveVersionRepo) ListAll(context.Context) ([]*config.ActiveVersion, error) {
	return nil, errors.New("not implemented in fake")
}

func (f *fakeActiveVersionRepo) Upsert(context.Context, config.Platform, uuid.UUID) (*config.ActiveVersion, error) {
	return nil, errors.New("not implemented in fake")
}
