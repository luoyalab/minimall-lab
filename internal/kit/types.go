package kit

type User struct {
	UserID   string `json:"userID"`
	Nickname string `json:"nickname"`
}

type Product struct {
	ProductID string `json:"productID"`
	Name      string `json:"name"`
	Price     int64  `json:"price"`
}

type OrderItem struct {
	ProductID string `json:"productID"`
	Quantity  int    `json:"quantity"`
	Price     int64  `json:"price,omitempty"`
}

type Order struct {
	OrderID string      `json:"orderID"`
	UserID  string      `json:"userID"`
	Items   []OrderItem `json:"items"`
	Amount  int64       `json:"amount"`
	Status  string      `json:"status"`
}

type Payment struct {
	PaymentID string `json:"paymentID"`
	OrderID   string `json:"orderID"`
	Amount    int64  `json:"amount"`
	Status    string `json:"status"`
}

type Event struct {
	ID      string         `json:"id"`
	Topic   string         `json:"topic"`
	Type    string         `json:"type"`
	Payload map[string]any `json:"payload"`
}

type RegisterRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type ResolveResponse struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}
