package cart

import (
	"context"
	"testing"

	"minimall-lab/internal/user/domain"
)

type repoStub struct{}

func (repoStub) ListCartItems(ctx context.Context, userID string) ([]domain.CartItem, error) {
	return []domain.CartItem{}, nil
}
func (repoStub) UpsertCartItem(ctx context.Context, userID string, item domain.CartItem) ([]domain.CartItem, error) {
	return []domain.CartItem{item}, nil
}
func (repoStub) UpdateCartItemQty(ctx context.Context, userID, productID string, quantity int32) ([]domain.CartItem, error) {
	return []domain.CartItem{{ProductID: productID, Quantity: quantity}}, nil
}
func (repoStub) RemoveCartItem(ctx context.Context, userID, productID string) ([]domain.CartItem, error) {
	return []domain.CartItem{}, nil
}
func (repoStub) ClearCart(ctx context.Context, userID string) ([]domain.CartItem, error) {
	return []domain.CartItem{}, nil
}

type metricsStub struct{}

func (metricsStub) Record(op, result string) {}

func TestAddCartItem(t *testing.T) {
	svc := New(repoStub{}, metricsStub{}, func(ctx context.Context, userID string) error { return nil })
	items, err := svc.AddCartItem(context.Background(), "u1", "p1", "item", 100, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Quantity != 2 {
		t.Fatalf("unexpected items: %+v", items)
	}
}
