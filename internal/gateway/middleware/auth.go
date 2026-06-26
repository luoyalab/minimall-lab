package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"minimall-lab/internal/kit"
)

const userIDKey = "userID"

type Claims struct {
	UserID string `json:"userID"`
	jwt.RegisteredClaims
}

type SettingsProvider interface {
	Snapshot() kit.GatewayConfig
}

func IssueToken(c *gin.Context, settings SettingsProvider) {
	var body struct {
		UserID string `json:"userID"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userID is required"})
		return
	}
	writeUserToken(c, settings, body.UserID, "", "")
}

func IssueTokenForUserID(c *gin.Context, settings SettingsProvider, userID string) {
	writeUserToken(c, settings, userID, "", "")
}

func IssueAuthResponse(c *gin.Context, settings SettingsProvider, userID, username, nickname string) {
	writeUserToken(c, settings, userID, username, nickname)
}

func writeUserToken(c *gin.Context, settings SettingsProvider, userID, username, nickname string) {
	signed, err := signUserJWT(settings, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	out := gin.H{"token": signed, "userID": userID}
	if username != "" {
		out["username"] = username
	}
	if nickname != "" {
		out["nickname"] = nickname
	}
	c.JSON(http.StatusOK, out)
}

func signUserJWT(settings SettingsProvider, userID string) (string, error) {
	cfg := settings.Snapshot()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userID,
		},
	})
	return token.SignedString([]byte(cfg.JWTSecret))
}

func RequireJWT(settings SettingsProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg := settings.Snapshot()
		if !cfg.JWTEnabled {
			c.Next()
			return
		}
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			if m := gatewayMetricsFrom(c); m != nil {
				m.RecordAuth("missing_token")
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}
		raw := strings.TrimPrefix(auth, "Bearer ")
		claims := &Claims{}
		_, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %s", t.Header["alg"])
			}
			return []byte(cfg.JWTSecret), nil
		})
		if err != nil {
			if m := gatewayMetricsFrom(c); m != nil {
				m.RecordAuth("invalid_token")
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		if m := gatewayMetricsFrom(c); m != nil {
			m.RecordAuth("success")
		}
		c.Set(userIDKey, claims.UserID)
		c.Next()
	}
}

func UserIDFromContext(c *gin.Context) string {
	v, _ := c.Get(userIDKey)
	s, _ := v.(string)
	return s
}
