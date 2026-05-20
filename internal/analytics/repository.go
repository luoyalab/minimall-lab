package analytics

import "context"

type Repository interface {
	UpsertReadModel(ctx context.Context, orderID, userID, status string, amount int64) error
	UpdatePaymentStatus(ctx context.Context, orderID, paymentID string) error
	Overview(ctx context.Context) (totalOrders, paidOrders int64, revenue int64, err error)
}
