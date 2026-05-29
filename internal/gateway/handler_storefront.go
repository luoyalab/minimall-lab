package gateway

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	pb "minimall-protocol/gen/go/pb"
)

func (h *Handler) storefrontHome(c *gin.Context) {
	ctx := c.Request.Context()
	products, err := h.clients.Product.ListProducts(ctx, &pb.ListProductsQuery{
		Page: 1, PageSize: 60, Status: "ON_SALE",
	})
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	out, err := protoToMap(products)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if h.redis == nil {
		c.JSON(http.StatusOK, out)
		return
	}
	activityID, err := h.redis.Get(ctx, storefrontCurrentFlashActivityKey).Result()
	if err != nil || strings.TrimSpace(activityID) == "" {
		c.JSON(http.StatusOK, out)
		return
	}
	flash, err := h.clients.FlashSale.GetActivity(ctx, &pb.GetFlashSaleActivityRequest{ActivityId: activityID})
	if err == nil && flash != nil {
		if flashMap, err := protoToMap(flash); err == nil {
			out["flashActivity"] = flashMap
		}
		out["flashActivityID"] = flash.GetActivityId()
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) storefrontProducts(c *gin.Context) {
	q := &pb.ListProductsQuery{Status: "ON_SALE", Page: 1, PageSize: 60}
	q.Page = int32(intQuery(c, "page", 1))
	q.PageSize = int32(boundedIntQuery(c, "pageSize", 60, 100))
	resp, err := h.clients.Product.ListProducts(c.Request.Context(), q)
	respondPB(c, resp, err)
}

func (h *Handler) setCurrentFlashActivity(c *gin.Context, activityID string) {
	if h.redis == nil || strings.TrimSpace(activityID) == "" {
		return
	}
	_ = h.redis.Set(c.Request.Context(), storefrontCurrentFlashActivityKey, activityID, 0).Err()
}
