package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequireAdminKey(settings SettingsProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg := settings.Snapshot()
		if cfg.AdminAPIKey == "" {
			c.Next()
			return
		}
		if c.GetHeader("X-Admin-Key") != cfg.AdminAPIKey {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin key required"})
			return
		}
		c.Next()
	}
}
