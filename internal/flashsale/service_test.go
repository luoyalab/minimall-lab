package flashsale

import (
	"context"
	"errors"
	"testing"
	"time"
)

type mockRepo struct {
	activity            Activity
	reservationByIdem   Reservation
	reservationByIdemErr error
}

func (m *mockRepo) CreateActivity(ctx context.Context, a Activity) error {
	m.activity = a
	return nil
}
func (m *mockRepo) GetActivity(ctx context.Context, activityID string) (Activity, error) {
	return m.activity, nil
}
func (m *mockRepo) PublishActivity(ctx context.Context, activityID string) error { return nil }
func (m *mockRepo) SetStorefrontActivity(ctx context.Context, activityID string) error {
	return nil
}
func (m *mockRepo) GetStorefrontActivity(ctx context.Context) (Activity, bool, error) {
	return Activity{}, false, nil
}
func (m *mockRepo) GetSKU(ctx context.Context, activityID, productID string) (ActivitySKU, error) {
	return ActivitySKU{}, errors.New("not implemented")
}
func (m *mockRepo) IncrSoldCount(ctx context.Context, activityID, productID string, qty int32) error {
	return nil
}
func (m *mockRepo) DecrSoldCount(ctx context.Context, activityID, productID string, qty int32) error {
	return nil
}
func (m *mockRepo) CreateReservation(ctx context.Context, r Reservation) error { return nil }
func (m *mockRepo) GetReservation(ctx context.Context, reservationID string) (Reservation, error) {
	return Reservation{}, errors.New("not found")
}
func (m *mockRepo) GetReservationByIdempotency(ctx context.Context, key string) (Reservation, error) {
	if m.reservationByIdemErr != nil {
		return Reservation{}, m.reservationByIdemErr
	}
	return m.reservationByIdem, nil
}
func (m *mockRepo) GetActiveUserReservation(ctx context.Context, activityID, productID, userID string) (Reservation, error) {
	return Reservation{}, errors.New("not found")
}
func (m *mockRepo) ListStaleReservations(ctx context.Context, now time.Time) ([]Reservation, error) {
	return nil, nil
}
func (m *mockRepo) UpdateReservationStatus(ctx context.Context, reservationID, status string) error {
	return nil
}
func (m *mockRepo) ExpireStaleReservations(ctx context.Context, now time.Time) (int64, error) {
	return 0, nil
}

func TestCreateActivity_ValidateInput(t *testing.T) {
	svc := NewService(&mockRepo{}, nil, nil)
	_, err := svc.CreateActivity(context.Background(), CreateActivityInput{Title: "", StartUnix: 100, EndUnix: 200})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestTryReserve_ReturnsIdempotentReservationFromDB(t *testing.T) {
	existing := Reservation{ReservationID: "fsr-1", UserID: "u1", ProductID: "p1", Status: ResStatusReserved}
	svc := NewService(&mockRepo{reservationByIdem: existing}, nil, nil)
	got, err := svc.TryReserve(context.Background(), TryReserveInput{
		ActivityID: "a1", ProductID: "p1", UserID: "u1", Quantity: 1, IdempotencyKey: "idem-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ReservationID != existing.ReservationID {
		t.Fatalf("expected reservation %s, got %s", existing.ReservationID, got.ReservationID)
	}
}
