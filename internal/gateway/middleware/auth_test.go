package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"minimall-lab/internal/kit"
)

type staticSettings struct {
	cfg kit.GatewayConfig
}

func (s staticSettings) Snapshot() kit.GatewayConfig { return s.cfg }

func TestRequireJWT_RejectsMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	settings := staticSettings{cfg: kit.GatewayConfig{JWTEnabled: true, JWTSecret: "secret"}}
	r.GET("/x", RequireJWT(settings), func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestRequireJWT_AcceptsValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	settings := staticSettings{cfg: kit.GatewayConfig{JWTEnabled: true, JWTSecret: "secret"}}
	var gotUID string
	r.GET("/x", RequireJWT(settings), func(c *gin.Context) {
		gotUID = UserIDFromContext(c)
		c.Status(http.StatusOK)
	})

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		UserID: "usr_42",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	signed, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if gotUID != "usr_42" {
		t.Fatalf("expected usr_42, got %q", gotUID)
	}
}

func TestIssueTokenEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	settings := staticSettings{cfg: kit.GatewayConfig{JWTEnabled: true, JWTSecret: "secret"}}
	r.POST("/auth/token", func(c *gin.Context) { IssueToken(c, settings) })

	req := httptest.NewRequest(http.MethodPost, "/auth/token", bytes.NewBufferString(`{"userID":"u99"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestRequireAdminRejectsWhenAdminAuthMissingByDefault(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	settings := staticSettings{cfg: kit.GatewayConfig{JWTSecret: "secret"}}
	r.GET("/admin/x", RequireAdmin(settings), func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/admin/x", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestRequireAdminAllowsExplicitInsecureAdminMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	settings := staticSettings{cfg: kit.GatewayConfig{JWTSecret: "secret", AllowInsecureAdmin: true}}
	r.GET("/admin/x", RequireAdmin(settings), func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/admin/x", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestRequireJWTRejectsUnexpectedSigningMethod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	settings := staticSettings{cfg: kit.GatewayConfig{JWTEnabled: true, JWTSecret: "secret"}}
	r.GET("/x", RequireJWT(settings), func(c *gin.Context) { c.Status(http.StatusOK) })

	token := jwt.NewWithClaims(jwt.SigningMethodHS384, &Claims{
		UserID: "usr_42",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	signed, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}
