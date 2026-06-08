package gateway

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"minimall-lab/internal/gateway/middleware"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

const gatewayRequestTimeout = 15 * time.Second

type RouterOptions struct {
	Clients        *Clients
	Platform       *kit.Metrics
	GatewayMetrics *Metrics
	Settings       *RuntimeSettings
	Redis          *redis.Client
	Ready          kit.ReadinessCheck
	ServiceName    string
	TracingEnabled bool
}

func SetupRouter(opts RouterOptions) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	if opts.GatewayMetrics != nil {
		r.Use(middleware.WithGatewayMetrics(opts.GatewayMetrics))
	}
	if opts.TracingEnabled && opts.ServiceName != "" {
		r.Use(otelgin.Middleware(opts.ServiceName))
	}
	r.Use(middleware.RateLimit(opts.Redis, opts.Settings))
	r.Use(func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), gatewayRequestTimeout)
		defer cancel()
		if tid := c.GetHeader("X-Trace-ID"); tid != "" {
			ctx = kit.WithTraceID(ctx, tid)
		}
		c.Request = c.Request.WithContext(ctx)
		start := time.Now()
		c.Next()
		if tid := kit.TraceID(c.Request.Context()); tid != "" {
			c.Header("X-Trace-ID", tid)
		}
		if opts.Platform != nil {
			path := c.FullPath()
			if path == "" {
				path = c.Request.URL.Path
			}
			opts.Platform.ObserveHTTP(c.Request.Method, path, c.Writer.Status(), time.Since(start))
		}
	})
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Admin-Key, Idempotency-Key")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	ready := kit.ReadinessCheck(nil)
	if opts.Ready != nil {
		ready = opts.Ready
	}
	r.GET("/readyz", gin.WrapF(kit.ReadyHandler(kit.ServiceGateway, ready)))
	if opts.Platform != nil {
		r.GET("/metrics", gin.WrapH(opts.Platform.Handler()))
	}

	protected := r.Group("/", middleware.RequireJWT(opts.Settings))
	requireAdmin := middleware.RequireAdmin(opts.Settings)
	h := newHandler(opts)

	r.POST("/auth/token", func(c *gin.Context) {
		middleware.IssueToken(c, opts.Settings)
	})
	r.POST("/auth/register", h.register)
	r.POST("/auth/login", h.login)
	r.POST("/admin/auth/login", func(c *gin.Context) {
		middleware.IssueAdminLogin(c, opts.Settings)
	})
	setupUserRoutes(r, protected, h)
	setupCatalogRoutes(r, protected, requireAdmin, h)

	r.POST("/inventory", requireAdmin, func(c *gin.Context) {
		var body struct {
			ProductID string `json:"productID"`
			Quantity  int32  `json:"quantity"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := opts.Clients.Inventory.SetStock(c.Request.Context(), &pb.SetStockRequest{
			ProductId: body.ProductID, Quantity: body.Quantity,
		})
		respondPB(c, resp, err)
	})
	r.GET("/inventory/:productID", func(c *gin.Context) {
		resp, err := opts.Clients.Inventory.GetStock(c.Request.Context(), &pb.GetStockRequest{ProductId: c.Param("productID")})
		respondPB(c, resp, err)
	})

	protected.GET("/cart", h.getCart)
	protected.POST("/cart/items", h.addCartItem)
	protected.PUT("/cart/items/:productID", h.updateCartItem)
	protected.DELETE("/cart/items/:productID", h.removeCartItem)
	protected.DELETE("/cart", h.clearCart)

	protected.POST("/orders", h.createOrder)
	protected.GET("/orders", h.listOrders)
	protected.GET("/orders/:orderID", h.getOrder)
	protected.GET("/me/overview", h.meOverview)

	protected.POST("/orders/:orderID/ratings", func(c *gin.Context) {
		userID := middleware.UserIDFromContext(c)
		var body struct {
			ProductID string `json:"productID"`
			Stars     int32  `json:"stars"`
			Content   string `json:"content"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := opts.Clients.Rating.CreateRating(c.Request.Context(), &pb.CreateRatingRequest{
			OrderId:   c.Param("orderID"),
			ProductId: body.ProductID,
			UserId:    userID,
			Stars:     body.Stars,
			Content:   body.Content,
		})
		respondPB(c, resp, err)
	})

	protected.POST("/ratings/:ratingID/replies", func(c *gin.Context) {
		userID := middleware.UserIDFromContext(c)
		var body struct {
			ParentReplyID string `json:"parentReplyID"`
			Content       string `json:"content"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := opts.Clients.Rating.CreateRatingReply(c.Request.Context(), &pb.CreateRatingReplyRequest{
			RatingId:      c.Param("ratingID"),
			ParentReplyId: body.ParentReplyID,
			UserId:        userID,
			Content:       body.Content,
		})
		respondPB(c, resp, err)
	})

	r.GET("/ratings/:ratingID/replies", func(c *gin.Context) {
		resp, err := opts.Clients.Rating.ListRatingReplies(c.Request.Context(), &pb.ListRatingRepliesQuery{
			RatingId: c.Param("ratingID"),
		})
		respondPB(c, resp, err)
	})

	protected.POST("/payments/:orderID/pay", h.payOrder)
	protected.GET("/payments/:paymentID", h.getPayment)

	admin := r.Group("/admin", requireAdmin)
	setupAdminAnalyticsRoutes(admin, h)
	setupFlashSaleRoutes(r, protected, admin, h)
	admin.POST("/publish-product", h.publishProduct)

	return r
}
