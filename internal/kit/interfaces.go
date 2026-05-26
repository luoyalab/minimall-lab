package kit

// EventPublisher publishes integration messages to the message bus.
type EventPublisher interface {
	Publish(subject string, msg BusMessage) error
}

// EventSubscriber consumes integration messages from the message bus.
type EventSubscriber interface {
	Subscribe(subject, queue string, handler func(BusMessage)) error
}

var _ EventPublisher = (*EventBus)(nil)
