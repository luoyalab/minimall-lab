package product

import (
	"context"

	"minimall-lab/internal/kit/errors"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) CreateProduct(ctx context.Context, productID, name string, price int64) (map[string]any, error) {
	if err := s.repo.Upsert(ctx, productID, name, price); err != nil {
		return nil, err
	}
	return map[string]any{"productID": productID, "name": name, "price": price}, nil
}

func (s *Service) GetProduct(ctx context.Context, productID string) (map[string]any, error) {
	name, price, err := s.repo.Get(ctx, productID)
	if err != nil {
		return nil, errors.ErrProductNotFound.Wrap("product not found", "productID", productID)
	}
	return map[string]any{"productID": productID, "name": name, "price": price}, nil
}

func (s *Service) ListProducts(ctx context.Context) (map[string]any, error) {
	items, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	var products []any
	for _, item := range items {
		products = append(products, map[string]any{"productID": item.ProductID, "name": item.Name, "price": item.Price})
	}
	return map[string]any{"products": products}, nil
}
