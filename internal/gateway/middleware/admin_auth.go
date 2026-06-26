package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const adminRole = "admin"

const adminUsernameKey = "adminUsername"

// AdminClaims is separate from user Claims so admin tokens cannot access user routes by mistake.
type AdminClaims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func IssueAdminLogin(c *gin.Context, settings SettingsProvider) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Username == "" || body.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and password are required"})
		return
	}
	cfg := settings.Snapshot()
	if cfg.AdminUsername == "" || cfg.AdminPassword == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "admin account login is not configured"})
		return
	}
	if body.Username != cfg.AdminUsername || body.Password != cfg.AdminPassword {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid admin credentials"})
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, AdminClaims{
		Username: body.Username,
		Role:     adminRole,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   body.Username,
		},
	})
	signed, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": signed, "username": body.Username})
}

// RequireAdmin accepts X-Admin-Key (legacy) or Bearer admin JWT from POST /admin/auth/login.
func RequireAdmin(settings SettingsProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg := settings.Snapshot()
		if cfg.AdminAPIKey != "" && c.GetHeader("X-Admin-Key") == cfg.AdminAPIKey {
			c.Next()
			return
		}
		auth := c.GetHeader("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			raw := strings.TrimPrefix(auth, "Bearer ")
			claims := &AdminClaims{}
			_, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
				if t.Method != jwt.SigningMethodHS256 {
					return nil, fmt.Errorf("unexpected signing method: %s", t.Header["alg"])
				}
				return []byte(cfg.JWTSecret), nil
			})
			if err == nil && claims.Role == adminRole && claims.Username != "" {
				c.Set(adminUsernameKey, claims.Username)
				c.Next()
				return
			}
		}
		if cfg.AdminAPIKey == "" && cfg.AdminUsername == "" && cfg.AllowInsecureAdmin {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin authorization required"})
	}
}

func AdminUsernameFromContext(c *gin.Context) string {
	v, _ := c.Get(adminUsernameKey)
	s, _ := v.(string)
	return s
}
