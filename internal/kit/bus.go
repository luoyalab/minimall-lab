package kit

import "encoding/json"

// BusMessage is the wire envelope for NATS and outbox payloads.
type BusMessage struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// OutboxMessage is written to the transactional outbox table.
type OutboxMessage struct {
	Subject   string
	EventType string
	Payload   []byte
}
