package clientconfig

import (
	"context"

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

func (f *fakeActiveVersionRepo) GetActiveBundleByPlatform(_ context.Context, platform config.Platform) (*config.Bundle, error) {
	f.called = true
	f.calledPlatform = platform
	return f.bundle, f.err
}

type fakeActiveConfigCache struct {
	bundle   *config.Bundle
	hit      bool
	getErr   error
	setErr   error
	getCalls int
	setCalls int
}

var _ port.ActiveConfigCache = (*fakeActiveConfigCache)(nil)

func (f *fakeActiveConfigCache) GetActiveBundle(context.Context, config.Platform) (*config.Bundle, bool, error) {
	f.getCalls++
	return f.bundle, f.hit, f.getErr
}

func (f *fakeActiveConfigCache) SetActiveBundle(_ context.Context, _ config.Platform, bundle *config.Bundle) error {
	f.setCalls++
	f.bundle = bundle
	return f.setErr
}
