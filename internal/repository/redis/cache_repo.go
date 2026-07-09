package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// CacheRepository membungkus operasi cache umum dan mengimplementasikan
// usecase.Cache.
type CacheRepository struct {
	client *redis.Client
}

func NewCacheRepository(client *redis.Client) *CacheRepository {
	return &CacheRepository{client: client}
}

func (c *CacheRepository) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	return c.client.Set(ctx, key, value, ttl).Err()
}

func (c *CacheRepository) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

func (c *CacheRepository) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}
