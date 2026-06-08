package payment

import (
	"context"
	"errors"
	"strings"
	"testing"

	"minimall-lab/internal/kit"
)

type fakeRepo struct {
	createErr         error
	idempotentPayment Payment
	idempotentErr     error
	payErr            error
	getErr            error
}

func (f *fakeRepo) CreatePayment(ctx context.Context, p Payment, _ kit.OutboxMessage) error {
	return f.createErr
}
func (f *fakeRepo) GetPaymentByIdempotency(ctx context.Context, key string) (Payment, error) {
	if f.idempotentErr != nil {
		return Payment{}, f.idempotentErr
	}
	if f.idempotentPayment.PaymentID == "" {
		return Payment{}, errors.New("not found")
	}
	return f.idempotentPayment, nil
}
func (f *fakeRepo) PayOrder(ctx context.Context, orderID string) (Payment, error) {
	if f.payErr != nil {
		return Payment{}, f.payErr
	}
	return Payment{PaymentID: "pay_1", OrderID: orderID, Status: StatusPaid}, nil
}
func (f *fakeRepo) GetPayment(ctx context.Context, paymentID string) (Payment, error) {
	if f.getErr != nil {
		return Payment{}, f.getErr
	}
	return Payment{PaymentID: paymentID, OrderID: "ord_1", Status: StatusPending}, nil
}

func TestPayOrder_WrapsFailure(t *testing.T) {
	svc := NewService(&fakeRepo{payErr: errors.New("db down")}, nil)
	_, err := svc.PayOrder(context.Background(), "ord_1")
	if err == nil || !strings.Contains(err.Error(), "[50002]") {
		t.Fatalf("expected payment failed code, got %v", err)
	}
}

func TestGetPayment_WrapsNotFound(t *testing.T) {
	svc := NewService(&fakeRepo{getErr: errors.New("missing")}, nil)
	_, err := svc.GetPayment(context.Background(), "pay_404")
	if err == nil || !strings.Contains(err.Error(), "[50001]") {
		t.Fatalf("expected payment not found code, got %v", err)
	}
}

func TestCreatePayment_Succeeds(t *testing.T) {
	svc := NewService(&fakeRepo{}, nil)
	p, err := svc.CreatePayment(context.Background(), "ord_1", 5200, "idem-pay")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.OrderID != "ord_1" || p.Amount != 5200 || p.Status != StatusPending {
		t.Fatalf("unexpected payment: %+v", p)
	}
	if !strings.HasPrefix(p.PaymentID, "pay-") {
		t.Fatalf("expected generated payment id, got %s", p.PaymentID)
	}
}

func TestCreatePayment_ReturnsExistingIdempotentPayment(t *testing.T) {
	existing := Payment{PaymentID: "pay_existing", OrderID: "ord_1", Amount: 5200, Status: StatusPending, IdempotencyKey: "idem-pay"}
	svc := NewService(&fakeRepo{idempotentPayment: existing}, nil)
	p, err := svc.CreatePayment(context.Background(), "ord_1", 5200, "idem-pay")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.PaymentID != existing.PaymentID {
		t.Fatalf("expected existing payment, got %+v", p)
	}
}
