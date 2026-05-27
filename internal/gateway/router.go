package gateway

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"minimall-lab/internal/gateway/middleware"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
	pb "minimall-protocol/gen/go/pb"
)

const gatewayRequestTimeout = 5 * time.Second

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

	r.POST("/auth/token", func(c *gin.Context) {
		middleware.IssueToken(c, opts.Settings)
	})

	protected := r.Group("/", middleware.RequireJWT(opts.Settings))

	r.POST("/users", func(c *gin.Context) {
		var body struct {
			UserID   string `json:"userID"`
			Nickname string `json:"nickname"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := opts.Clients.User.CreateUser(c.Request.Context(), &pb.CreateUserRequest{
			UserId: body.UserID, Nickname: body.Nickname,
		})
		respondPB(c, resp, err)
	})
	r.GET("/users/:userID", func(c *gin.Context) {
		resp, err := opts.Clients.User.GetUser(c.Request.Context(), &pb.GetUserRequest{UserId: c.Param("userID")})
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
		resp, err := opts.Clients.Product.CreateProduct(c.Request.Context(), &pb.CreateProductRequest{
			ProductId: body.ProductID, Name: body.Name, Price: body.Price,
		})
		respondPB(c, resp, err)
	})
	r.GET("/products", func(c *gin.Context) {
		resp, err := opts.Clients.Product.ListProducts(c.Request.Context(), &pb.Empty{})
		respondPB(c, resp, err)
	})
	r.GET("/products/:productID", func(c *gin.Context) {
		resp, err := opts.Clients.Product.GetProduct(c.Request.Context(), &pb.GetProductRequest{ProductId: c.Param("productID")})
		respondPB(c, resp, err)
	})
	r.GET("/products/:productID/ratings", func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
		resp, err := opts.Clients.Rating.ListProductRatings(c.Request.Context(), &pb.ListProductRatingsQuery{
			ProductId: c.Param("productID"),
			Page:      int32(page),
			PageSize:  int32(pageSize),
		})
		respondPB(c, resp, err)
	})
	protected.POST("/products/:productID/image/upload-url", func(c *gin.Context) {
		resp, err := opts.Clients.Product.GetImageUploadURL(c.Request.Context(), &pb.GetProductRequest{ProductId: c.Param("productID")})
		respondPB(c, resp, err)
	})
	protected.POST("/products/:productID/image/confirm", func(c *gin.Context) {
		var body struct {
			ObjectKey string `json:"objectKey"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := opts.Clients.Product.ConfirmProductImage(c.Request.Context(), &pb.ConfirmProductImageRequest{
			ProductId: c.Param("productID"), ObjectKey: body.ObjectKey,
		})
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
		resp, err := opts.Clients.Product.SetStock(c.Request.Context(), &pb.SetStockRequest{
			ProductId: body.ProductID, Quantity: body.Quantity,
		})
		respondPB(c, resp, err)
	})
	r.GET("/inventory/:productID", func(c *gin.Context) {
		resp, err := opts.Clients.Product.GetStock(c.Request.Context(), &pb.GetStockRequest{ProductId: c.Param("productID")})
		respondPB(c, resp, err)
	})

	protected.POST("/orders", func(c *gin.Context) {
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
		if uid := middleware.UserIDFromContext(c); uid != "" && body.UserID != "" && uid != body.UserID {
			c.JSON(http.StatusForbidden, gin.H{"error": "token user mismatch"})
			return
		}
		if body.UserID == "" {
			body.UserID = middleware.UserIDFromContext(c)
		}
		req := &pb.CreateOrderRequest{UserId: body.UserID}
		for _, item := range body.Items {
			req.Items = append(req.Items, &pb.OrderItem{ProductId: item.ProductID, Quantity: item.Quantity})
		}
		resp, err := opts.Clients.Order.CreateOrder(c.Request.Context(), req)
		respondPB(c, resp, err)
	})
	protected.GET("/orders/:orderID", func(c *gin.Context) {
		resp, err := opts.Clients.Order.GetOrder(c.Request.Context(), &pb.GetOrderRequest{OrderId: c.Param("orderID")})
		respondPB(c, resp, err)
	})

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

	protected.POST("/payments/:orderID/pay", func(c *gin.Context) {
		resp, err := opts.Clients.Payment.PayOrder(c.Request.Context(), &pb.PayOrderRequest{OrderId: c.Param("orderID")})
		respondPB(c, resp, err)
	})
	protected.GET("/payments/:paymentID", func(c *gin.Context) {
		resp, err := opts.Clients.Payment.GetPayment(c.Request.Context(), &pb.GetPaymentRequest{PaymentId: c.Param("paymentID")})
		respondPB(c, resp, err)
	})

	admin := r.Group("/admin", middleware.RequireAdminKey(opts.Settings))
	admin.GET("/overview", func(c *gin.Context) {
		resp, err := opts.Clients.Analytics.Overview(c.Request.Context(), &pb.Empty{})
		respondPB(c, resp, err)
	})
	admin.GET("/orders", func(c *gin.Context) {
		q := &pb.OrderQuery{
			UserId:    c.Query("userID"),
			Status:    c.Query("status"),
			SortBy:    c.DefaultQuery("sortBy", "created_at"),
			SortOrder: c.DefaultQuery("sortOrder", "desc"),
		}
		if v := c.Query("createdFrom"); v != "" {
			if ts, err := parseUnixQuery(v); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			} else {
				q.CreatedFromUnix = ts
			}
		}
		if v := c.Query("createdTo"); v != "" {
			if ts, err := parseUnixQuery(v); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			} else {
				q.CreatedToUnix = ts
			}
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
		resp, err := opts.Clients.Analytics.ListOrders(c.Request.Context(), q)
		respondPB(c, resp, err)
	})
	admin.GET("/stats/daily", func(c *gin.Context) {
		resp, err := opts.Clients.Analytics.DailyStats(c.Request.Context(), &pb.DailyStatsQuery{
			FromDate: c.Query("from"),
			ToDate:   c.Query("to"),
		})
		respondPB(c, resp, err)
	})
	admin.GET("/products/sales", func(c *gin.Context) {
		var limit int32
		if v := c.Query("limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				limit = int32(n)
			}
		}
		resp, err := opts.Clients.Analytics.ProductSales(c.Request.Context(), &pb.ProductSalesQuery{Limit: limit})
		respondPB(c, resp, err)
	})
	admin.GET("/cdc/status", func(c *gin.Context) {
		resp, err := opts.Clients.Analytics.CDCStatus(c.Request.Context(), &pb.Empty{})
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
	case c == errors.ErrBadRequest:
		return http.StatusBadRequest
	case c == errors.ErrNotFound:
		return http.StatusNotFound
	case c == errors.ErrConflict:
		return http.StatusConflict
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

func parseUnixQuery(v string) (int64, error) {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid unix timestamp: %s", v)
	}
	return n, nil
}
