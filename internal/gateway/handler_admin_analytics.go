package gateway

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	pb "minimall-protocol/gen/go/pb"
)

func (h *Handler) adminOverview(c *gin.Context) {
	resp, err := h.clients.Analytics.Overview(c.Request.Context(), &pb.Empty{})
	respondPB(c, resp, err)
}

func (h *Handler) adminListOrders(c *gin.Context) {
	q := &pb.OrderQuery{
		UserId:    c.Query("userID"),
		Status:    c.Query("status"),
		SortBy:    c.DefaultQuery("sortBy", "created_at"),
		SortOrder: c.DefaultQuery("sortOrder", "desc"),
	}
	if v := c.Query("createdFrom"); v != "" {
		ts, err := parseUnixQuery(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		q.CreatedFromUnix = ts
	}
	if v := c.Query("createdTo"); v != "" {
		ts, err := parseUnixQuery(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		q.CreatedToUnix = ts
	}
	if p := c.Query("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil {
			q.Page = int32(n)
		}
	}
	if ps := c.Query("pageSize"); ps != "" {
		if n, err := strconv.Atoi(ps); err == nil {
			q.PageSize = int32(n)
		}
	}
	resp, err := h.clients.Analytics.ListOrders(c.Request.Context(), q)
	respondPB(c, resp, err)
}

func (h *Handler) adminDailyStats(c *gin.Context) {
	resp, err := h.clients.Analytics.DailyStats(c.Request.Context(), &pb.DailyStatsQuery{
		FromDate: c.Query("from"),
		ToDate:   c.Query("to"),
	})
	respondPB(c, resp, err)
}

func (h *Handler) adminProductSales(c *gin.Context) {
	var limit int32
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = int32(n)
		}
	}
	resp, err := h.clients.Analytics.ProductSales(c.Request.Context(), &pb.ProductSalesQuery{Limit: limit})
	respondPB(c, resp, err)
}

func (h *Handler) adminCDCStatus(c *gin.Context) {
	resp, err := h.clients.Analytics.CDCStatus(c.Request.Context(), &pb.Empty{})
	respondPB(c, resp, err)
}

func setupAdminAnalyticsRoutes(admin *gin.RouterGroup, h *Handler) {
	admin.GET("/overview", h.adminOverview)
	admin.GET("/orders", h.adminListOrders)
	admin.GET("/stats/daily", h.adminDailyStats)
	admin.GET("/products/sales", h.adminProductSales)
	admin.GET("/cdc/status", h.adminCDCStatus)
}
