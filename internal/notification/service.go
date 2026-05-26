package notification

import (
	"log/slog"

	"minimall-lab/internal/kit"
)

type Service struct {
	subscriber kit.EventSubscriber
	logger     *slog.Logger
}

func NewService(subscriber kit.EventSubscriber, logger *slog.Logger) *Service {
	return &Service{subscriber: subscriber, logger: logger}
}

func (s *Service) Start() error {
	return s.subscriber.Subscribe(kit.SubjectOrderEvents, kit.ServiceNotification, func(event kit.Event) {
		s.logger.Info("send notification", "event_type", event.Type, "payload", event.Payload)
	})
}
