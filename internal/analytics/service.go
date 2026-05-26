package analytics

import (
	"context"
	"log/slog"

	"minimall-lab/internal/kit"
)

type Service struct {
	repo       Repository
	subscriber kit.EventSubscriber
	logger     *slog.Logger
}

func NewService(repo Repository, subscriber kit.EventSubscriber, logger *slog.Logger) *Service {
	return &Service{repo: repo, subscriber: subscriber, logger: logger}
}

func (s *Service) Start() error {
	return s.subscriber.Subscribe(kit.SubjectOrderEvents, kit.ServiceAnalytics, func(event kit.Event) {
		ctx := context.Background()
		switch event.Type {
		case kit.EventTypeOrderCreated:
			if err := s.repo.UpsertReadModel(ctx,
				kit.String(event.Payload["orderID"]),
				kit.String(event.Payload["userID"]),
				kit.String(event.Payload["status"]),
				kit.Int64(event.Payload["amount"]),
			); err != nil {
				s.logger.Warn("update read model failed", "error", err)
			}
		case kit.EventTypePaymentSucceeded:
			if err := s.repo.UpdatePaymentStatus(ctx,
				kit.String(event.Payload["orderID"]),
				kit.String(event.Payload["paymentID"]),
			); err != nil {
				s.logger.Warn("mark paid read model failed", "error", err)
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
