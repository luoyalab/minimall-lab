package analytics

import (
	"context"
	"time"

	"minimall-lab/internal/readmodel"
)

// Repository is the CQRS query-store (read model + aggregates).
type Repository interface {
	readmodel.CDCWriter
	UpsertReadModel(ctx context.Context, orderID, userID, status string, amount int64) error
	MarkOrderPaid(ctx context.Context, orderID, paymentID string, amount int64) error
	IncrDailyOrderCreated(ctx context.Context, day time.Time) error
	IncrDailyPaid(ctx context.Context, day time.Time, amount int64) error

	Overview(ctx context.Context) (totalOrders, paidOrders int64, revenue int64, err error)
	ListOrders(ctx context.Context, q OrderQuery) ([]OrderReadModel, int64, error)
	DailyStats(ctx context.Context, q DailyStatsQuery) ([]DailyStatRow, error)
	ProductSales(ctx context.Context, limit int) ([]ProductSalesRow, error)
	CDCCheckpoint(ctx context.Context, streamName string) (file string, pos uint64, updatedAt *time.Time, found bool, err error)
}

// ProductSalesRow is SKU-level rollup from CDC-fed line items.
type ProductSalesRow struct {
	ProductID string
	Quantity  int64
	Revenue   int64
}

// DailyStatRow is one day in the pre-aggregated stats table.
type DailyStatRow struct {
	StatDate   time.Time
	OrderCount int64
	PaidCount  int64
	Revenue    int64
}
