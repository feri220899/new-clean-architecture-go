package cache

import (
	"context"
	"fmt"

	"github.com/newapp/backend/internal/config"
	"github.com/redis/go-redis/v9"
)

// NewRedisClient membuat client Redis untuk keperluan caching.
func NewRedisClient(cfg *config.Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       0,
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect redis: %w", err)
	}
	return client, nil
}
