package domain

type User struct {
	UserID   string
	Nickname string
	Username string
}

type Address struct {
	AddressID   string
	UserID      string
	ContactName string
	Phone       string
	Region      string
	Detail      string
	IsDefault   bool
}

type CartItem struct {
	ProductID   string
	ProductName string
	PriceCents  int64
	Quantity    int32
}
