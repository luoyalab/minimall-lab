package payment

type Payment struct {
	PaymentID      string
	OrderID        string
	Amount         int64
	Status         string
	IdempotencyKey string
}
