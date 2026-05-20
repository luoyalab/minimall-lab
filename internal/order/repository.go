package order

import (
	"context"

	"minimall-lab/internal/kit"
)

type Repository interface {
	CreateOrder(ctx context.Context, order kit.Order, items []kit.OrderItem, outboxEvent kit.Event) error
	GetOrder(ctx context.Context, orderID string) (kit.Order, []kit.OrderItem, error)
	UpdateStatus(ctx context.Context, orderID, status string) error
}
