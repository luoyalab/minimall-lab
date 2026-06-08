package cart

import (
	"context"
	"database/sql"
	"strings"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
	"minimall-lab/internal/user/domain"
)

type Repository interface {
	ListCartItems(ctx context.Context, userID string) ([]domain.CartItem, error)
	UpsertCartItem(ctx context.Context, userID string, item domain.CartItem) ([]domain.CartItem, error)
	UpdateCartItemQty(ctx context.Context, userID, productID string, quantity int32) ([]domain.CartItem, error)
	RemoveCartItem(ctx context.Context, userID, productID string) ([]domain.CartItem, error)
	ClearCart(ctx context.Context, userID string) ([]domain.CartItem, error)
}

type Metrics interface {
	Record(op, result string)
}

type UserGuard func(ctx context.Context, userID string) error

type Service struct {
	repo    Repository
	metrics Metrics
	guard   UserGuard
}

func New(repo Repository, metrics Metrics, guard UserGuard) *Service {
	return &Service{repo: repo, metrics: metrics, guard: guard}
}

func (s *Service) mutate(ctx context.Context, userID, op string, fn func() ([]domain.CartItem, error)) ([]domain.CartItem, error) {
	if err := s.guard(ctx, userID); err != nil {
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

func (s *Service) GetCart(ctx context.Context, userID string) ([]domain.CartItem, error) {
	return s.mutate(ctx, userID, "cart_get", func() ([]domain.CartItem, error) {
		return s.repo.ListCartItems(ctx, userID)
	})
}

func (s *Service) AddCartItem(ctx context.Context, userID, productID, productName string, priceCents int64, quantity int32) ([]domain.CartItem, error) {
	productID = strings.TrimSpace(productID)
	productName = strings.TrimSpace(productName)
	if productID == "" || productName == "" || priceCents < 0 {
		return nil, errors.ErrBadRequestErr.Wrap("product_id, product_name and price are required")
	}
	if quantity <= 0 {
		quantity = 1
	}
	item := domain.CartItem{ProductID: productID, ProductName: productName, PriceCents: priceCents, Quantity: quantity}
	return s.mutate(ctx, userID, "cart_add", func() ([]domain.CartItem, error) {
		return s.repo.UpsertCartItem(ctx, userID, item)
	})
}

func (s *Service) UpdateCartItem(ctx context.Context, userID, productID string, quantity int32) ([]domain.CartItem, error) {
	if quantity <= 0 {
		return nil, errors.ErrBadRequestErr.Wrap("quantity must be positive")
	}
	return s.mutate(ctx, userID, "cart_update", func() ([]domain.CartItem, error) {
		return s.repo.UpdateCartItemQty(ctx, userID, productID, quantity)
	})
}

func (s *Service) RemoveCartItem(ctx context.Context, userID, productID string) ([]domain.CartItem, error) {
	return s.mutate(ctx, userID, "cart_remove", func() ([]domain.CartItem, error) {
		return s.repo.RemoveCartItem(ctx, userID, productID)
	})
}

func (s *Service) ClearCart(ctx context.Context, userID string) ([]domain.CartItem, error) {
	return s.mutate(ctx, userID, "cart_clear", func() ([]domain.CartItem, error) {
		return s.repo.ClearCart(ctx, userID)
	})
}
