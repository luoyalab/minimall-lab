package orchestration_test

import (
	"context"
	"errors"
	"testing"

	"minimall-lab/internal/orchestration"
)

type stubCatalog struct{ id string }

func (s *stubCatalog) CreateProduct(ctx context.Context, productID, name string, price int64) error {
	s.id = productID
	return nil
}

type stubStock struct{}

func (s *stubStock) SetStock(ctx context.Context, productID string, quantity int32) error { return nil }

type stubFlash struct {
	activityID string
}

func (s *stubFlash) CreateActivity(ctx context.Context, in orchestration.FlashActivityInput) (string, error) {
	s.activityID = "act-1"
	return s.activityID, nil
}

func (s *stubFlash) PublishActivity(ctx context.Context, activityID string) (string, error) {
	return "PUBLISHED", nil
}

func TestPublishProduct_WithoutFlash(t *testing.T) {
	catalog := &stubCatalog{}
	orch := orchestration.NewPublishProduct(catalog, &stubStock{}, nil)
	res, err := orch.Run(context.Background(), orchestration.PublishProductRequest{
		ProductID: "p1", Name: "Item", Price: 100, Quantity: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ProductID != "p1" || res.FlashEnabled {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestPublishProduct_WithFlash(t *testing.T) {
	flash := &stubFlash{}
	orch := orchestration.NewPublishProduct(&stubCatalog{}, &stubStock{}, flash)
	res, err := orch.Run(context.Background(), orchestration.PublishProductRequest{
		Name: "Flash Item", Price: 200, Quantity: 10, EnableFlash: true,
		FlashPriceCents: 99, TotalQuota: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ActivityID != "act-1" || res.FlashStatus != "PUBLISHED" {
		t.Fatalf("unexpected flash result: %+v", res)
	}
}

func TestPublishProduct_Validation(t *testing.T) {
	orch := orchestration.NewPublishProduct(&stubCatalog{}, &stubStock{}, nil)
	_, err := orch.Run(context.Background(), orchestration.PublishProductRequest{Name: "", Price: 1, Quantity: 1})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

type failCatalog struct{}

func (failCatalog) CreateProduct(ctx context.Context, productID, name string, price int64) error {
	return errors.New("catalog down")
}

func TestPublishProduct_CatalogError(t *testing.T) {
	orch := orchestration.NewPublishProduct(failCatalog{}, &stubStock{}, nil)
	_, err := orch.Run(context.Background(), orchestration.PublishProductRequest{
		Name: "X", Price: 1, Quantity: 1,
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
