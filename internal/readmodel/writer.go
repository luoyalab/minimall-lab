// Package readmodel defines contracts for CQRS read-side projection without
// coupling ingest paths (CDC, event consumers) to a specific service package.
package readmodel

import (
	"context"
	"time"
)

// CDCWriter applies command-store row snapshots to the read model (binlog path).
type CDCWriter interface {
	UpsertOrderFromCDC(ctx context.Context, orderID, userID, status string, amount int64, createdAt time.Time) error
	DeleteOrderFromCDC(ctx context.Context, orderID string) error
	UpsertOrderItemFromCDC(ctx context.Context, orderID, productID string, quantity int, price int64, createdAt time.Time) error
	DeleteOrderItemFromCDC(ctx context.Context, orderID, productID string) error
	ApplyPaymentFromCDC(ctx context.Context, paymentID, orderID, status string, amount int64, updatedAt time.Time) error
}
