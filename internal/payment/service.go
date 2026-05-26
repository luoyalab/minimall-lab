package payment

import (
	"context"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

type Service struct {
	repo      Repository
	publisher kit.EventPublisher
}

func NewService(repo Repository, publisher kit.EventPublisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) CreatePayment(ctx context.Context, orderID string, amount int64) (map[string]any, error) {
	paymentID := kit.NewID("pay")
	p := kit.Payment{PaymentID: paymentID, OrderID: orderID, Amount: amount, Status: kit.PaymentStatusPending}
	event := kit.Event{
		ID:    kit.NewID("evt"),
		Topic: kit.SubjectOrderEvents,
		Type:  kit.EventTypePaymentCreated,
		Payload: map[string]any{
			"paymentID": paymentID, "orderID": orderID, "amount": amount, "status": kit.PaymentStatusPending,
		},
	}
	if err := s.repo.CreatePayment(ctx, p, event); err != nil {
		return nil, err
	}
	return map[string]any{"paymentID": paymentID, "orderID": orderID, "amount": amount, "status": kit.PaymentStatusPending}, nil
}

func (s *Service) PayOrder(ctx context.Context, orderID string) (map[string]any, error) {
	event := kit.Event{
		ID:    kit.NewID("evt"),
		Topic: kit.SubjectOrderEvents,
		Type:  kit.EventTypePaymentSucceeded,
		Payload: map[string]any{
			"orderID": orderID, "status": kit.PaymentStatusPaid,
		},
	}
	p, err := s.repo.PayOrder(ctx, orderID, event)
	if err != nil {
		return nil, errors.ErrPaymentFailed.Wrap("payment failed", "orderID", orderID)
	}
	return map[string]any{"paymentID": p.PaymentID, "orderID": p.OrderID, "amount": p.Amount, "status": p.Status}, nil
}

func (s *Service) GetPayment(ctx context.Context, paymentID string) (map[string]any, error) {
	p, err := s.repo.GetPayment(ctx, paymentID)
	if err != nil {
		return nil, errors.ErrPaymentNotFound.Wrap("payment not found", "paymentID", paymentID)
	}
	return map[string]any{"paymentID": p.PaymentID, "orderID": p.OrderID, "amount": p.Amount, "status": p.Status}, nil
}
