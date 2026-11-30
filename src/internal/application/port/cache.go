package port

import (
	"context"

	"app-config-service/internal/domain/config"
)

type CacheHealth interface {
	HealthCheck(ctx context.Context) error
	Close() error
}

type ActiveConfigCache interface {
	GetActiveBundle(ctx context.Context, platform config.Platform) (*config.Bundle, bool, error)
	SetActiveBundle(ctx context.Context, platform config.Platform, bundle *config.Bundle) error
	DeleteActiveBundle(ctx context.Context, platform config.Platform) error
}
