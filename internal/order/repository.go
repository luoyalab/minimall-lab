package order

import (
	"context"

	"minimall-lab/internal/kit"
)

type Repository interface {
	CreateOrder(ctx context.Context, order Order, items []OrderItem, outbox kit.OutboxMessage) error
	GetOrder(ctx context.Context, orderID string) (Order, []OrderItem, error)
	UpdateStatus(ctx context.Context, orderID, status string) error
	UpdateStatusIfCurrent(ctx context.Context, orderID, fromStatus, toStatus string) (bool, error)
	ListTimedOutPendingOrders(ctx context.Context, createdBeforeUnix int64, limit int) ([]Order, error)
}
