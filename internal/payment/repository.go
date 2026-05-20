package payment

import (
	"context"

	"minimall-lab/internal/kit"
)

type Repository interface {
	CreatePayment(ctx context.Context, payment kit.Payment, event kit.Event) error
	PayOrder(ctx context.Context, orderID string, event kit.Event) (kit.Payment, error)
	GetPayment(ctx context.Context, paymentID string) (kit.Payment, error)
}
