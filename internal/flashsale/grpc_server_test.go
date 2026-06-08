package flashsale

import (
	"context"
	"strings"
	"testing"
	"time"

	pb "minimall-protocol/gen/go/pb"
)

type fakeFlashSaleService struct{}

func (f fakeFlashSaleService) CreateActivity(ctx context.Context, in CreateActivityInput) (Activity, error) {
	return Activity{
		ActivityID: "fsa_1", Title: in.Title, Status: StatusDraft,
		StartAt: time.Unix(in.StartUnix, 0), EndAt: time.Unix(in.EndUnix, 0),
		SKUs: in.SKUs,
	}, nil
}
func (f fakeFlashSaleService) PublishActivity(ctx context.Context, activityID string) (Activity, error) {
	return Activity{ActivityID: activityID, Status: StatusPublished}, nil
}
func (f fakeFlashSaleService) GetActivity(ctx context.Context, activityID string) (Activity, error) {
	return Activity{ActivityID: activityID, Status: StatusPublished}, nil
}
func (f fakeFlashSaleService) GetStorefrontActivity(ctx context.Context) (Activity, bool, error) {
	return Activity{ActivityID: "fsa_1", Status: StatusPublished}, true, nil
}
func (f fakeFlashSaleService) TryReserve(ctx context.Context, in TryReserveInput) (Reservation, error) {
	return Reservation{ReservationID: "fsr_1", ActivityID: in.ActivityID, ProductID: in.ProductID, UserID: in.UserID, Quantity: in.Quantity}, nil
}
func (f fakeFlashSaleService) ConfirmReservation(ctx context.Context, reservationID string) (Reservation, error) {
	return Reservation{ReservationID: reservationID, Status: ResStatusConfirmed}, nil
}
func (f fakeFlashSaleService) CancelReservation(ctx context.Context, reservationID string) (Reservation, error) {
	return Reservation{ReservationID: reservationID, Status: ResStatusCancelled}, nil
}
func (f fakeFlashSaleService) ValidateReservation(ctx context.Context, reservationID, userID string) (Reservation, bool, error) {
	return Reservation{ReservationID: reservationID, UserID: userID}, true, nil
}

func TestFlashSaleGRPC_NilRequestsReturnBadRequest(t *testing.T) {
	s := NewGRPCServer(fakeFlashSaleService{})
	cases := []struct {
		name string
		call func() error
	}{
		{"create", func() error { _, err := s.CreateActivity(context.Background(), nil); return err }},
		{"publish", func() error { _, err := s.PublishActivity(context.Background(), nil); return err }},
		{"get", func() error { _, err := s.GetActivity(context.Background(), nil); return err }},
		{"reserve", func() error { _, err := s.TryReserve(context.Background(), nil); return err }},
		{"confirm", func() error { _, err := s.ConfirmReservation(context.Background(), nil); return err }},
		{"cancel", func() error { _, err := s.CancelReservation(context.Background(), nil); return err }},
		{"validate", func() error { _, err := s.ValidateReservation(context.Background(), nil); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if err == nil || !strings.Contains(err.Error(), "[90002]") {
				t.Fatalf("expected bad request error, got %v", err)
			}
		})
	}
}

func TestFlashSaleGRPC_CreateActivityMapsSKU(t *testing.T) {
	s := NewGRPCServer(fakeFlashSaleService{})
	out, err := s.CreateActivity(context.Background(), &pb.CreateFlashSaleActivityRequest{
		Title: "Flash",
		StartUnix: 1000,
		EndUnix:   2000,
		Skus: []*pb.FlashSaleSKU{
			{ProductId: "prd_1", FlashPriceCents: 9900, TotalQuota: 10, LimitPerUser: 1},
			nil,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ActivityId != "fsa_1" || len(out.Skus) != 1 || out.Skus[0].ProductId != "prd_1" {
		t.Fatalf("unexpected create response: %+v", out)
	}
}
