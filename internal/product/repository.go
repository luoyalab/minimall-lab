package product

import "context"

type Repository interface {
	// Legacy sellable unit (sku_id)
	UpsertLegacyProduct(ctx context.Context, skuID, title, categoryID, brandID, spec string, price int64) error
	SetSkuImageKey(ctx context.Context, skuID, objectKey string) error
	GetSellable(ctx context.Context, skuID string) (ProductItem, error)
	ListSellable(ctx context.Context, f ListProductsFilter) ([]ProductItem, int64, error)

	// Categories & brands
	UpsertCategory(ctx context.Context, c Category) error
	ListCategories(ctx context.Context) ([]Category, error)
	UpsertBrand(ctx context.Context, b Brand) error
	ListBrands(ctx context.Context) ([]Brand, error)

	// SPU
	CreateSpu(ctx context.Context, s Spu) error
	GetSpu(ctx context.Context, spuID string) (Spu, error)
	ListSpus(ctx context.Context, f ListSpusFilter) ([]Spu, int64, error)
	SetSpuImageKey(ctx context.Context, spuID, objectKey string) error

	// SKU
	CreateSku(ctx context.Context, s Sku) error
	GetSku(ctx context.Context, skuID string) (Sku, error)
	ListSkusBySpu(ctx context.Context, spuID string) ([]Sku, error)
	UpdateSkuStatus(ctx context.Context, skuID, status string) error
}
