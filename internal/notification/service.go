package notification

import (
	"log/slog"

	"google.golang.org/protobuf/encoding/protojson"

	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

type Service struct {
	subscriber kit.EventSubscriber
	metrics    *Metrics
	logger     *slog.Logger
}

func NewService(subscriber kit.EventSubscriber, metrics *Metrics, logger *slog.Logger) *Service {
	return &Service{subscriber: subscriber, metrics: metrics, logger: logger}
}

func (s *Service) Start() error {
	return s.subscriber.Subscribe(events.SubjectOrderEvents, kit.ServiceNotification, func(msg kit.BusMessage) error {
		switch msg.Type {
		case events.TypeOrderCreated:
			var e pb.OrderCreatedEvent
			if err := protojson.Unmarshal(msg.Payload, &e); err != nil {
				s.logger.Warn("decode order created event", "error", err)
				s.metrics.RecordEventConsumed(events.TypeOrderCreated, kit.MetricResultFailure)
				return nil
			}
			s.logger.Info("notify order created", "orderID", e.OrderId, "userID", e.UserId)
			s.metrics.RecordNotification(events.TypeOrderCreated)
			s.metrics.RecordEventConsumed(events.TypeOrderCreated, kit.MetricResultSuccess)
		case events.TypePaymentSucceeded:
			var e pb.PaymentSucceededEvent
			if err := protojson.Unmarshal(msg.Payload, &e); err != nil {
				s.logger.Warn("decode payment succeeded event", "error", err)
				s.metrics.RecordEventConsumed(events.TypePaymentSucceeded, kit.MetricResultFailure)
				return nil
			}
			s.logger.Info("notify payment succeeded", "orderID", e.OrderId, "paymentID", e.PaymentId)
			s.metrics.RecordNotification(events.TypePaymentSucceeded)
			s.metrics.RecordEventConsumed(events.TypePaymentSucceeded, kit.MetricResultSuccess)
		default:
			s.logger.Debug("ignored event", "type", msg.Type)
		}
		return nil
	})
}
