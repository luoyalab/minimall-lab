package notification

import (
	"log/slog"

	"minimall-lab/internal/kit"
)

type Service struct {
	subscriber kit.EventSubscriber
}

func NewService(subscriber kit.EventSubscriber) *Service {
	return &Service{subscriber: subscriber}
}

func (s *Service) Start() error {
	return s.subscriber.Subscribe("order.events", "notification-service", func(event kit.Event) {
		slog.Info("send notification", "event_type", event.Type, "payload", event.Payload)
	})
}
