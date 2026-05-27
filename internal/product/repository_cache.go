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

func (r *cachedRepository) cacheKey(skuID string) string {
	return fmt.Sprintf("product:sku:%s", skuID)
}

func (r *cachedRepository) invalidate(ctx context.Context, skuID string) {
	_ = r.rdb.Del(ctx, r.cacheKey(skuID)).Err()
}

func (r *cachedRepository) UpsertLegacyProduct(ctx context.Context, skuID, title, categoryID, brandID, spec string, price int64) error {
	if err := r.inner.UpsertLegacyProduct(ctx, skuID, title, categoryID, brandID, spec, price); err != nil {
		return err
	}
	r.invalidate(ctx, skuID)
	return nil
}

func (r *cachedRepository) SetSkuImageKey(ctx context.Context, skuID, objectKey string) error {
	if err := r.inner.SetSkuImageKey(ctx, skuID, objectKey); err != nil {
		return err
	}
	r.invalidate(ctx, skuID)
	return nil
}

func (r *cachedRepository) GetSellable(ctx context.Context, skuID string) (ProductItem, error) {
	key := r.cacheKey(skuID)
	if raw, err := r.rdb.Get(ctx, key).Bytes(); err == nil {
		var item ProductItem
		if json.Unmarshal(raw, &item) == nil {
			return item, nil
		}
	}
	item, err := r.inner.GetSellable(ctx, skuID)
	if err != nil {
		return ProductItem{}, err
	}
	if b, err := json.Marshal(item); err == nil {
		_ = r.rdb.Set(ctx, key, b, r.ttl).Err()
	}
	return item, nil
}

func (r *cachedRepository) ListSellable(ctx context.Context, f ListProductsFilter) ([]ProductItem, int64, error) {
	return r.inner.ListSellable(ctx, f)
}

func (r *cachedRepository) UpsertCategory(ctx context.Context, c Category) error {
	return r.inner.UpsertCategory(ctx, c)
}
func (r *cachedRepository) ListCategories(ctx context.Context) ([]Category, error) {
	return r.inner.ListCategories(ctx)
}
func (r *cachedRepository) UpsertBrand(ctx context.Context, b Brand) error {
	return r.inner.UpsertBrand(ctx, b)
}
func (r *cachedRepository) ListBrands(ctx context.Context) ([]Brand, error) {
	return r.inner.ListBrands(ctx)
}
func (r *cachedRepository) CreateSpu(ctx context.Context, s Spu) error {
	return r.inner.CreateSpu(ctx, s)
}
func (r *cachedRepository) GetSpu(ctx context.Context, spuID string) (Spu, error) {
	return r.inner.GetSpu(ctx, spuID)
}
func (r *cachedRepository) ListSpus(ctx context.Context, f ListSpusFilter) ([]Spu, int64, error) {
	return r.inner.ListSpus(ctx, f)
}
func (r *cachedRepository) SetSpuImageKey(ctx context.Context, spuID, objectKey string) error {
	return r.inner.SetSpuImageKey(ctx, spuID, objectKey)
}
func (r *cachedRepository) CreateSku(ctx context.Context, s Sku) error {
	if err := r.inner.CreateSku(ctx, s); err != nil {
		return err
	}
	r.invalidate(ctx, s.SkuID)
	return nil
}
func (r *cachedRepository) GetSku(ctx context.Context, skuID string) (Sku, error) {
	return r.inner.GetSku(ctx, skuID)
}
func (r *cachedRepository) ListSkusBySpu(ctx context.Context, spuID string) ([]Sku, error) {
	return r.inner.ListSkusBySpu(ctx, spuID)
}
func (r *cachedRepository) UpdateSkuStatus(ctx context.Context, skuID, status string) error {
	if err := r.inner.UpdateSkuStatus(ctx, skuID, status); err != nil {
		return err
	}
	r.invalidate(ctx, skuID)
	return nil
}
