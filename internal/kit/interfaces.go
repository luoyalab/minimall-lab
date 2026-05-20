package kit

import "context"

// EventPublisher is the interface for publishing domain events.
type EventPublisher interface {
	Publish(subject string, event Event) error
}

// EventSubscriber is the interface for subscribing to domain events.
type EventSubscriber interface {
	Subscribe(subject, queue string, handler func(Event)) error
}

// ServiceClient abstracts inter-service gRPC calls.
type ServiceClient interface {
	Call(ctx context.Context, service, method string, in map[string]any) (map[string]any, error)
}

// ensure implementations
var _ EventPublisher = (*EventBus)(nil)
var _ ServiceClient = (*GRPCClient)(nil)
