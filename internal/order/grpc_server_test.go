package order

import (
	"testing"

	pb "minimall-protocol/gen/go/pb"
)

func TestOrderToPB_MapsFields(t *testing.T) {
	out := orderToPB(
		Order{OrderID: "ord_1", UserID: "usr_1", Amount: 9900, Status: "PAID", ReservationID: "fsr_1"},
		[]OrderItem{{ProductID: "prd_1", Quantity: 2, Price: 4950}},
		&pb.Payment{PaymentId: "pay_1", OrderId: "ord_1", Amount: 9900, Status: "PAID"},
	)
	if out.OrderId != "ord_1" || out.UserId != "usr_1" || out.Amount != 9900 {
		t.Fatalf("unexpected order mapping: %+v", out)
	}
	if len(out.Items) != 1 || out.Items[0].ProductId != "prd_1" || out.Items[0].Quantity != 2 {
		t.Fatalf("unexpected items mapping: %+v", out.Items)
	}
	if out.Payment == nil || out.Payment.PaymentId != "pay_1" || out.Payment.Status != "PAID" {
		t.Fatalf("unexpected payment mapping: %+v", out.Payment)
	}
}
