package kit

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
)

// CoreEventBus publishes and subscribes via core NATS (at-most-once, no persistence).
type CoreEventBus struct {
	conn *nats.Conn
}

func NewCoreEventBus(client *NATSClient) *CoreEventBus {
	return &CoreEventBus{conn: client.Conn()}
}

func (b *CoreEventBus) Publish(subject string, msg BusMessage) error {
	if b == nil || b.conn == nil {
		return fmt.Errorf("nats core: connection is not initialized")
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return b.conn.Publish(subject, data)
}

func (b *CoreEventBus) Subscribe(subject, queue string, handler func(BusMessage) error) error {
	if b == nil || b.conn == nil {
		return fmt.Errorf("nats core: connection is not initialized")
	}
	_, err := b.conn.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
		var event BusMessage
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			slog.Warn("drop invalid event", "subject", subject, "error", err)
			return
		}
		if err := handler(event); err != nil {
			slog.Warn("event handler failed (core nats, no retry)", "subject", subject, "type", event.Type, "error", err)
		}
	})
	return err
}
