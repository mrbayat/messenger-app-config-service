package bootstrap

import (
	"context"
	"fmt"

	"app-config-service/internal/infrastructure/config"
	"app-config-service/internal/infrastructure/redis"
)

func (a *App) initRedis(ctx context.Context) error {
	client, err := redis.New(ctx, mapRedisConfig(a.cfg.Redis))
	if err != nil {
		return fmt.Errorf("init redis: %w", err)
	}
	a.redis = client
	a.lifecycle.Register("redis", func(context.Context) error {
		return client.Close()
	})
	return nil
}

func mapRedisConfig(cfg config.RedisConfig) redis.Config {
	return redis.Config{
		Addr:         cfg.Address(),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MaxRetries:   cfg.MaxRetries,
		DialTimeout:  cfg.DialTimeout.Duration(),
		ReadTimeout:  cfg.ReadTimeout.Duration(),
		WriteTimeout: cfg.WriteTimeout.Duration(),
	}
}
