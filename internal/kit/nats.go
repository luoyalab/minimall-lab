package kit

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
)

type EventBus struct {
	conn *nats.Conn
}

func NewEventBus(url string) (*EventBus, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var nc *nats.Conn
	var err error
	for {
		nc, err = nats.Connect(url,
			nats.Name("minimall-lab"),
			nats.Timeout(3*time.Second),
			nats.RetryOnFailedConnect(true),
			nats.MaxReconnects(30),
			nats.ReconnectWait(time.Second),
		)
		if err == nil {
			return &EventBus{conn: nc}, nil
		}
		if ctx.Err() != nil {
			return nil, fmt.Errorf("nats: %w", ctx.Err())
		}
		time.Sleep(time.Second)
	}
}

func (b *EventBus) Close() {
	if b != nil && b.conn != nil {
		b.conn.Close()
	}
}

func (b *EventBus) Ready() error {
	if b == nil || b.conn == nil {
		return fmt.Errorf("nats: connection is not initialized")
	}
	if !b.conn.IsConnected() {
		return fmt.Errorf("nats: connection is not ready")
	}
	return nil
}

func (b *EventBus) Publish(subject string, msg BusMessage) error {
	if b == nil || b.conn == nil {
		return fmt.Errorf("nats: connection is not initialized")
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	if err := b.conn.Publish(subject, data); err != nil {
		return err
	}
	return b.conn.FlushTimeout(2 * time.Second)
}

func (b *EventBus) Subscribe(subject, queue string, handler func(BusMessage)) error {
	_, err := b.conn.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
		var event BusMessage
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			slog.Warn("drop invalid event", "subject", subject, "error", err)
			return
		}
		handler(event)
	})
	return err
}
