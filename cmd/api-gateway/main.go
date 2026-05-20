package main

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

func main() {
	cfg, err := kit.LoadConfig("configs/api-gateway.yml")
	if err != nil {
		slog.Error("load config", "error", err)
		return
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	discovery, err := kit.NewEtcdDiscovery(cfg.Etcd)
	if err != nil {
		logger.Error("connect etcd", "error", err)
		return
	}
	defer discovery.Close()
	client := kit.NewGRPCClient(discovery)
	if err := discovery.Register(context.Background(), cfg.Service.Name, cfg.HTTP.PublicURL); err != nil {
		logger.Warn("register gateway", "error", err)
	}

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
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"service": cfg.Service.Name, "status": "ok"}) })
	r.GET("/metrics", gin.WrapH(metrics.Handler()))

	r.POST("/users", callJSON(client, "user-service", "CreateUser"))
	r.GET("/users/:userID", func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), "user-service", "GetUser", map[string]any{"userID": c.Param("userID")})
		respond(c, out, err)
	})
	r.POST("/products", callJSON(client, "product-service", "CreateProduct"))
	r.GET("/products", func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), "product-service", "ListProducts", nil)
		respond(c, out, err)
	})
	r.GET("/products/:productID", func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), "product-service", "GetProduct", map[string]any{"productID": c.Param("productID")})
		respond(c, out, err)
	})
	r.POST("/inventory", callJSON(client, "inventory-service", "SetStock"))
	r.GET("/inventory/:productID", func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), "inventory-service", "GetStock", map[string]any{"productID": c.Param("productID")})
		respond(c, out, err)
	})
	r.POST("/orders", callJSON(client, "order-service", "CreateOrder"))
	r.GET("/orders/:orderID", func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), "order-service", "GetOrder", map[string]any{"orderID": c.Param("orderID")})
		respond(c, out, err)
	})
	r.POST("/payments/:orderID/pay", func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), "payment-service", "PayOrder", map[string]any{"orderID": c.Param("orderID")})
		respond(c, out, err)
	})
	r.GET("/payments/:paymentID", func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), "payment-service", "GetPayment", map[string]any{"paymentID": c.Param("paymentID")})
		respond(c, out, err)
	})
	r.GET("/admin/overview", func(c *gin.Context) {
		out, err := client.Call(c.Request.Context(), "analytics-service", "Overview", nil)
		respond(c, out, err)
	})

	logger.Info("api gateway listening", "addr", cfg.HTTP.Addr)
	if err := r.Run(cfg.HTTP.Addr); err != nil && !strings.Contains(err.Error(), "Server closed") {
		logger.Error("api gateway stopped", "error", err)
	}
}

func callJSON(client *kit.GRPCClient, service, method string) gin.HandlerFunc {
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
