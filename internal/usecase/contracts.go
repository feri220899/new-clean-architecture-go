package usecase

import (
	"context"
	"time"
)

// Cache adalah kontrak key-value store (diimplementasi repository/redis).
// Didefinisikan di layer usecase agar layer ini tidak bergantung langsung ke
// library Redis — sesuai prinsip dependency inversion.
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}
