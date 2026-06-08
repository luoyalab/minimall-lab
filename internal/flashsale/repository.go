package flashsale

import (
	"context"
	"time"
)

type Repository interface {
	CreateActivity(ctx context.Context, a Activity) error
	GetActivity(ctx context.Context, activityID string) (Activity, error)
	PublishActivity(ctx context.Context, activityID string) error
	SetStorefrontActivity(ctx context.Context, activityID string) error
	GetStorefrontActivity(ctx context.Context) (Activity, bool, error)
	GetSKU(ctx context.Context, activityID, productID string) (ActivitySKU, error)
	IncrSoldCount(ctx context.Context, activityID, productID string, qty int32) error
	DecrSoldCount(ctx context.Context, activityID, productID string, qty int32) error

	CreateReservation(ctx context.Context, r Reservation) error
	GetReservation(ctx context.Context, reservationID string) (Reservation, error)
	GetReservationByIdempotency(ctx context.Context, key string) (Reservation, error)
	GetActiveUserReservation(ctx context.Context, activityID, productID, userID string) (Reservation, error)
	ListStaleReservations(ctx context.Context, now time.Time) ([]Reservation, error)
	UpdateReservationStatus(ctx context.Context, reservationID, status string) error
	ExpireStaleReservations(ctx context.Context, now time.Time) (int64, error)
}
