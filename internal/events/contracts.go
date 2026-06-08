package events

// NATS subject and outbox event_type values shared by producers and consumers.
const (
	SubjectOrderEvents    = "order.events"
	SubjectOrderEventsDLQ = "order.events.dlq"
	// StreamOrderEvents is the JetStream stream binding order integration subjects.
	StreamOrderEvents = "ORDER_EVENTS"

	TypeOrderCreated     = "OrderCreated"
	TypePaymentCreated   = "PaymentCreated"
	TypePaymentSucceeded = "PaymentSucceeded"
)
