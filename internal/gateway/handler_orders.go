package gateway

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"minimall-lab/internal/gateway/middleware"
	pb "minimall-protocol/gen/go/pb"
)

func (h *Handler) createOrder(c *gin.Context) {
	var body struct {
		UserID         string `json:"userID"`
		ReservationID  string `json:"reservationID"`
		IdempotencyKey string `json:"idempotencyKey"`
		Items          []struct {
			ProductID string `json:"productID"`
			Quantity  int32  `json:"quantity"`
		} `json:"items"`
	}
	if !bindJSON(c, &body) {
		return
	}
	uid := middleware.UserIDFromContext(c)
	if uid != "" && body.UserID != "" && uid != body.UserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "token user mismatch"})
		return
	}
	if body.UserID == "" {
		body.UserID = uid
	}
	if body.IdempotencyKey == "" {
		body.IdempotencyKey = c.GetHeader("Idempotency-Key")
	}
	req := &pb.CreateOrderRequest{UserId: body.UserID, ReservationId: body.ReservationID, IdempotencyKey: body.IdempotencyKey}
	for _, item := range body.Items {
		req.Items = append(req.Items, &pb.OrderItem{ProductId: item.ProductID, Quantity: item.Quantity})
	}
	resp, err := h.clients.Order.CreateOrder(c.Request.Context(), req)
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	respondPB(c, resp, nil)
}

func (h *Handler) getOrder(c *gin.Context) {
	if order, ok := h.requireOrderOwner(c, c.Param("orderID")); ok {
		respondPB(c, order, nil)
	}
}

func (h *Handler) payOrder(c *gin.Context) {
	orderID := c.Param("orderID")
	if _, ok := h.requireOrderOwner(c, orderID); !ok {
		return
	}
	resp, err := h.clients.Payment.PayOrder(c.Request.Context(), &pb.PayOrderRequest{
		OrderId:        orderID,
		IdempotencyKey: c.GetHeader("Idempotency-Key"),
	})
	respondPB(c, resp, err)
}

func (h *Handler) getPayment(c *gin.Context) {
	payment, err := h.clients.Payment.GetPayment(c.Request.Context(), &pb.GetPaymentRequest{PaymentId: c.Param("paymentID")})
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	if _, ok := h.requireOrderOwner(c, payment.GetOrderId()); !ok {
		return
	}
	respondPB(c, payment, nil)
}

func (h *Handler) listOrders(c *gin.Context) {
	uid := middleware.UserIDFromContext(c)
	q := userOrderQuery(c, uid, 20)
	resp, err := h.clients.Analytics.ListOrders(c.Request.Context(), q)
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	if resp.GetTotal() == 0 {
		fallback, err := h.clients.Order.ListUserOrders(c.Request.Context(), &pb.ListUserOrdersRequest{
			UserId: uid, Status: q.Status, Page: q.Page, PageSize: q.PageSize,
		})
		if err == nil && fallback.GetTotal() > 0 {
			respondPB(c, ordersToListResponse(fallback), nil)
			return
		}
	}
	respondPB(c, resp, nil)
}

func ordersToListResponse(in *pb.ListUserOrdersResponse) *pb.ListOrdersResponse {
	out := &pb.ListOrdersResponse{
		Total: in.GetTotal(), Page: in.GetPage(), PageSize: in.GetPageSize(),
	}
	for _, o := range in.GetOrders() {
		out.Orders = append(out.Orders, &pb.OrderReadModel{
			OrderId: o.GetOrderId(), UserId: o.GetUserId(), Amount: o.GetAmount(), Status: o.GetStatus(),
		})
	}
	return out
}

func (h *Handler) meOverview(c *gin.Context) {
	uid := middleware.UserIDFromContext(c)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "login required"})
		return
	}
	limit := boundedIntQuery(c, "limit", 10, 50)
	resp, err := h.clients.Analytics.ListOrders(c.Request.Context(), &pb.OrderQuery{
		UserId: uid, SortBy: "created_at", SortOrder: "desc", Page: 1, PageSize: int32(limit),
	})
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	if resp.GetTotal() == 0 {
		fallback, err := h.clients.Order.ListUserOrders(c.Request.Context(), &pb.ListUserOrdersRequest{
			UserId: uid, Page: 1, PageSize: int32(limit),
		})
		if err == nil && fallback.GetTotal() > 0 {
			resp = ordersToListResponse(fallback)
		}
	}
	var paid, pending int
	recentOrders := make([]map[string]any, 0, len(resp.Orders))
	for _, o := range resp.Orders {
		switch o.GetStatus() {
		case "PAID":
			paid++
		case "PAYMENT_PENDING", "STOCK_LOCKED":
			pending++
		}
		if m, err := protoToMap(o); err == nil {
			recentOrders = append(recentOrders, m)
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"userID": uid, "totalOrders": resp.GetTotal(),
		"paidOrders": paid, "pendingPayments": pending, "recentOrders": recentOrders,
	})
}
