package kit

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

const (
	defaultJetStreamAckWait    = 30 * time.Second
	defaultJetStreamMaxDeliver = 5
)

// JetStreamBusConfig is domain-supplied stream metadata (usually from internal/events).
type JetStreamBusConfig struct {
	Stream   string
	Subjects []string
	DLQ      string
}

// JetStreamBus publishes and subscribes via JetStream (durable, ack/nak).
type JetStreamBus struct {
	js         nats.JetStreamContext
	stream     string
	dlqSubject string
	maxDeliver int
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
	if cfg.DLQ != "" {
		_, err = js.AddStream(&nats.StreamConfig{
			Name:     cfg.Stream + "_DLQ",
			Subjects: []string{cfg.DLQ},
			Storage:  nats.FileStorage,
		})
		if err != nil && err != nats.ErrStreamNameAlreadyInUse {
			return nil, fmt.Errorf("add dlq stream: %w", err)
		}
	}
	return &JetStreamBus{
		js:         js,
		stream:     cfg.Stream,
		dlqSubject: cfg.DLQ,
		maxDeliver: defaultJetStreamMaxDeliver,
	}, nil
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
	handlerFn := func(msg *nats.Msg) {
		var event BusMessage
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			slog.Warn("drop invalid event", "subject", subject, "error", err)
			_ = msg.Nak()
			return
		}
		if err := handler(event); err != nil {
			if b.shouldSendToDLQ(msg) {
				if dlqErr := b.Publish(b.dlqSubject, event); dlqErr != nil {
					slog.Warn("event handler failed and dlq publish failed", "subject", subject, "type", event.Type, "error", err, "dlq_error", dlqErr)
					_ = msg.Nak()
					return
				}
				slog.Warn("event handler failed, moved to dlq", "subject", subject, "type", event.Type, "error", err)
				_ = msg.Ack()
				return
			}
			slog.Warn("event handler failed, nacking for retry", "subject", subject, "type", event.Type, "error", err)
			_ = msg.Nak()
			return
		}
		_ = msg.Ack()
	}
	_, err := b.js.QueueSubscribe(subject, queue, handlerFn,
		nats.BindStream(b.stream),
		nats.Durable(queue),
		nats.ManualAck(),
		nats.AckWait(defaultJetStreamAckWait),
		nats.MaxDeliver(defaultJetStreamMaxDeliver),
	)
	if err != nil && isConsumerConfigConflict(err) {
		if deleteErr := b.js.DeleteConsumer(b.stream, queue); deleteErr != nil {
			return fmt.Errorf("recreate durable consumer %s: delete old consumer: %w", queue, deleteErr)
		}
		_, err = b.js.QueueSubscribe(subject, queue, handlerFn,
			nats.BindStream(b.stream),
			nats.Durable(queue),
			nats.ManualAck(),
			nats.AckWait(defaultJetStreamAckWait),
			nats.MaxDeliver(defaultJetStreamMaxDeliver),
		)
	}
	return err
}

func isConsumerConfigConflict(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "configuration requests") && strings.Contains(msg, "consumer's value")
}

func (b *JetStreamBus) shouldSendToDLQ(msg *nats.Msg) bool {
	if b.dlqSubject == "" || b.maxDeliver <= 0 {
		return false
	}
	meta, err := msg.Metadata()
	if err != nil {
		return false
	}
	return int(meta.NumDelivered) >= b.maxDeliver
}
