package order

const (
	StatusStockLocked    = "STOCK_LOCKED"
	StatusPaymentPending = "PAYMENT_PENDING"
	StatusPaid           = "PAID"
	StatusCancelled      = "CANCELLED"
)

const (
	TaskTypePaymentTimeout = "PAYMENT_TIMEOUT"
	TaskStatusPending      = "PENDING"
	TaskStatusDone         = "DONE"
)
