package events

// NATS subject and outbox event_type values shared by producers and consumers.
const (
	SubjectOrderEvents = "order.events"

	TypeOrderCreated     = "OrderCreated"
	TypePaymentCreated   = "PaymentCreated"
	TypePaymentSucceeded = "PaymentSucceeded"
)
