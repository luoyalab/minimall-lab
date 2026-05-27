package order

type Order struct {
	OrderID        string
	UserID         string
	Amount         int64
	Status         string
	ReservationID  string
}

type OrderItem struct {
	ProductID string
	Quantity  int
	Price     int64
}
