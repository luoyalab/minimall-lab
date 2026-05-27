package user

import "context"

type Repository interface {
	Upsert(ctx context.Context, userID, nickname string) error
	Get(ctx context.Context, userID string) (nickname string, err error)

	ListAddresses(ctx context.Context, userID string) ([]Address, error)
	CreateAddress(ctx context.Context, a Address, setDefault bool) error
	DeleteAddress(ctx context.Context, userID, addressID string) error
	SetDefaultAddress(ctx context.Context, userID, addressID string) error
}
