package kit

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
)

// JetStreamBusConfig is domain-supplied stream metadata (usually from internal/events).
type JetStreamBusConfig struct {
	Stream   string
	Subjects []string
}

// JetStreamBus publishes and subscribes via JetStream (durable, ack/nak).
type JetStreamBus struct {
	js     nats.JetStreamContext
	stream string
}

func NewJetStreamBus(client *NATSClient, cfg JetStreamBusConfig) (*JetStreamBus, error) {
	if client == nil {
		return nil, fmt.Errorf("nats client is required")
	}
	if cfg.Stream == "" {
		return nil, fmt.Errorf("jetstream stream name is required")
	}
	if len(cfg.Subjects) == 0 {
		return nil, fmt.Errorf("jetstream subjects are required")
	}
	js, err := client.JetStream()
	if err != nil {
		return nil, fmt.Errorf("jetstream: %w", err)
	}
	_, err = js.AddStream(&nats.StreamConfig{
		Name:     cfg.Stream,
		Subjects: cfg.Subjects,
		Storage:  nats.FileStorage,
	})
	if err != nil && err != nats.ErrStreamNameAlreadyInUse {
		return nil, fmt.Errorf("add stream: %w", err)
	}
	return &JetStreamBus{js: js, stream: cfg.Stream}, nil
}

func (b *JetStreamBus) Ready() error {
	if b == nil || b.js == nil {
		return fmt.Errorf("jetstream is not initialized")
	}
	_, err := b.js.StreamInfo(b.stream)
	return err
}

func (b *JetStreamBus) Publish(subject string, msg BusMessage) error {
	if b == nil || b.js == nil {
		return fmt.Errorf("jetstream is not initialized")
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = b.js.Publish(subject, data)
	return err
}

func (b *JetStreamBus) Subscribe(subject, queue string, handler func(BusMessage) error) error {
	if b == nil || b.js == nil {
		return fmt.Errorf("jetstream is not initialized")
	}
	_, err := b.js.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
		var event BusMessage
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			slog.Warn("drop invalid event", "subject", subject, "error", err)
			_ = msg.Nak()
			return
		}
		if err := handler(event); err != nil {
			slog.Warn("event handler failed, nacking for retry", "subject", subject, "type", event.Type, "error", err)
			_ = msg.Nak()
			return
		}
		_ = msg.Ack()
	},
		nats.BindStream(b.stream),
		nats.Durable(queue),
		nats.ManualAck(),
	)
	return err
}
