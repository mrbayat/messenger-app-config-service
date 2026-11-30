package port

import "context"

type DatabaseHealth interface {
	HealthCheck(ctx context.Context) error
	Close() error
}
