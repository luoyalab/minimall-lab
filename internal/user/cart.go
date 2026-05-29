package user

import (
	"context"
	"database/sql"
	"strings"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

func (s *Service) mutateCart(ctx context.Context, userID, op string, fn func() ([]CartItem, error)) ([]CartItem, error) {
	if err := s.ensureUser(ctx, userID); err != nil {
		return nil, err
	}
	items, err := fn()
	if err != nil {
		s.metrics.Record(op, kit.MetricResultFailure)
		if err == sql.ErrNoRows {
			return nil, errors.ErrNotFoundErr.Wrap("cart item not found")
		}
		return nil, err
	}
	s.metrics.Record(op, kit.MetricResultSuccess)
	return items, nil
}

func (s *Service) GetCart(ctx context.Context, userID string) ([]CartItem, error) {
	return s.mutateCart(ctx, userID, "cart_get", func() ([]CartItem, error) {
		return s.repo.ListCartItems(ctx, userID)
	})
}

func (s *Service) AddCartItem(ctx context.Context, userID, productID, productName string, priceCents int64, quantity int32) ([]CartItem, error) {
	productID = strings.TrimSpace(productID)
	productName = strings.TrimSpace(productName)
	if productID == "" || productName == "" || priceCents < 0 {
		return nil, errors.ErrBadRequestErr.Wrap("product_id, product_name and price are required")
	}
	if quantity <= 0 {
		quantity = 1
	}
	item := CartItem{ProductID: productID, ProductName: productName, PriceCents: priceCents, Quantity: quantity}
	return s.mutateCart(ctx, userID, "cart_add", func() ([]CartItem, error) {
		return s.repo.UpsertCartItem(ctx, userID, item)
	})
}

func (s *Service) UpdateCartItem(ctx context.Context, userID, productID string, quantity int32) ([]CartItem, error) {
	if quantity <= 0 {
		return nil, errors.ErrBadRequestErr.Wrap("quantity must be positive")
	}
	return s.mutateCart(ctx, userID, "cart_update", func() ([]CartItem, error) {
		return s.repo.UpdateCartItemQty(ctx, userID, productID, quantity)
	})
}

func (s *Service) RemoveCartItem(ctx context.Context, userID, productID string) ([]CartItem, error) {
	return s.mutateCart(ctx, userID, "cart_remove", func() ([]CartItem, error) {
		return s.repo.RemoveCartItem(ctx, userID, productID)
	})
}

func (s *Service) ClearCart(ctx context.Context, userID string) ([]CartItem, error) {
	return s.mutateCart(ctx, userID, "cart_clear", func() ([]CartItem, error) {
		return s.repo.ClearCart(ctx, userID)
	})
}
