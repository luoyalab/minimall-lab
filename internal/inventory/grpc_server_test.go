package inventory

import "testing"

func TestToPB_MapsFields(t *testing.T) {
	out := toPB(Stock{ProductID: "prd_1", Quantity: 12})
	if out.ProductId != "prd_1" || out.Quantity != 12 {
		t.Fatalf("unexpected stock mapping: %+v", out)
	}
}
