package gateway

import (
	"github.com/gin-gonic/gin"
	"minimall-lab/internal/gateway/middleware"
	"minimall-lab/internal/kit/errors"
	pb "minimall-protocol/gen/go/pb"
)

func (h *Handler) getCart(c *gin.Context) {
	uid := middleware.UserIDFromContext(c)
	resp, err := h.clients.User.GetCart(c.Request.Context(), &pb.GetCartRequest{UserId: uid})
	respondPB(c, resp, err)
}

func (h *Handler) addCartItem(c *gin.Context) {
	uid := middleware.UserIDFromContext(c)
	var body struct {
		ProductID   string `json:"productID"`
		ProductName string `json:"productName"`
		PriceCents  int64  `json:"priceCents"`
		Quantity    int32  `json:"quantity"`
	}
	if !bindJSON(c, &body) {
		return
	}
	product, err := h.clients.Product.GetProduct(c.Request.Context(), &pb.GetProductRequest{ProductId: body.ProductID})
	if err != nil {
		respondPB(c, nil, err)
		return
	}
	if product.GetStatus() != "" && product.GetStatus() != "ON_SALE" {
		respondPB(c, nil, errors.ErrBadRequestErr.Wrap("product is not on sale"))
		return
	}
	priceCents := product.GetPrice()
	name := product.GetName()
	if name == "" {
		name = body.ProductName
	}
	resp, err := h.clients.User.AddCartItem(c.Request.Context(), &pb.AddCartItemRequest{
		UserId: uid, ProductId: body.ProductID, ProductName: name,
		PriceCents: priceCents, Quantity: body.Quantity,
	})
	respondPB(c, resp, err)
}

func (h *Handler) updateCartItem(c *gin.Context) {
	uid := middleware.UserIDFromContext(c)
	var body struct {
		Quantity int32 `json:"quantity"`
	}
	if !bindJSON(c, &body) {
		return
	}
	resp, err := h.clients.User.UpdateCartItem(c.Request.Context(), &pb.UpdateCartItemRequest{
		UserId: uid, ProductId: c.Param("productID"), Quantity: body.Quantity,
	})
	respondPB(c, resp, err)
}

func (h *Handler) removeCartItem(c *gin.Context) {
	uid := middleware.UserIDFromContext(c)
	resp, err := h.clients.User.RemoveCartItem(c.Request.Context(), &pb.RemoveCartItemRequest{
		UserId: uid, ProductId: c.Param("productID"),
	})
	respondPB(c, resp, err)
}

func (h *Handler) clearCart(c *gin.Context) {
	uid := middleware.UserIDFromContext(c)
	resp, err := h.clients.User.ClearCart(c.Request.Context(), &pb.ClearCartRequest{UserId: uid})
	respondPB(c, resp, err)
}
