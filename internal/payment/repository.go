package payment

import (
	"context"

	"minimall-lab/internal/kit"
)

type Repository interface {
	CreatePayment(ctx context.Context, p Payment, outbox kit.OutboxMessage) error
	PayOrder(ctx context.Context, orderID string) (Payment, error)
	GetPayment(ctx context.Context, paymentID string) (Payment, error)
}
