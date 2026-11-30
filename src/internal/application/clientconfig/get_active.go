package clientconfig

import (
	"context"
	"fmt"

	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
	domerr "app-config-service/internal/domain/errors"
)

type GetActive struct {
	repo port.ActiveVersionRepository
}

func NewGetActive(repo port.ActiveVersionRepository) *GetActive {
	return &GetActive{repo: repo}
}

func (u *GetActive) Execute(ctx context.Context, in GetActiveInput) (*GetActiveOutput, error) {
	platform, err := config.ParseClientPlatform(in.Platform)
	if err != nil {
		return nil, err
	}

	bundle, err := u.repo.GetActiveBundleByPlatform(ctx, platform)
	if err != nil {
		return nil, fmt.Errorf("get active client config: %w", err)
	}
	if bundle == nil {
		return nil, domerr.NotFound("active config bundle not found for platform")
	}

	if in.IfNoneMatchVersion > 0 && in.IfNoneMatchVersion == bundle.Version {
		return &GetActiveOutput{
			NotModified: true,
			ETag:        bundle.ETag(),
			Version:     bundle.Version,
			Platform:    platform,
		}, nil
	}

	publishedAt := bundle.UpdatedAt
	if bundle.PublishedAt != nil {
		publishedAt = *bundle.PublishedAt
	}

	return &GetActiveOutput{
		ETag:        bundle.ETag(),
		Version:     bundle.Version,
		Platform:    platform,
		PublishedAt: publishedAt,
		Config:      bundle.Config,
	}, nil
}
