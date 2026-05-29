package errors

// Error codes by service range:
//
//	User service:      10000-19999
//	Product service:   20000-29999
//	Order service:     30000-39999
//	Product stock: 40000-49999
//	Payment service:   50000-59999
//	Flash sale service: 60000-69999
//	Common:            90001-99999

const (
	// User service
	ErrUserNotFoundCode = 10001

	// Product service
	ErrProductNotFoundCode = 20001

	// Order service
	ErrOrderNotFoundCode = 30001
	ErrInvalidOrderCode  = 30002

	// Product stock
	ErrInsufficientStockCode = 40001

	// Payment service
	ErrPaymentNotFoundCode = 50001
	ErrPaymentFailedCode   = 50002

	// Flash sale service
	ErrFlashSaleSoldOutCode    = 60001
	ErrFlashSaleUserLimitCode  = 60002
	ErrFlashSaleNotActiveCode  = 60003
	ErrFlashSaleUnavailableCode = 60004

	// Common
	ErrInternalCode = 90001
	ErrBadRequest   = 90002
	ErrNotFound     = 90003
	ErrConflict     = 90004
	ErrUnauthorizedCode = 90005
)

var (
	ErrUserNotFound      = NewCodeError(ErrUserNotFoundCode, "user not found")
	ErrProductNotFound   = NewCodeError(ErrProductNotFoundCode, "product not found")
	ErrOrderNotFound     = NewCodeError(ErrOrderNotFoundCode, "order not found")
	ErrInvalidOrder      = NewCodeError(ErrInvalidOrderCode, "invalid order")
	ErrInsufficientStock = NewCodeError(ErrInsufficientStockCode, "insufficient stock")
	ErrPaymentNotFound   = NewCodeError(ErrPaymentNotFoundCode, "payment not found")
	ErrPaymentFailed     = NewCodeError(ErrPaymentFailedCode, "payment failed")
	ErrFlashSaleSoldOut  = NewCodeError(ErrFlashSaleSoldOutCode, "flash sale sold out")
	ErrFlashSaleUserLimit = NewCodeError(ErrFlashSaleUserLimitCode, "flash sale per-user limit exceeded")
	ErrFlashSaleNotActive = NewCodeError(ErrFlashSaleNotActiveCode, "flash sale not active")
	ErrFlashSaleUnavailable = NewCodeError(ErrFlashSaleUnavailableCode, "flash sale hot path unavailable")
	ErrInternal          = NewCodeError(ErrInternalCode, "internal server error")
	ErrBadRequestErr     = NewCodeError(ErrBadRequest, "bad request")
	ErrNotFoundErr       = NewCodeError(ErrNotFound, "not found")
	ErrConflictErr       = NewCodeError(ErrConflict, "resource conflict")
	ErrUnauthorized      = NewCodeError(ErrUnauthorizedCode, "unauthorized")
)
