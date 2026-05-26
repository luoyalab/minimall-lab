package order

import (
	"context"

	"minimall-lab/internal/kit"
)

type Repository interface {
	CreateOrder(ctx context.Context, order Order, items []OrderItem, outbox kit.OutboxMessage) error
	GetOrder(ctx context.Context, orderID string) (Order, []OrderItem, error)
	UpdateStatus(ctx context.Context, orderID, status string) error
}
