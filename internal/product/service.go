package product

import (
	"context"
	"fmt"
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

func (s *Service) CreateProduct(ctx context.Context, productID, name string, price int64) (ProductItem, error) {
	if err := s.repo.Upsert(ctx, productID, name, price); err != nil {
		s.metrics.Record("create", kit.MetricResultFailure)
		return ProductItem{}, err
	}
	s.metrics.Record("create", kit.MetricResultSuccess)
	return ProductItem{ProductID: productID, Name: name, Price: price}, nil
}

func (s *Service) GetProduct(ctx context.Context, productID string) (ProductItem, error) {
	item, err := s.repo.Get(ctx, productID)
	if err != nil {
		s.metrics.Record("get", kit.MetricResultFailure)
		return ProductItem{}, errors.ErrProductNotFound.Wrap("product not found", "productID", productID)
	}
	s.metrics.Record("get", kit.MetricResultSuccess)
	return s.withImageURL(ctx, item)
}

func (s *Service) ListProducts(ctx context.Context) ([]ProductItem, error) {
	items, err := s.repo.List(ctx)
	if err != nil {
		s.metrics.Record("list", kit.MetricResultFailure)
		return nil, err
	}
	s.metrics.Record("list", kit.MetricResultSuccess)
	for i := range items {
		items[i], _ = s.withImageURL(ctx, items[i])
	}
	return items, nil
}

func (s *Service) IssueImageUploadURL(ctx context.Context, productID string) (uploadURL, objectKey string, err error) {
	if _, err := s.repo.Get(ctx, productID); err != nil {
		s.metrics.Record("image_upload_url", kit.MetricResultFailure)
		return "", "", errors.ErrProductNotFound.Wrap("product not found", "productID", productID)
	}
	if s.assets == nil {
		s.metrics.Record("image_upload_url", kit.MetricResultFailure)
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
		s.metrics.Record("image_confirm", kit.MetricResultFailure)
		return ProductItem{}, fmt.Errorf("object storage is not configured")
	}
	expected := s.assets.ObjectKey(productID)
	if objectKey != expected {
		s.metrics.Record("image_confirm", kit.MetricResultFailure)
		return ProductItem{}, fmt.Errorf("object key mismatch")
	}
	if err := s.repo.SetImageKey(ctx, productID, objectKey); err != nil {
		s.metrics.Record("image_confirm", kit.MetricResultFailure)
		return ProductItem{}, errors.ErrProductNotFound.Wrap("product not found", "productID", productID)
	}
	s.metrics.Record("image_confirm", kit.MetricResultSuccess)
	return s.GetProduct(ctx, productID)
}

func (s *Service) withImageURL(ctx context.Context, item ProductItem) (ProductItem, error) {
	if item.ImageObjectKey == "" || s.assets == nil {
		return item, nil
	}
	url, err := s.assets.PresignGet(ctx, item.ImageObjectKey, time.Hour)
	if err != nil {
		return item, err
	}
	item.ImageURL = url
	return item, nil
}
