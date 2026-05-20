package gateway

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

func SetupRouter(client kit.ServiceClient, metrics *kit.Metrics) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), func(c *gin.Context) {
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = kit.NewID("trace")
		}
		c.Header("X-Trace-ID", traceID)
		c.Request = c.Request.WithContext(kit.WithTraceID(c.Request.Context(), traceID))
		metrics.Inc("minimall_requests_total")
		c.Next()
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/metrics", gin.WrapH(metrics.Handler()))

	r.POST("/users", callJSON(client, "user-service", "CreateUser"))
	r.GET("/users/:userID", callParam(client, "user-service", "GetUser", "userID"))
	r.POST("/products", callJSON(client, "product-service", "CreateProduct"))
	r.GET("/products", callFixed(client, "product-service", "ListProducts"))
	r.GET("/products/:productID", callParam(client, "product-service", "GetProduct", "productID"))
	r.POST("/inventory", callJSON(client, "inventory-service", "SetStock"))
	r.GET("/inventory/:productID", callParam(client, "inventory-service", "GetStock", "productID"))
	r.POST("/orders", callJSON(client, "order-service", "CreateOrder"))
	r.GET("/orders/:orderID", callParam(client, "order-service", "GetOrder", "orderID"))
	r.POST("/payments/:orderID/pay", callParam(client, "payment-service", "PayOrder", "orderID"))
	r.GET("/payments/:paymentID", callParam(client, "payment-service", "GetPayment", "paymentID"))
	r.GET("/admin/overview", callFixed(client, "analytics-service", "Overview"))

	return r
}

func callJSON(client kit.ServiceClient, service, method string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in map[string]any
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		out, err := client.Call(c.Request.Context(), service, method, in)
		respond(c, out, err)
	}
}

func callParam(client kit.ServiceClient, service, method, param string) gin.HandlerFunc {
	return func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), service, method, map[string]any{param: c.Param(param)})
		respond(c, out, err)
	}
}

func callFixed(client kit.ServiceClient, service, method string) gin.HandlerFunc {
	return func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), service, method, nil)
		respond(c, out, err)
	}
}

func respond(c *gin.Context, out map[string]any, err error) {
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
