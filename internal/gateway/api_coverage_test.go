package gateway

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// apiCase exercises one HTTP route against the in-memory gateway (layer 2: API/httptest).
type apiCase struct {
	name       string
	method     string
	path       string
	body       string
	auth       string // "", "user", "admin", "admin-key"
	wantStatus int
}

func TestAPICoverage_AllRoutes(t *testing.T) {
	ts := testRouterWithClients(fullStubClients())
	defer ts.Close()

	userAuth := bearerToken(t, apiTestUserID)
	adminAuth := adminBearer(t, ts.URL)
	now := time.Now().Unix()

	const (
		productID     = "prd_cov"
		spuID         = "spu_cov"
		skuID         = "sku_cov"
		catID         = "cat_cov"
		brandID       = "brand_cov"
		orderID       = "ord_test"
		paymentID     = "pay_test"
		activityID    = "fsa_test"
		reservationID = "fsr_test"
		ratingID      = "rtg_test"
		userID        = apiTestUserID
	)

	cases := []apiCase{
		{name: "healthz", method: http.MethodGet, path: "/healthz", wantStatus: http.StatusOK},
		{name: "readyz", method: http.MethodGet, path: "/readyz", wantStatus: http.StatusOK},

		{name: "auth_token", method: http.MethodPost, path: "/auth/token", body: fmt.Sprintf(`{"userID":%q}`, userID), wantStatus: http.StatusOK},
		{name: "auth_register", method: http.MethodPost, path: "/auth/register", body: `{"username":"cov_user","password":"pass123","nickname":"Cov"}`, wantStatus: http.StatusOK},
		{name: "auth_login", method: http.MethodPost, path: "/auth/login", body: `{"username":"cov_user","password":"pass123"}`, wantStatus: http.StatusOK},
		{name: "admin_auth_login", method: http.MethodPost, path: "/admin/auth/login", body: `{"username":"admin","password":"admin-pass"}`, wantStatus: http.StatusOK},

		{name: "create_user", method: http.MethodPost, path: "/users", body: fmt.Sprintf(`{"userID":%q,"nickname":"Cov User"}`, userID), wantStatus: http.StatusOK},
		{name: "get_user", method: http.MethodGet, path: fmt.Sprintf("/users/%s", userID), wantStatus: http.StatusOK},
		{name: "create_address", method: http.MethodPost, path: fmt.Sprintf("/users/%s/addresses", userID), auth: "user", body: `{"contactName":"T","phone":"13800000000","region":"ZJ","detail":"St 1"}`, wantStatus: http.StatusOK},
		{name: "list_addresses", method: http.MethodGet, path: fmt.Sprintf("/users/%s/addresses", userID), auth: "user", wantStatus: http.StatusOK},
		{name: "set_default_address", method: http.MethodPost, path: fmt.Sprintf("/users/%s/addresses/addr_test/default", userID), auth: "user", wantStatus: http.StatusOK},
		{name: "delete_address", method: http.MethodDelete, path: fmt.Sprintf("/users/%s/addresses/addr_test", userID), auth: "user", wantStatus: http.StatusOK},

		{name: "create_category", method: http.MethodPost, path: "/categories", body: fmt.Sprintf(`{"categoryID":%q,"name":"Cat"}`, catID), wantStatus: http.StatusOK},
		{name: "list_categories", method: http.MethodGet, path: "/categories", wantStatus: http.StatusOK},
		{name: "create_brand", method: http.MethodPost, path: "/brands", body: fmt.Sprintf(`{"brandID":%q,"name":"Brand"}`, brandID), wantStatus: http.StatusOK},
		{name: "list_brands", method: http.MethodGet, path: "/brands", wantStatus: http.StatusOK},
		{name: "create_spu", method: http.MethodPost, path: "/spus", body: fmt.Sprintf(`{"spuID":%q,"title":"SPU","categoryID":%q,"brandID":%q}`, spuID, catID, brandID), wantStatus: http.StatusOK},
		{name: "list_spus", method: http.MethodGet, path: "/spus", wantStatus: http.StatusOK},
		{name: "get_spu", method: http.MethodGet, path: fmt.Sprintf("/spus/%s", spuID), wantStatus: http.StatusOK},
		{name: "create_sku", method: http.MethodPost, path: "/skus", body: fmt.Sprintf(`{"skuID":%q,"spuID":%q,"spec":"default","price":9900}`, skuID, spuID), wantStatus: http.StatusOK},
		{name: "get_sku", method: http.MethodGet, path: fmt.Sprintf("/skus/%s", skuID), wantStatus: http.StatusOK},
		{name: "list_skus_by_spu", method: http.MethodGet, path: fmt.Sprintf("/spus/%s/skus", spuID), wantStatus: http.StatusOK},
		{name: "patch_sku_off", method: http.MethodPatch, path: fmt.Sprintf("/skus/%s/status", skuID), body: `{"status":"OFF_SALE"}`, wantStatus: http.StatusOK},
		{name: "patch_sku_on", method: http.MethodPatch, path: fmt.Sprintf("/skus/%s/status", skuID), body: `{"status":"ON_SALE"}`, wantStatus: http.StatusOK},

		{name: "admin_publish_product", method: http.MethodPost, path: "/admin/publish-product", auth: "admin", body: fmt.Sprintf(`{"productID":%q,"name":"Cov Product","price":9900,"quantity":10}`, productID), wantStatus: http.StatusOK},
		{name: "storefront_home", method: http.MethodGet, path: "/storefront/home", wantStatus: http.StatusOK},
		{name: "storefront_products", method: http.MethodGet, path: "/storefront/products?page=1&pageSize=10", wantStatus: http.StatusOK},
		{name: "list_products", method: http.MethodGet, path: "/products", wantStatus: http.StatusOK},
		{name: "get_product", method: http.MethodGet, path: fmt.Sprintf("/products/%s", productID), wantStatus: http.StatusOK},
		{name: "list_product_ratings", method: http.MethodGet, path: fmt.Sprintf("/products/%s/ratings", productID), wantStatus: http.StatusOK},
		{name: "product_image_upload", method: http.MethodPost, path: fmt.Sprintf("/products/%s/image/upload-url", productID), auth: "user", body: `{"contentType":"image/png"}`, wantStatus: http.StatusOK},
		{name: "product_image_confirm", method: http.MethodPost, path: fmt.Sprintf("/products/%s/image/confirm", productID), auth: "user", body: `{"objectKey":"obj_test"}`, wantStatus: http.StatusOK},

		{name: "set_inventory", method: http.MethodPost, path: "/inventory", auth: "admin-key", body: fmt.Sprintf(`{"productID":%q,"quantity":20}`, productID), wantStatus: http.StatusOK},
		{name: "get_inventory", method: http.MethodGet, path: fmt.Sprintf("/inventory/%s", productID), wantStatus: http.StatusOK},

		{name: "add_cart_item", method: http.MethodPost, path: "/cart/items", auth: "user", body: fmt.Sprintf(`{"productID":%q,"quantity":1}`, productID), wantStatus: http.StatusOK},
		{name: "get_cart", method: http.MethodGet, path: "/cart", auth: "user", wantStatus: http.StatusOK},
		{name: "update_cart_item", method: http.MethodPut, path: fmt.Sprintf("/cart/items/%s", productID), auth: "user", body: `{"quantity":2}`, wantStatus: http.StatusOK},
		{name: "remove_cart_item", method: http.MethodDelete, path: fmt.Sprintf("/cart/items/%s", productID), auth: "user", wantStatus: http.StatusOK},
		{name: "clear_cart", method: http.MethodDelete, path: "/cart", auth: "user", wantStatus: http.StatusOK},

		{name: "admin_create_flash", method: http.MethodPost, path: "/admin/flash-sales", auth: "admin", body: fmt.Sprintf(`{"title":"Cov Flash","startUnix":%d,"endUnix":%d,"skus":[{"productId":%q,"flashPriceCents":8800,"totalQuota":5,"limitPerUser":1}]}`, now+60, now+7200, productID), wantStatus: http.StatusOK},
		{name: "admin_publish_flash", method: http.MethodPost, path: fmt.Sprintf("/admin/flash-sales/%s/publish", activityID), auth: "admin", wantStatus: http.StatusOK},
		{name: "get_flash_activity", method: http.MethodGet, path: fmt.Sprintf("/flash-sales/%s", activityID), wantStatus: http.StatusOK},
		{name: "reserve_flash", method: http.MethodPost, path: fmt.Sprintf("/flash-sales/%s/reserve", activityID), auth: "user", body: fmt.Sprintf(`{"productId":%q,"quantity":1,"idempotencyKey":"cov-idem"}`, productID), wantStatus: http.StatusOK},
		{name: "confirm_reservation", method: http.MethodPost, path: fmt.Sprintf("/flash-sales/reservations/%s/confirm", reservationID), auth: "user", wantStatus: http.StatusOK},
		{name: "cancel_reservation", method: http.MethodPost, path: fmt.Sprintf("/flash-sales/reservations/%s/cancel", reservationID), auth: "user", wantStatus: http.StatusOK},

		{name: "create_order", method: http.MethodPost, path: "/orders", auth: "user", body: fmt.Sprintf(`{"idempotencyKey":"cov-order","items":[{"productID":%q,"quantity":1}]}`, productID), wantStatus: http.StatusOK},
		{name: "list_orders", method: http.MethodGet, path: "/orders", auth: "user", wantStatus: http.StatusOK},
		{name: "get_order", method: http.MethodGet, path: fmt.Sprintf("/orders/%s", orderID), auth: "user", wantStatus: http.StatusOK},
		{name: "me_overview", method: http.MethodGet, path: "/me/overview", auth: "user", wantStatus: http.StatusOK},
		{name: "pay_order", method: http.MethodPost, path: fmt.Sprintf("/payments/%s/pay", orderID), auth: "user", wantStatus: http.StatusOK},
		{name: "get_payment", method: http.MethodGet, path: fmt.Sprintf("/payments/%s", paymentID), auth: "user", wantStatus: http.StatusOK},

		{name: "create_rating", method: http.MethodPost, path: fmt.Sprintf("/orders/%s/ratings", orderID), auth: "user", body: fmt.Sprintf(`{"productID":%q,"stars":5,"content":"good"}`, productID), wantStatus: http.StatusOK},
		{name: "create_rating_reply", method: http.MethodPost, path: fmt.Sprintf("/ratings/%s/replies", ratingID), auth: "user", body: `{"content":"thanks"}`, wantStatus: http.StatusOK},
		{name: "list_rating_replies", method: http.MethodGet, path: fmt.Sprintf("/ratings/%s/replies", ratingID), wantStatus: http.StatusOK},

		{name: "admin_overview", method: http.MethodGet, path: "/admin/overview", auth: "admin", wantStatus: http.StatusOK},
		{name: "admin_orders", method: http.MethodGet, path: "/admin/orders", auth: "admin", wantStatus: http.StatusOK},
		{name: "admin_daily_stats", method: http.MethodGet, path: "/admin/stats/daily", auth: "admin", wantStatus: http.StatusOK},
		{name: "admin_product_sales", method: http.MethodGet, path: "/admin/products/sales", auth: "admin", wantStatus: http.StatusOK},
		{name: "admin_cdc_status", method: http.MethodGet, path: "/admin/cdc/status", auth: "admin", wantStatus: http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var code int
			switch tc.auth {
			case "user":
				code, _ = doJSON(t, tc.method, ts.URL+tc.path, userAuth, tc.body)
			case "admin":
				code, _ = doJSON(t, tc.method, ts.URL+tc.path, adminAuth, tc.body)
			case "admin-key":
				code, _ = doJSONAdminKey(t, tc.method, ts.URL+tc.path, tc.body)
			default:
				code, _ = doJSON(t, tc.method, ts.URL+tc.path, "", tc.body)
			}
			assert.Equal(t, tc.wantStatus, code, "%s %s", tc.method, tc.path)
		})
	}
}

