package product

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisLockStockRepo struct {
	inner StockRepository
	rdb   *redis.Client
}

func NewRedisLockStockRepository(inner StockRepository, rdb *redis.Client) StockRepository {
	if rdb == nil {
		return inner
	}
	return &redisLockStockRepo{inner: inner, rdb: rdb}
}

func (r *redisLockStockRepo) SetStock(ctx context.Context, productID string, quantity int) error {
	return r.inner.SetStock(ctx, productID, quantity)
}

func (r *redisLockStockRepo) GetStock(ctx context.Context, productID string) (int, error) {
	return r.inner.GetStock(ctx, productID)
}

func (r *redisLockStockRepo) RollbackStock(ctx context.Context, productID string, quantity int) error {
	return r.inner.RollbackStock(ctx, productID, quantity)
}

func (r *redisLockStockRepo) DeductStock(ctx context.Context, productID string, quantity int) (int, error) {
	key := fmt.Sprintf("product:stock:deduct:%s", productID)
	ok, err := r.rdb.SetNX(ctx, key, "1", 5*time.Second).Result()
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, fmt.Errorf("stock lock busy for %s", productID)
	}
	defer func() { _ = r.rdb.Del(ctx, key).Err() }()
	return r.inner.DeductStock(ctx, productID, quantity)
}
