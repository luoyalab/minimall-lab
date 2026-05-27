package flashsale

import "time"

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusEnded     = "ended"

	ResStatusReserved  = "reserved"
	ResStatusConfirmed = "confirmed"
	ResStatusCancelled = "cancelled"
	ResStatusExpired   = "expired"

	defaultReserveTTL = 15 * time.Minute
)

type Activity struct {
	ActivityID string
	Title      string
	Status     string
	StartAt    time.Time
	EndAt      time.Time
	CreatedAt  time.Time
	SKUs       []ActivitySKU
}

type ActivitySKU struct {
	ActivityID      string
	ProductID       string
	FlashPriceCents int64
	TotalQuota      int32
	SoldCount       int32
	Remaining       int32
	LimitPerUser    int32
}

type Reservation struct {
	ReservationID   string
	ActivityID      string
	ProductID       string
	UserID          string
	Quantity        int32
	FlashPriceCents int64
	Status          string
	IdempotencyKey  string
	ExpiresAt       time.Time
	CreatedAt       time.Time
}
