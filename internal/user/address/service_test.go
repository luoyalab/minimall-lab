package address

import (
	"context"
	"testing"

	"minimall-lab/internal/user/domain"
)

type repoStub struct{}

func (repoStub) ListAddresses(ctx context.Context, userID string) ([]domain.Address, error) {
	return []domain.Address{}, nil
}
func (repoStub) CreateAddress(ctx context.Context, a domain.Address, setDefault bool) error {
	return nil
}
func (repoStub) DeleteAddress(ctx context.Context, userID, addressID string) error     { return nil }
func (repoStub) SetDefaultAddress(ctx context.Context, userID, addressID string) error { return nil }

type metricsStub struct{}

func (metricsStub) Record(op, result string) {}

func TestCreateAddress(t *testing.T) {
	svc := New(repoStub{}, metricsStub{}, func(ctx context.Context, userID string) error { return nil })
	a, err := svc.Create(context.Background(), "u1", "A", "138", "CN", "Street", true)
	if err != nil {
		t.Fatal(err)
	}
	if a.UserID != "u1" || a.AddressID == "" {
		t.Fatalf("unexpected address: %+v", a)
	}
}
