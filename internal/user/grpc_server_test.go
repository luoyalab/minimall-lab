package user

import "testing"

func TestToPBCartItems_MapsFields(t *testing.T) {
	out := toPBCartItems([]CartItem{{
		ProductID: "prd_1", ProductName: "Phone", PriceCents: 199900, Quantity: 1,
	}})
	if len(out) != 1 {
		t.Fatalf("expected 1 cart item, got %d", len(out))
	}
	if out[0].ProductId != "prd_1" || out[0].ProductName != "Phone" || out[0].PriceCents != 199900 || out[0].Quantity != 1 {
		t.Fatalf("unexpected cart item mapping: %+v", out[0])
	}
}

func TestToPBAddress_MapsFields(t *testing.T) {
	out := toPBAddress(Address{
		AddressID: "addr_1", UserID: "usr_1", ContactName: "Tom", Phone: "13800000000",
		Region: "ZJ HZ", Detail: "Xihu 1", IsDefault: true,
	})
	if out.AddressId != "addr_1" || out.UserId != "usr_1" || !out.IsDefault {
		t.Fatalf("unexpected address mapping: %+v", out)
	}
}
