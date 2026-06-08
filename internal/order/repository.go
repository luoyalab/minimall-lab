package order

import (
	"context"
	"time"

	"minimall-lab/internal/kit"
)

type Repository interface {
	CreateOrder(ctx context.Context, order Order, items []OrderItem, outbox kit.OutboxMessage) error
	GetOrder(ctx context.Context, orderID string) (Order, []OrderItem, error)
	GetOrderByIdempotency(ctx context.Context, key string) (Order, []OrderItem, error)
	UpdateStatus(ctx context.Context, orderID, status string) error
	UpdateStatusIfCurrent(ctx context.Context, orderID, fromStatus, toStatus string) (bool, error)
	WithAdvisoryLock(ctx context.Context, lockName string, fn func(context.Context) error) (bool, error)
	ListTimedOutPendingOrders(ctx context.Context, createdBeforeUnix int64, limit int) ([]Order, error)
	ListUserOrders(ctx context.Context, userID, status string, page, pageSize int) ([]Order, int64, error)
	UpsertCompensationTask(ctx context.Context, orderID, taskType, lastError string, nextAttemptAt time.Time) error
	ListDueCompensationTasks(ctx context.Context, taskType string, now time.Time, limit int) ([]CompensationTask, error)
	MarkCompensationTaskDone(ctx context.Context, taskID int64) error
}
