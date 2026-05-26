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
	logger     *slog.Logger
}

func NewService(subscriber kit.EventSubscriber, logger *slog.Logger) *Service {
	return &Service{subscriber: subscriber, logger: logger}
}

func (s *Service) Start() error {
	return s.subscriber.Subscribe(events.SubjectOrderEvents, kit.ServiceNotification, func(msg kit.BusMessage) {
		switch msg.Type {
		case events.TypeOrderCreated:
			var e pb.OrderCreatedEvent
			if err := protojson.Unmarshal(msg.Payload, &e); err != nil {
				s.logger.Warn("decode order created event", "error", err)
				return
			}
			s.logger.Info("notify order created", "orderID", e.OrderId, "userID", e.UserId)
		case events.TypePaymentSucceeded:
			var e pb.PaymentSucceededEvent
			if err := protojson.Unmarshal(msg.Payload, &e); err != nil {
				s.logger.Warn("decode payment succeeded event", "error", err)
				return
			}
			s.logger.Info("notify payment succeeded", "orderID", e.OrderId, "paymentID", e.PaymentId)
		default:
			s.logger.Debug("ignored event", "type", msg.Type)
		}
	})
}
