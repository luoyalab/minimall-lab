package errors

// Error codes by service range:
//
//	User service:      10000-19999
//	Product service:   20000-29999
//	Order service:     30000-39999
//	Inventory service: 40000-49999
//	Payment service:   50000-59999
//	Common:            90001-99999

const (
	// User service
	ErrUserNotFoundCode = 10001

	// Product service
	ErrProductNotFoundCode = 20001

	// Order service
	ErrOrderNotFoundCode = 30001
	ErrInvalidOrderCode  = 30002

	// Inventory service
	ErrInsufficientStockCode = 40001

	// Payment service
	ErrPaymentNotFoundCode = 50001
	ErrPaymentFailedCode   = 50002

	// Common
	ErrInternalCode = 90001
	ErrBadRequest   = 90002
	ErrNotFound     = 90003
	ErrConflict     = 90004
)

var (
	ErrUserNotFound      = NewCodeError(ErrUserNotFoundCode, "user not found")
	ErrProductNotFound   = NewCodeError(ErrProductNotFoundCode, "product not found")
	ErrOrderNotFound     = NewCodeError(ErrOrderNotFoundCode, "order not found")
	ErrInvalidOrder      = NewCodeError(ErrInvalidOrderCode, "invalid order")
	ErrInsufficientStock = NewCodeError(ErrInsufficientStockCode, "insufficient stock")
	ErrPaymentNotFound   = NewCodeError(ErrPaymentNotFoundCode, "payment not found")
	ErrPaymentFailed     = NewCodeError(ErrPaymentFailedCode, "payment failed")
	ErrInternal          = NewCodeError(ErrInternalCode, "internal server error")
	ErrBadRequestErr     = NewCodeError(ErrBadRequest, "bad request")
	ErrNotFoundErr       = NewCodeError(ErrNotFound, "not found")
	ErrConflictErr       = NewCodeError(ErrConflict, "resource conflict")
)
