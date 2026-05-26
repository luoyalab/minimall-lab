package analytics

import (
	"context"
	"log/slog"

	"google.golang.org/protobuf/encoding/protojson"

	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

type Service struct {
	repo       Repository
	subscriber kit.EventSubscriber
	metrics    *Metrics
	logger     *slog.Logger
}

func NewService(repo Repository, subscriber kit.EventSubscriber, metrics *Metrics, logger *slog.Logger) *Service {
	return &Service{repo: repo, subscriber: subscriber, metrics: metrics, logger: logger}
}

func (s *Service) Start() error {
	return s.subscriber.Subscribe(events.SubjectOrderEvents, kit.ServiceAnalytics, func(msg kit.BusMessage) {
		ctx := context.Background()
		switch msg.Type {
		case events.TypeOrderCreated:
			var e pb.OrderCreatedEvent
			if err := protojson.Unmarshal(msg.Payload, &e); err != nil {
				s.logger.Warn("decode order created event", "error", err)
				s.metrics.RecordEventConsumed(events.TypeOrderCreated, kit.MetricResultFailure)
				return
			}
			if err := s.repo.UpsertReadModel(ctx, e.OrderId, e.UserId, e.Status, e.Amount); err != nil {
				s.logger.Warn("update read model failed", "error", err)
				s.metrics.RecordEventConsumed(events.TypeOrderCreated, kit.MetricResultFailure)
				return
			}
			s.metrics.RecordEventConsumed(events.TypeOrderCreated, kit.MetricResultSuccess)
		case events.TypePaymentSucceeded:
			var e pb.PaymentSucceededEvent
			if err := protojson.Unmarshal(msg.Payload, &e); err != nil {
				s.logger.Warn("decode payment succeeded event", "error", err)
				s.metrics.RecordEventConsumed(events.TypePaymentSucceeded, kit.MetricResultFailure)
				return
			}
			if err := s.repo.UpdatePaymentStatus(ctx, e.OrderId, e.PaymentId); err != nil {
				s.logger.Warn("mark paid read model failed", "error", err)
				s.metrics.RecordEventConsumed(events.TypePaymentSucceeded, kit.MetricResultFailure)
				return
			}
			s.metrics.RecordEventConsumed(events.TypePaymentSucceeded, kit.MetricResultSuccess)
		default:
			s.logger.Debug("ignored event", "type", msg.Type)
		}
	})
}

func (s *Service) Overview(ctx context.Context) (int64, int64, int64, error) {
	return s.repo.Overview(ctx)
}
