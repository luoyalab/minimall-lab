package order

type Order struct {
	OrderID        string
	UserID         string
	Amount         int64
	Status         string
	ReservationID  string
	IdempotencyKey string
}

type OrderItem struct {
	ProductID string
	Quantity  int
	Price     int64
}

type CompensationTask struct {
	TaskID    int64
	OrderID   string
	TaskType  string
	Status    string
	Attempts  int
	LastError string
}
