package gateway

import (
	"testing"

	pb "minimall-protocol/gen/go/pb"
)

func TestEnrichClientJSON_OrderAliases(t *testing.T) {
	out, err := protoToMap(&pb.Order{
		OrderId: "ord_1", UserId: "usr_1", Amount: 9900, Status: "PAYMENT_PENDING",
		Items: []*pb.OrderItem{{ProductId: "prd_1", Quantity: 1, Price: 9900}},
	})
	if err != nil {
		t.Fatalf("protoToMap: %v", err)
	}
	if out["orderID"] != "ord_1" || out["userID"] != "usr_1" {
		t.Fatalf("unexpected order map: %#v", out)
	}
	if out["totalAmount"] != "9900" && out["totalAmount"] != float64(9900) {
		t.Fatalf("missing totalAmount alias: %#v", out)
	}
	items, ok := out["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("expected items array")
	}
	item, ok := items[0].(map[string]any)
	if !ok || item["productID"] != "prd_1" {
		t.Fatalf("unexpected item map: %#v", items[0])
	}
}
