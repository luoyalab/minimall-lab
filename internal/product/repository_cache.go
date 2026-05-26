package product

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type cachedRepository struct {
	inner Repository
	rdb   *redis.Client
	ttl   time.Duration
}

func NewCachedRepository(inner Repository, rdb *redis.Client) Repository {
	return &cachedRepository{inner: inner, rdb: rdb, ttl: time.Minute}
}

func (r *cachedRepository) cacheKey(productID string) string {
	return fmt.Sprintf("product:%s", productID)
}

func (r *cachedRepository) Upsert(ctx context.Context, productID, name string, price int64) error {
	if err := r.inner.Upsert(ctx, productID, name, price); err != nil {
		return err
	}
	_ = r.rdb.Del(ctx, r.cacheKey(productID)).Err()
	return nil
}

func (r *cachedRepository) SetImageKey(ctx context.Context, productID, objectKey string) error {
	if err := r.inner.SetImageKey(ctx, productID, objectKey); err != nil {
		return err
	}
	_ = r.rdb.Del(ctx, r.cacheKey(productID)).Err()
	return nil
}

func (r *cachedRepository) Get(ctx context.Context, productID string) (ProductItem, error) {
	key := r.cacheKey(productID)
	if raw, err := r.rdb.Get(ctx, key).Bytes(); err == nil {
		var item ProductItem
		if json.Unmarshal(raw, &item) == nil {
			return item, nil
		}
	}
	item, err := r.inner.Get(ctx, productID)
	if err != nil {
		return ProductItem{}, err
	}
	if b, err := json.Marshal(item); err == nil {
		_ = r.rdb.Set(ctx, key, b, r.ttl).Err()
	}
	return item, nil
}

func (r *cachedRepository) List(ctx context.Context) ([]ProductItem, error) {
	return r.inner.List(ctx)
}
