package payment

import (
	"context"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreatePayment(ctx context.Context, orderID string, amount int64) (Payment, error) {
	paymentID := kit.NewID("pay")
	p := Payment{PaymentID: paymentID, OrderID: orderID, Amount: amount, Status: StatusPending}
	outbox, err := outboxPaymentCreated(p)
	if err != nil {
		return Payment{}, err
	}
	if err := s.repo.CreatePayment(ctx, p, outbox); err != nil {
		return Payment{}, err
	}
	return p, nil
}

func (s *Service) PayOrder(ctx context.Context, orderID string) (Payment, error) {
	p, err := s.repo.PayOrder(ctx, orderID)
	if err != nil {
		return Payment{}, errors.ErrPaymentFailed.Wrap("payment failed", "orderID", orderID)
	}
	return p, nil
}

func (s *Service) GetPayment(ctx context.Context, paymentID string) (Payment, error) {
	p, err := s.repo.GetPayment(ctx, paymentID)
	if err != nil {
		return Payment{}, errors.ErrPaymentNotFound.Wrap("payment not found", "paymentID", paymentID)
	}
	return p, nil
}
