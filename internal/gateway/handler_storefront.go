package gateway

import (
	"net/http"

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
	storefront, err := h.clients.FlashSale.GetStorefrontActivity(ctx, &pb.GetStorefrontActivityRequest{})
	if err == nil && storefront.GetFound() && storefront.GetActivity() != nil {
		if flashMap, err := protoToMap(storefront.GetActivity()); err == nil {
			out["flashActivity"] = flashMap
		}
		out["flashActivityID"] = storefront.GetActivity().GetActivityId()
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
