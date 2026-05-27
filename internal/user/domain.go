package user

type User struct {
	UserID   string
	Nickname string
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
