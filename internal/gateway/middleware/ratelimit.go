package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RateLimit(rdb *redis.Client, settings SettingsProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		if rdb == nil {
			c.Next()
			return
		}
		cfg := settings.Snapshot()
		limit := cfg.RateLimitPerSecond
		if limit <= 0 {
			limit = 50
		}
		key := fmt.Sprintf("gateway:rl:%s:%d", c.ClientIP(), time.Now().Unix())
		count, err := rdb.Incr(c.Request.Context(), key).Result()
		if err != nil {
			c.Next()
			return
		}
		if count == 1 {
			_ = rdb.Expire(c.Request.Context(), key, 2*time.Second).Err()
		}
		if count > int64(limit) {
			if m := gatewayMetricsFrom(c); m != nil {
				m.RecordRateLimited()
			}
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}
