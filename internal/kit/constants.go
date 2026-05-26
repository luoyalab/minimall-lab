package kit

// Event subjects
const (
	SubjectOrderEvents = "order.events"
)

// Event types
const (
	EventTypeOrderCreated     = "OrderCreated"
	EventTypePaymentCreated   = "PaymentCreated"
	EventTypePaymentSucceeded = "PaymentSucceeded"
)

// Order statuses
const (
	OrderStatusCreated        = "CREATED"
	OrderStatusStockLocked    = "STOCK_LOCKED"
	OrderStatusPaymentPending = "PAYMENT_PENDING"
	OrderStatusPaid           = "PAID"
)

// Payment statuses
const (
	PaymentStatusPending = "PENDING"
	PaymentStatusPaid    = "PAID"
)

// Service names
const (
	ServiceUser         = "user-service"
	ServiceProduct      = "product-service"
	ServiceInventory    = "inventory-service"
	ServiceOrder        = "order-service"
	ServicePayment      = "payment-service"
	ServiceNotification = "notification-service"
	ServiceAnalytics    = "analytics-service"
)
