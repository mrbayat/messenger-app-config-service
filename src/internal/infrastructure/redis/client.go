package redis

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/matfagroup/otelkit/rediskit"
	goredis "github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"

	"app-config-service/internal/application/port"
)

const (
	defaultPoolSize     = 50
	defaultDialTimeout  = 5 * time.Second
	defaultReadTimeout  = 3 * time.Second
	defaultWriteTimeout = 3 * time.Second
)

var ErrClientClosed = errors.New("redis: client closed")

type Client struct {
	raw       *goredis.Client
	closeOnce sync.Once
	closeErr  error
}

var _ port.CacheHealth = (*Client)(nil)

func New(ctx context.Context, cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	opts := &goredis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     withDefaultInt(cfg.PoolSize, defaultPoolSize),
		MaxRetries:   cfg.MaxRetries,
		DialTimeout:  withDefaultDuration(cfg.DialTimeout, defaultDialTimeout),
		ReadTimeout:  withDefaultDuration(cfg.ReadTimeout, defaultReadTimeout),
		WriteTimeout: withDefaultDuration(cfg.WriteTimeout, defaultWriteTimeout),
		MaintNotificationsConfig: &maintnotifications.Config{
			Mode: maintnotifications.ModeDisabled,
		},
	}

	raw := goredis.NewClient(opts)
	if err := rediskit.Instrument(raw); err != nil {
		_ = raw.Close()
		return nil, fmt.Errorf("redis: instrument client: %w", err)
	}

	pingCtx := ctx
	var cancel context.CancelFunc
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		pingCtx, cancel = context.WithTimeout(ctx, opts.DialTimeout)
		defer cancel()
	}

	if err := raw.Ping(pingCtx).Err(); err != nil {
		_ = raw.Close()
		return nil, fmt.Errorf("redis: startup ping: %w", err)
	}

	return &Client{raw: raw}, nil
}

func (c *Client) Raw() *goredis.Client {
	if c == nil {
		return nil
	}
	return c.raw
}

func (c *Client) HealthCheck(ctx context.Context) error {
	if c == nil || c.raw == nil {
		return ErrClientClosed
	}
	if err := c.raw.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis ping: %w", err)
	}
	return nil
}

func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	c.closeOnce.Do(func() {
		if c.raw != nil {
			c.closeErr = c.raw.Close()
		}
	})
	return c.closeErr
}

func withDefaultInt(v, fallback int) int {
	if v <= 0 {
		return fallback
	}
	return v
}

func withDefaultDuration(v, fallback time.Duration) time.Duration {
	if v <= 0 {
		return fallback
	}
	return v
}
