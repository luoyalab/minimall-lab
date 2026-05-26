package gateway

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
	pb "minimall-protocol/gen/go/pb"
)

const gatewayRequestTimeout = 5 * time.Second

func SetupRouter(clients *Clients, metrics *kit.Metrics, readiness ...kit.ReadinessCheck) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), gatewayRequestTimeout)
		defer cancel()

		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = kit.NewID("trace")
		}
		c.Header("X-Trace-ID", traceID)
		c.Request = c.Request.WithContext(kit.WithTraceID(ctx, traceID))
		metrics.Inc("minimall_requests_total")
		c.Next()
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	ready := kit.ReadinessCheck(nil)
	if len(readiness) > 0 {
		ready = readiness[0]
	}
	r.GET("/readyz", gin.WrapF(kit.ReadyHandler(kit.ServiceGateway, ready)))
	r.GET("/metrics", gin.WrapH(metrics.Handler()))

	r.POST("/users", func(c *gin.Context) {
		var body struct {
			UserID   string `json:"userID"`
			Nickname string `json:"nickname"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := clients.User.CreateUser(c.Request.Context(), &pb.CreateUserRequest{
			UserId: body.UserID, Nickname: body.Nickname,
		})
		respondPB(c, resp, err)
	})
	r.GET("/users/:userID", func(c *gin.Context) {
		resp, err := clients.User.GetUser(c.Request.Context(), &pb.GetUserRequest{UserId: c.Param("userID")})
		respondPB(c, resp, err)
	})

	r.POST("/products", func(c *gin.Context) {
		var body struct {
			ProductID string `json:"productID"`
			Name      string `json:"name"`
			Price     int64  `json:"price"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := clients.Product.CreateProduct(c.Request.Context(), &pb.CreateProductRequest{
			ProductId: body.ProductID, Name: body.Name, Price: body.Price,
		})
		respondPB(c, resp, err)
	})
	r.GET("/products", func(c *gin.Context) {
		resp, err := clients.Product.ListProducts(c.Request.Context(), &pb.Empty{})
		respondPB(c, resp, err)
	})
	r.GET("/products/:productID", func(c *gin.Context) {
		resp, err := clients.Product.GetProduct(c.Request.Context(), &pb.GetProductRequest{ProductId: c.Param("productID")})
		respondPB(c, resp, err)
	})

	r.POST("/inventory", func(c *gin.Context) {
		var body struct {
			ProductID string `json:"productID"`
			Quantity  int32  `json:"quantity"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := clients.Inventory.SetStock(c.Request.Context(), &pb.SetStockRequest{
			ProductId: body.ProductID, Quantity: body.Quantity,
		})
		respondPB(c, resp, err)
	})
	r.GET("/inventory/:productID", func(c *gin.Context) {
		resp, err := clients.Inventory.GetStock(c.Request.Context(), &pb.GetStockRequest{ProductId: c.Param("productID")})
		respondPB(c, resp, err)
	})

	r.POST("/orders", func(c *gin.Context) {
		var body struct {
			UserID string `json:"userID"`
			Items  []struct {
				ProductID string `json:"productID"`
				Quantity  int32  `json:"quantity"`
			} `json:"items"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		req := &pb.CreateOrderRequest{UserId: body.UserID}
		for _, item := range body.Items {
			req.Items = append(req.Items, &pb.OrderItem{ProductId: item.ProductID, Quantity: item.Quantity})
		}
		resp, err := clients.Order.CreateOrder(c.Request.Context(), req)
		respondPB(c, resp, err)
	})
	r.GET("/orders/:orderID", func(c *gin.Context) {
		resp, err := clients.Order.GetOrder(c.Request.Context(), &pb.GetOrderRequest{OrderId: c.Param("orderID")})
		respondPB(c, resp, err)
	})

	r.POST("/payments/:orderID/pay", func(c *gin.Context) {
		resp, err := clients.Payment.PayOrder(c.Request.Context(), &pb.PayOrderRequest{OrderId: c.Param("orderID")})
		respondPB(c, resp, err)
	})
	r.GET("/payments/:paymentID", func(c *gin.Context) {
		resp, err := clients.Payment.GetPayment(c.Request.Context(), &pb.GetPaymentRequest{PaymentId: c.Param("paymentID")})
		respondPB(c, resp, err)
	})

	r.GET("/admin/overview", func(c *gin.Context) {
		resp, err := clients.Analytics.Overview(c.Request.Context(), &pb.Empty{})
		respondPB(c, resp, err)
	})

	return r
}

func respondPB(c *gin.Context, out any, err error) {
	if err != nil {
		code := http.StatusBadGateway
		if ce, ok := err.(errors.CodeError); ok {
			code = errorCodeToHTTP(ce.Code())
		}
		c.JSON(code, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func errorCodeToHTTP(c int) int {
	switch {
	case c >= 10001 && c <= 19999:
		return http.StatusNotFound
	case c >= 20001 && c <= 29999:
		return http.StatusNotFound
	case c >= 40001:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
