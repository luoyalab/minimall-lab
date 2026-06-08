package payment

import (
	"context"
	"strings"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

type Service struct {
	repo    Repository
	metrics *Metrics
}

func NewService(repo Repository, metrics *Metrics) *Service {
	return &Service{repo: repo, metrics: metrics}
}

func (s *Service) CreatePayment(ctx context.Context, orderID string, amount int64, idempotencyKey string) (Payment, error) {
	orderID = strings.TrimSpace(orderID)
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if orderID == "" || idempotencyKey == "" {
		s.metrics.RecordPayment("create", kit.MetricResultFailure)
		return Payment{}, errors.ErrBadRequestErr.Wrap("order_id/idempotency_key required")
	}
	if existing, err := s.repo.GetPaymentByIdempotency(ctx, idempotencyKey); err == nil {
		if existing.OrderID != orderID {
			s.metrics.RecordPayment("create", kit.MetricResultFailure)
			return Payment{}, errors.ErrConflictErr.Wrap("idempotency key belongs to another order")
		}
		s.metrics.RecordPayment("create", kit.MetricResultSuccess)
		return existing, nil
	}
	paymentID := kit.NewID("pay")
	p := Payment{PaymentID: paymentID, OrderID: orderID, Amount: amount, Status: StatusPending, IdempotencyKey: idempotencyKey}
	outbox, err := outboxPaymentCreated(p)
	if err != nil {
		s.metrics.RecordPayment("create", kit.MetricResultFailure)
		return Payment{}, err
	}
	if err := s.repo.CreatePayment(ctx, p, outbox); err != nil {
		s.metrics.RecordPayment("create", kit.MetricResultFailure)
		return Payment{}, err
	}
	s.metrics.RecordPayment("create", kit.MetricResultSuccess)
	return p, nil
}

func (s *Service) PayOrder(ctx context.Context, orderID string) (Payment, error) {
	p, err := s.repo.PayOrder(ctx, orderID)
	if err != nil {
		s.metrics.RecordPayment("pay", kit.MetricResultFailure)
		return Payment{}, errors.ErrPaymentFailed.Wrap("payment failed", "orderID", orderID)
	}
	s.metrics.RecordPayment("pay", kit.MetricResultSuccess)
	return p, nil
}

func (s *Service) GetPayment(ctx context.Context, paymentID string) (Payment, error) {
	p, err := s.repo.GetPayment(ctx, paymentID)
	if err != nil {
		return Payment{}, errors.ErrPaymentNotFound.Wrap("payment not found", "paymentID", paymentID)
	}
	return p, nil
}
