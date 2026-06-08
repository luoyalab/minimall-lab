package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	pb "minimall-protocol/gen/go/pb"
	"minimall-lab/internal/kit/errors"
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

func TestErrorCodeToHTTP(t *testing.T) {
	cases := map[int]int{
		errors.ErrBadRequest:        http.StatusBadRequest,
		errors.ErrNotFound:          http.StatusNotFound,
		errors.ErrUnauthorizedCode:  http.StatusUnauthorized,
		errors.ErrUserNotFoundCode:  http.StatusNotFound,
		errors.ErrOrderNotFoundCode: http.StatusNotFound,
		99999:                       http.StatusInternalServerError,
	}
	for code, want := range cases {
		if got := errorCodeToHTTP(code); got != want {
			t.Fatalf("code %d: want %d, got %d", code, want, got)
		}
	}
}

func TestRespondPB_CodeErrorMapsHTTPStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	respondPB(c, nil, errors.ErrOrderNotFound)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}
