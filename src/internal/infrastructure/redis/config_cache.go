package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"app-config-service/internal/application/port"
	"app-config-service/internal/domain/config"
)

const DefaultActiveConfigTTL = 24 * time.Hour

type ConfigCache struct {
	client *Client
	ttl    time.Duration
}

var _ port.ActiveConfigCache = (*ConfigCache)(nil)

func NewConfigCache(client *Client, ttl time.Duration) *ConfigCache {
	if ttl <= 0 {
		ttl = DefaultActiveConfigTTL
	}
	return &ConfigCache{
		client: client,
		ttl:    ttl,
	}
}

func activeConfigKey(platform config.Platform) string {
	return Key("active", string(platform))
}

func (c *ConfigCache) GetActiveBundle(ctx context.Context, platform config.Platform) (*config.Bundle, bool, error) {
	if c == nil || c.client == nil || c.client.Raw() == nil {
		return nil, false, nil
	}

	raw, err := c.client.Raw().Get(ctx, activeConfigKey(platform)).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("redis get active config: %w", err)
	}

	var bundle config.Bundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return nil, false, fmt.Errorf("decode cached active config: %w", err)
	}
	return &bundle, true, nil
}

func (c *ConfigCache) SetActiveBundle(ctx context.Context, platform config.Platform, bundle *config.Bundle) error {
	if c == nil || c.client == nil || c.client.Raw() == nil || bundle == nil {
		return nil
	}

	payload, err := json.Marshal(bundle)
	if err != nil {
		return fmt.Errorf("encode active config: %w", err)
	}
	if err := c.client.Raw().Set(ctx, activeConfigKey(platform), payload, c.ttl).Err(); err != nil {
		return fmt.Errorf("redis set active config: %w", err)
	}
	return nil
}

func (c *ConfigCache) DeleteActiveBundle(ctx context.Context, platform config.Platform) error {
	if c == nil || c.client == nil || c.client.Raw() == nil {
		return nil
	}
	if err := c.client.Raw().Del(ctx, activeConfigKey(platform)).Err(); err != nil {
		return fmt.Errorf("redis delete active config: %w", err)
	}
	return nil
}
