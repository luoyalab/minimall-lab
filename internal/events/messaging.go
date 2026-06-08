package events

import (
	"fmt"

	"minimall-lab/internal/kit"
)

// Messaging builds publisher/subscriber for order integration events.
// Each service chooses core or jetstream via config nats.mode; consumer mode must match producers.
// Stream name and subjects are domain constants (not deployment config).
func Messaging(client *kit.NATSClient, cfg kit.NATSConfig) (kit.EventPublisher, kit.EventSubscriber, error) {
	if client == nil {
		return nil, nil, fmt.Errorf("nats client is required")
	}
	switch kit.NATSMode(cfg) {
	case "jetstream":
		bus, err := kit.NewJetStreamBus(client, kit.JetStreamBusConfig{
			Stream:   StreamOrderEvents,
			Subjects: []string{SubjectOrderEvents},
			DLQ:      SubjectOrderEventsDLQ,
		})
		if err != nil {
			return nil, nil, err
		}
		return bus, bus, nil
	default:
		bus := kit.NewCoreEventBus(client)
		return bus, bus, nil
	}
}
