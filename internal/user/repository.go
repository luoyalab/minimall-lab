package user

import "context"

type Repository interface {
	Upsert(ctx context.Context, userID, nickname string) error
	Get(ctx context.Context, userID string) (nickname string, err error)
	CreateAuthUser(ctx context.Context, userID, username, nickname, passwordHash string) error
	GetAuthByUsername(ctx context.Context, username string) (userID, nickname, passwordHash string, err error)

	ListAddresses(ctx context.Context, userID string) ([]Address, error)
	CreateAddress(ctx context.Context, a Address, setDefault bool) error
	DeleteAddress(ctx context.Context, userID, addressID string) error
	SetDefaultAddress(ctx context.Context, userID, addressID string) error

	ListCartItems(ctx context.Context, userID string) ([]CartItem, error)
	UpsertCartItem(ctx context.Context, userID string, item CartItem) ([]CartItem, error)
	UpdateCartItemQty(ctx context.Context, userID, productID string, quantity int32) ([]CartItem, error)
	RemoveCartItem(ctx context.Context, userID, productID string) ([]CartItem, error)
	ClearCart(ctx context.Context, userID string) ([]CartItem, error)
}
