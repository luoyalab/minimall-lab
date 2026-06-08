package payment

import "testing"

func TestPaymentToPB_MapsFields(t *testing.T) {
	out := paymentToPB(Payment{
		PaymentID: "pay_1",
		OrderID:   "ord_1",
		Amount:    5200,
		Status:    "PENDING",
	})
	if out.PaymentId != "pay_1" || out.OrderId != "ord_1" || out.Amount != 5200 || out.Status != "PENDING" {
		t.Fatalf("unexpected payment mapping: %+v", out)
	}
}
