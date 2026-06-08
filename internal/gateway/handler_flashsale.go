package gateway

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"minimall-lab/internal/gateway/middleware"
	pb "minimall-protocol/gen/go/pb"
)

func (h *Handler) adminCreateFlashSale(c *gin.Context) {
	var body struct {
		Title     string `json:"title"`
		StartUnix int64  `json:"startUnix"`
		EndUnix   int64  `json:"endUnix"`
		SKUs      []struct {
			ProductID       string `json:"productId"`
			FlashPriceCents int64  `json:"flashPriceCents"`
			TotalQuota      int32  `json:"totalQuota"`
			LimitPerUser    int32  `json:"limitPerUser"`
		} `json:"skus"`
	}
	if !bindJSON(c, &body) {
		return
	}
	req := &pb.CreateFlashSaleActivityRequest{
		Title: body.Title, StartUnix: body.StartUnix, EndUnix: body.EndUnix,
	}
	for _, sku := range body.SKUs {
		req.Skus = append(req.Skus, &pb.FlashSaleSKU{
			ProductId: sku.ProductID, FlashPriceCents: sku.FlashPriceCents,
			TotalQuota: sku.TotalQuota, LimitPerUser: sku.LimitPerUser,
		})
	}
	resp, err := h.clients.FlashSale.CreateActivity(c.Request.Context(), req)
	respondPB(c, resp, err)
}

func (h *Handler) adminPublishFlashSale(c *gin.Context) {
	resp, err := h.clients.FlashSale.PublishActivity(c.Request.Context(), &pb.PublishFlashSaleActivityRequest{
		ActivityId: c.Param("activityID"),
	})
	respondPB(c, resp, err)
}

func (h *Handler) getFlashSaleActivity(c *gin.Context) {
	resp, err := h.clients.FlashSale.GetActivity(c.Request.Context(), &pb.GetFlashSaleActivityRequest{
		ActivityId: c.Param("activityID"),
	})
	respondPB(c, resp, err)
}

func (h *Handler) reserveFlashSale(c *gin.Context) {
	uid := middleware.UserIDFromContext(c)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "login required"})
		return
	}
	var body struct {
		ProductID      string `json:"productID"`
		ProductId      string `json:"productId"`
		Quantity       int32  `json:"quantity"`
		IdempotencyKey string `json:"idempotencyKey"`
	}
	if !bindJSON(c, &body) {
		return
	}
	productID := body.ProductID
	if productID == "" {
		productID = body.ProductId
	}
	if body.IdempotencyKey == "" {
		body.IdempotencyKey = c.GetHeader("Idempotency-Key")
	}
	resp, err := h.clients.FlashSale.TryReserve(c.Request.Context(), &pb.TryFlashSaleReserveRequest{
		ActivityId:     c.Param("activityID"),
		ProductId:      productID,
		UserId:         uid,
		Quantity:       body.Quantity,
		IdempotencyKey: body.IdempotencyKey,
	})
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	if resp == nil || resp.GetReservation() == nil {
		c.JSON(http.StatusOK, gin.H{})
		return
	}
	r := resp.GetReservation()
	c.JSON(http.StatusOK, gin.H{
		"reservationID":   r.GetReservationId(),
		"reservationId":   r.GetReservationId(),
		"activityID":      r.GetActivityId(),
		"productID":       r.GetProductId(),
		"flashPriceCents": r.GetFlashPriceCents(),
		"quantity":        r.GetQuantity(),
		"status":          r.GetStatus(),
		"reservation":     r,
	})
}

func (h *Handler) confirmFlashReservation(c *gin.Context) {
	resp, err := h.clients.FlashSale.ConfirmReservation(c.Request.Context(), &pb.ConfirmFlashSaleReservationRequest{
		ReservationId: c.Param("reservationID"),
	})
	respondPB(c, resp, err)
}

func (h *Handler) cancelFlashReservation(c *gin.Context) {
	resp, err := h.clients.FlashSale.CancelReservation(c.Request.Context(), &pb.CancelFlashSaleReservationRequest{
		ReservationId: c.Param("reservationID"),
	})
	respondPB(c, resp, err)
}

func setupFlashSaleRoutes(r *gin.Engine, protected *gin.RouterGroup, admin *gin.RouterGroup, h *Handler) {
	admin.POST("/flash-sales", h.adminCreateFlashSale)
	admin.POST("/flash-sales/:activityID/publish", h.adminPublishFlashSale)
	r.GET("/flash-sales/:activityID", h.getFlashSaleActivity)
	protected.POST("/flash-sales/:activityID/reserve", h.reserveFlashSale)
	protected.POST("/flash-sales/reservations/:reservationID/confirm", h.confirmFlashReservation)
	protected.POST("/flash-sales/reservations/:reservationID/cancel", h.cancelFlashReservation)
}
