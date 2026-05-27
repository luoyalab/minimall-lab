package order

import (
	"context"
	"fmt"
	"log/slog"

	"google.golang.org/protobuf/encoding/protojson"
	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

type Consumer struct {
	subscriber kit.EventSubscriber
	svc        *Service
	logger     *slog.Logger
}

func NewConsumer(subscriber kit.EventSubscriber, svc *Service, logger *slog.Logger) *Consumer {
	if logger == nil {
		logger = slog.Default()
	}
	return &Consumer{
		subscriber: subscriber,
		svc:        svc,
		logger:     logger,
	}
}

func (c *Consumer) Start() error {
	return c.subscriber.Subscribe(events.SubjectOrderEvents, kit.ServiceOrder, func(msg kit.BusMessage) error {
		if msg.Type != events.TypePaymentSucceeded {
			return nil
		}
		var e pb.PaymentSucceededEvent
		if err := protojson.Unmarshal(msg.Payload, &e); err != nil {
			c.logger.Warn("decode payment succeeded event", "error", err)
			return nil
		}
		if err := c.svc.HandlePaymentSucceeded(context.Background(), e.OrderId); err != nil {
			c.logger.Warn("handle payment succeeded", "orderID", e.OrderId, "error", err)
			return fmt.Errorf("handle payment succeeded: %w", err)
		}
		return nil
	})
}
