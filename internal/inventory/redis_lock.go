package inventory

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisLockRepository struct {
	inner Repository
	rdb   *redis.Client
}

func NewRedisLockRepository(inner Repository, rdb *redis.Client) Repository {
	if rdb == nil {
		return inner
	}
	return &redisLockRepository{inner: inner, rdb: rdb}
}

func (r *redisLockRepository) SetStock(ctx context.Context, productID string, quantity int) error {
	return r.inner.SetStock(ctx, productID, quantity)
}

func (r *redisLockRepository) GetStock(ctx context.Context, productID string) (int, error) {
	return r.inner.GetStock(ctx, productID)
}

func (r *redisLockRepository) RollbackStock(ctx context.Context, productID string, quantity int) error {
	return r.inner.RollbackStock(ctx, productID, quantity)
}

func (r *redisLockRepository) DeductStock(ctx context.Context, productID string, quantity int) (int, error) {
	key := fmt.Sprintf("inventory:deduct:%s", productID)
	ok, err := r.rdb.SetNX(ctx, key, "1", 5*time.Second).Result()
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, fmt.Errorf("inventory lock busy for %s", productID)
	}
	defer func() { _ = r.rdb.Del(ctx, key).Err() }()
	return r.inner.DeductStock(ctx, productID, quantity)
}
