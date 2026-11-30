package port

import (
	"context"

	"app-config-service/internal/domain/config"
)

type ActiveVersionRepository interface {
	GetActiveBundleByPlatform(ctx context.Context, platform config.Platform) (*config.Bundle, error)
}