func TestAPICoverage_AuthGuards(t *testing.T) {
	ts := testRouterWithClients(fullStubClients())
	defer ts.Close()

	code, _ := doJSON(t, http.MethodPost, ts.URL+"/orders", "", `{"items":[]}`)
	assert.Equal(t, http.StatusUnauthorized, code)

	code, _ = doJSON(t, http.MethodPost, ts.URL+"/products", "", `{"productID":"p","name":"n","price":100}`)
	assert.Equal(t, http.StatusForbidden, code)

	code, _ = doJSON(t, http.MethodPost, ts.URL+"/admin/publish-product", bearerToken(t, apiTestUserID), `{}`)
	assert.Equal(t, http.StatusForbidden, code)
}

func TestCreateOrderRejectsClientOrderID(t *testing.T) {
	ts := testRouterWithClients(fullStubClients())
	defer ts.Close()
	auth := bearerToken(t, apiTestUserID)

	for _, body := range []string{
		`{"orderID":"ord-client","idempotencyKey":"idem-1","items":[{"productID":"prd_1","quantity":1}]}`,
		`{"order_id":"ord-client","idempotencyKey":"idem-2","items":[{"productID":"prd_1","quantity":1}]}`,
	} {
		code, out := doJSON(t, http.MethodPost, ts.URL+"/orders", auth, body)
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Equal(t, "order_id is generated by server", out["error"])
	}
}
