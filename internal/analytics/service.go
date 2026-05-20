package analytics

import (
	"context"
	"log/slog"

	"minimall-lab/internal/kit"
)

type Service struct {
	repo       Repository
	subscriber kit.EventSubscriber
}

func NewService(repo Repository, subscriber kit.EventSubscriber) *Service {
	return &Service{repo: repo, subscriber: subscriber}
}

func (s *Service) Start() error {
	return s.subscriber.Subscribe("order.events", "analytics-service", func(event kit.Event) {
		switch event.Type {
		case "OrderCreated":
			if err := s.repo.UpsertReadModel(
				context.Background(),
				kit.String(event.Payload["orderID"]),
				kit.String(event.Payload["userID"]),
				kit.String(event.Payload["status"]),
				kit.Int64(event.Payload["amount"]),
			); err != nil {
				slog.Warn("update read model failed", "error", err)
			}
		case "PaymentSucceeded":
			if err := s.repo.UpdatePaymentStatus(
				context.Background(),
				kit.String(event.Payload["orderID"]),
				kit.String(event.Payload["paymentID"]),
			); err != nil {
				slog.Warn("mark paid read model failed", "error", err)
			}
		}
	})
}

func (s *Service) Overview(ctx context.Context) (map[string]any, error) {
	total, paid, revenue, err := s.repo.Overview(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"totalOrders": total, "paidOrders": paid, "revenue": revenue}, nil
}
