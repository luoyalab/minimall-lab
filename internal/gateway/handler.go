package gateway

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"minimall-lab/internal/gateway/middleware"
	pb "minimall-protocol/gen/go/pb"
)

type Handler struct {
	clients  *Clients
	settings *RuntimeSettings
	redis    *redis.Client
}

func newHandler(opts RouterOptions) *Handler {
	return &Handler{clients: opts.Clients, settings: opts.Settings, redis: opts.Redis}
}

func (h *Handler) requireSelf(c *gin.Context, pathUserID string) bool {
	jwtUID := middleware.UserIDFromContext(c)
	if jwtUID != "" && jwtUID != pathUserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "token user mismatch"})
		return false
	}
	return true
}

func (h *Handler) requireOrderOwner(c *gin.Context, orderID string) (*pb.Order, bool) {
	uid := middleware.UserIDFromContext(c)
	resp, err := h.clients.Order.GetOrder(c.Request.Context(), &pb.GetOrderRequest{OrderId: orderID})
	if err != nil {
		respondPB(c, nil, err)
		return nil, false
	}
	if uid != "" && resp.GetUserId() != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return nil, false
	}
	return resp, true
}
