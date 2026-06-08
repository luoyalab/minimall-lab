package events

import (
	"fmt"

	"minimall-lab/internal/kit"
)

// Subscriber returns an event bus subscriber for the order integration stream.
func Subscriber(client *kit.NATSClient, cfg kit.NATSConfig) (kit.EventSubscriber, error) {
	_, sub, err := Messaging(client, cfg)
	if err != nil {
		return nil, fmt.Errorf("event subscriber: %w", err)
	}
	return sub, nil
}
