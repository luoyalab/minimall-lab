package kit

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

type EventBus struct {
	conn *nats.Conn
}

func NewEventBus(url string) (*EventBus, error) {
	nc, err := nats.Connect(url,
		nats.Name("minimall-lab"),
		nats.Timeout(3*time.Second),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(30),
		nats.ReconnectWait(time.Second),
	)
	if err != nil {
		return nil, err
	}
	return &EventBus{conn: nc}, nil
}

func (b *EventBus) Close() {
	if b != nil && b.conn != nil {
		b.conn.Close()
	}
}

func (b *EventBus) Publish(subject string, event Event) error {
	event.Topic = subject
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return b.conn.Publish(subject, data)
}

func (b *EventBus) Subscribe(subject, queue string, handler func(Event)) (*nats.Subscription, error) {
	return b.conn.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
		var event Event
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			log.Printf("drop invalid event on %s: %v", subject, err)
			return
		}
		handler(event)
	})
}
