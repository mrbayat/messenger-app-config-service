package port

import "context"

type CacheHealth interface {
	HealthCheck(ctx context.Context) error
	Close() error
}
