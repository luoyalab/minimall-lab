package user

import "context"

type Repository interface {
	Upsert(ctx context.Context, userID, nickname string) error
	Get(ctx context.Context, userID string) (nickname string, err error)
}
