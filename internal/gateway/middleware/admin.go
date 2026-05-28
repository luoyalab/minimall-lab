package middleware

import "github.com/gin-gonic/gin"

// RequireAdminKey is kept as an alias for backward compatibility in tests and callers.
func RequireAdminKey(settings SettingsProvider) gin.HandlerFunc {
	return RequireAdmin(settings)
}
