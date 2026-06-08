package gateway

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// documentedHTTPRoutes is the canonical list of user-facing HTTP routes (excludes /metrics).
var documentedHTTPRoutes = []string{
	"GET /healthz",
	"GET /readyz",
	"POST /auth/token",
	"POST /auth/register",
	"POST /auth/login",
	"POST /admin/auth/login",
	"POST /users",
	"GET /users/:userID",
	"GET /users/:userID/addresses",
	"POST /users/:userID/addresses",
	"DELETE /users/:userID/addresses/:addressID",
	"POST /users/:userID/addresses/:addressID/default",
	"POST /categories",
	"GET /categories",
	"POST /brands",
	"GET /brands",
	"POST /spus",
	"GET /spus",
	"GET /spus/:spuID",
	"POST /skus",
	"GET /skus/:skuID",
	"GET /spus/:spuID/skus",
	"PATCH /skus/:skuID/status",
	"POST /admin/publish-product",
	"GET /storefront/home",
	"GET /storefront/products",
	"GET /products",
	"GET /products/:productID",
	"GET /products/:productID/ratings",
	"POST /products/:productID/image/upload-url",
	"POST /products/:productID/image/confirm",
	"POST /inventory",
	"GET /inventory/:productID",
	"GET /cart",
	"POST /cart/items",
	"PUT /cart/items/:productID",
	"DELETE /cart/items/:productID",
	"DELETE /cart",
	"POST /admin/flash-sales",
	"POST /admin/flash-sales/:activityID/publish",
	"GET /flash-sales/:activityID",
	"POST /flash-sales/:activityID/reserve",
	"POST /flash-sales/reservations/:reservationID/confirm",
	"POST /flash-sales/reservations/:reservationID/cancel",
	"POST /orders",
	"GET /orders",
	"GET /orders/:orderID",
	"GET /me/overview",
	"POST /payments/:orderID/pay",
	"GET /payments/:paymentID",
	"POST /orders/:orderID/ratings",
	"POST /ratings/:ratingID/replies",
	"GET /ratings/:ratingID/replies",
	"GET /admin/overview",
	"GET /admin/orders",
	"GET /admin/stats/daily",
	"GET /admin/products/sales",
	"GET /admin/cdc/status",
}

func TestRoutesManifest_MinimumCount(t *testing.T) {
	assert.GreaterOrEqual(t, len(documentedHTTPRoutes), 55, "update api_coverage_test when adding routes")
}
