package product

import (
	"context"

	"minimall-lab/internal/kit/errors"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) CreateProduct(ctx context.Context, productID, name string, price int64) (ProductItem, error) {
	if err := s.repo.Upsert(ctx, productID, name, price); err != nil {
		return ProductItem{}, err
	}
	return ProductItem{ProductID: productID, Name: name, Price: price}, nil
}

func (s *Service) GetProduct(ctx context.Context, productID string) (ProductItem, error) {
	name, price, err := s.repo.Get(ctx, productID)
	if err != nil {
		return ProductItem{}, errors.ErrProductNotFound.Wrap("product not found", "productID", productID)
	}
	return ProductItem{ProductID: productID, Name: name, Price: price}, nil
}

func (s *Service) ListProducts(ctx context.Context) ([]ProductItem, error) {
	return s.repo.List(ctx)
}
