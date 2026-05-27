package product

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

type Service struct {
	repo    Repository
	assets  *kit.AssetStore
	metrics *Metrics
}

func NewService(repo Repository, assets *kit.AssetStore, metrics *Metrics) *Service {
	return &Service{repo: repo, assets: assets, metrics: metrics}
}

// --- Legacy (product_id = sku_id) ---

func (s *Service) CreateProduct(ctx context.Context, productID, name string, price int64, categoryID, brandID, spec string) (ProductItem, error) {
	productID = strings.TrimSpace(productID)
	if productID == "" {
		return ProductItem{}, errors.ErrBadRequestErr.Wrap("product_id is required")
	}
	if spec == "" {
		spec = "默认"
	}
	if err := s.repo.UpsertLegacyProduct(ctx, productID, name, categoryID, brandID, spec, price); err != nil {
		s.metrics.Record("create", kit.MetricResultFailure)
		return ProductItem{}, err
	}
	s.metrics.Record("create", kit.MetricResultSuccess)
	return s.GetProduct(ctx, productID)
}

func (s *Service) GetProduct(ctx context.Context, productID string) (ProductItem, error) {
	item, err := s.repo.GetSellable(ctx, productID)
	if err != nil {
		if err == sql.ErrNoRows {
			s.metrics.Record("get", kit.MetricResultFailure)
			return ProductItem{}, errors.ErrProductNotFound.Wrap("product not found", "productID", productID)
		}
		s.metrics.Record("get", kit.MetricResultFailure)
		return ProductItem{}, err
	}
	if item.Status == StatusOffSale {
		return ProductItem{}, errors.ErrProductNotFound.Wrap("product off sale", "productID", productID)
	}
	s.metrics.Record("get", kit.MetricResultSuccess)
	return s.withSellableImage(ctx, item)
}

func (s *Service) ListProducts(ctx context.Context, f ListProductsFilter) ([]ProductItem, int64, error) {
	items, total, err := s.repo.ListSellable(ctx, f)
	if err != nil {
		s.metrics.Record("list", kit.MetricResultFailure)
		return nil, 0, err
	}
	s.metrics.Record("list", kit.MetricResultSuccess)
	for i := range items {
		items[i].Name = displayName(items[i].Name, items[i].Spec)
		items[i], _ = s.withSellableImage(ctx, items[i])
	}
	return items, total, nil
}

func (s *Service) IssueImageUploadURL(ctx context.Context, productID string) (uploadURL, objectKey string, err error) {
	if _, err := s.repo.GetSellable(ctx, productID); err != nil {
		s.metrics.Record("image_upload_url", kit.MetricResultFailure)
		return "", "", errors.ErrProductNotFound.Wrap("product not found", "productID", productID)
	}
	if s.assets == nil {
		return "", "", fmt.Errorf("object storage is not configured")
	}
	objectKey = s.assets.ObjectKey(productID)
	uploadURL, err = s.assets.PresignPut(ctx, objectKey, 15*time.Minute)
	if err != nil {
		s.metrics.Record("image_upload_url", kit.MetricResultFailure)
		return "", "", err
	}
	s.metrics.Record("image_upload_url", kit.MetricResultSuccess)
	return uploadURL, objectKey, nil
}

func (s *Service) ConfirmProductImage(ctx context.Context, productID, objectKey string) (ProductItem, error) {
	if s.assets == nil {
		return ProductItem{}, fmt.Errorf("object storage is not configured")
	}
	if objectKey != s.assets.ObjectKey(productID) {
		return ProductItem{}, fmt.Errorf("object key mismatch")
	}
	if err := s.repo.SetSkuImageKey(ctx, productID, objectKey); err != nil {
		s.metrics.Record("image_confirm", kit.MetricResultFailure)
		return ProductItem{}, errors.ErrProductNotFound.Wrap("product not found", "productID", productID)
	}
	s.metrics.Record("image_confirm", kit.MetricResultSuccess)
	return s.GetProduct(ctx, productID)
}

// --- Catalog ---

func (s *Service) CreateCategory(ctx context.Context, categoryID, name, parentID string, sortOrder int) (Category, error) {
	if categoryID == "" {
		categoryID = kit.NewID("cat")
	}
	c := Category{CategoryID: categoryID, Name: name, ParentID: parentID, SortOrder: sortOrder}
	if err := s.repo.UpsertCategory(ctx, c); err != nil {
		return Category{}, err
	}
	s.metrics.Record("category_create", kit.MetricResultSuccess)
	return c, nil
}

func (s *Service) ListCategories(ctx context.Context) ([]Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *Service) CreateBrand(ctx context.Context, brandID, name string) (Brand, error) {
	if brandID == "" {
		brandID = kit.NewID("brd")
	}
	b := Brand{BrandID: brandID, Name: name}
	if err := s.repo.UpsertBrand(ctx, b); err != nil {
		return Brand{}, err
	}
	s.metrics.Record("brand_create", kit.MetricResultSuccess)
	return b, nil
}

func (s *Service) ListBrands(ctx context.Context) ([]Brand, error) {
	return s.repo.ListBrands(ctx)
}

