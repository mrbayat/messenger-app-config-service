package redis

import (
	"errors"
	"strings"
	"time"
)

type Config struct {
	Addr         string
	Password     string
	DB           int
	PoolSize     int
	MaxRetries   int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.Addr) == "" {
		return errors.New("redis: address is required")
	}
	if c.DB < 0 {
		return errors.New("redis: db must be >= 0")
	}
	if c.PoolSize < 0 {
		return errors.New("redis: pool size must be >= 0")
	}
	if c.MaxRetries < 0 {
		return errors.New("redis: max retries must be >= 0")
	}
	return nil
}