func (s *Service) CreateSpu(ctx context.Context, spuID, title, categoryID, brandID, description, status string) (Spu, error) {
	if spuID == "" {
		spuID = kit.NewID("spu")
	}
	if status == "" {
		status = StatusOnSale
	}
	if err := validateStatus(status); err != nil {
		return Spu{}, errors.ErrBadRequestErr.Wrap(err.Error())
	}
	spu := Spu{SpuID: spuID, Title: title, CategoryID: categoryID, BrandID: brandID, Description: description, Status: status}
	if err := s.repo.CreateSpu(ctx, spu); err != nil {
		return Spu{}, err
	}
	s.metrics.Record("spu_create", kit.MetricResultSuccess)
	return spu, nil
}

func (s *Service) GetSpu(ctx context.Context, spuID string) (Spu, error) {
	spu, err := s.repo.GetSpu(ctx, spuID)
	if err != nil {
		if err == sql.ErrNoRows {
			return Spu{}, errors.ErrProductNotFound.Wrap("spu not found", "spuID", spuID)
		}
		return Spu{}, err
	}
	return s.withSpuImage(ctx, spu)
}

func (s *Service) ListSpus(ctx context.Context, f ListSpusFilter) ([]Spu, int64, error) {
	items, total, err := s.repo.ListSpus(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	for i := range items {
		items[i], _ = s.withSpuImage(ctx, items[i])
	}
	return items, total, nil
}

func (s *Service) CreateSku(ctx context.Context, skuID, spuID, spec string, price int64, status string) (Sku, error) {
	if skuID == "" {
		skuID = kit.NewID("sku")
	}
	if status == "" {
		status = StatusOnSale
	}
	if err := validateStatus(status); err != nil {
		return Sku{}, errors.ErrBadRequestErr.Wrap(err.Error())
	}
	if _, err := s.repo.GetSpu(ctx, spuID); err != nil {
		if err == sql.ErrNoRows {
			return Sku{}, errors.ErrProductNotFound.Wrap("spu not found", "spuID", spuID)
		}
		return Sku{}, err
	}
	sku := Sku{SkuID: skuID, SpuID: spuID, Spec: spec, Price: price, Status: status}
	if err := s.repo.CreateSku(ctx, sku); err != nil {
		return Sku{}, err
	}
	out, err := s.repo.GetSku(ctx, skuID)
	if err != nil {
		return Sku{}, err
	}
	s.metrics.Record("sku_create", kit.MetricResultSuccess)
	return s.withSkuImage(ctx, out)
}

func (s *Service) GetSku(ctx context.Context, skuID string) (Sku, error) {
	sku, err := s.repo.GetSku(ctx, skuID)
	if err != nil {
		if err == sql.ErrNoRows {
			return Sku{}, errors.ErrProductNotFound.Wrap("sku not found", "skuID", skuID)
		}
		return Sku{}, err
	}
	return s.withSkuImage(ctx, sku)
}

func (s *Service) ListSkusBySpu(ctx context.Context, spuID string) ([]Sku, error) {
	items, err := s.repo.ListSkusBySpu(ctx, spuID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i], _ = s.withSkuImage(ctx, items[i])
	}
	return items, nil
}

func (s *Service) UpdateSkuStatus(ctx context.Context, skuID, status string) (Sku, error) {
	if err := validateStatus(status); err != nil {
		return Sku{}, errors.ErrBadRequestErr.Wrap(err.Error())
	}
	if err := s.repo.UpdateSkuStatus(ctx, skuID, status); err != nil {
		if err == sql.ErrNoRows {
			return Sku{}, errors.ErrProductNotFound.Wrap("sku not found", "skuID", skuID)
		}
		return Sku{}, err
	}
	return s.GetSku(ctx, skuID)
}

func (s *Service) withSellableImage(ctx context.Context, item ProductItem) (ProductItem, error) {
	key := item.ImageObjectKey
	if key == "" {
		spu, err := s.repo.GetSpu(ctx, item.SpuID)
		if err == nil {
			key = spu.ImageObjectKey
		}
	}
	if key == "" || s.assets == nil {
		item.Name = displayName(item.Name, item.Spec)
		return item, nil
	}
	url, err := s.assets.PresignGet(ctx, key, time.Hour)
	if err != nil {
		return item, err
	}
	item.ImageURL = url
	item.Name = displayName(item.Name, item.Spec)
	return item, nil
}

func (s *Service) withSpuImage(ctx context.Context, spu Spu) (Spu, error) {
	if spu.ImageObjectKey == "" || s.assets == nil {
		return spu, nil
	}
	url, err := s.assets.PresignGet(ctx, spu.ImageObjectKey, time.Hour)
	if err != nil {
		return spu, err
	}
	spu.ImageURL = url
	return spu, nil
}

func (s *Service) withSkuImage(ctx context.Context, sku Sku) (Sku, error) {
	key := sku.ImageObjectKey
	if key == "" {
		spu, err := s.repo.GetSpu(ctx, sku.SpuID)
		if err == nil {
			key = spu.ImageObjectKey
		}
	}
	if key == "" || s.assets == nil {
		return sku, nil
	}
	url, err := s.assets.PresignGet(ctx, key, time.Hour)
	if err != nil {
		return sku, err
	}
	sku.ImageURL = url
	return sku, nil
}
