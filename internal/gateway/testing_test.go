package gateway

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"minimall-lab/internal/gateway/middleware"
	"minimall-lab/internal/kit"
)

func testGatewayConfig() kit.GatewayConfig {
	return kit.GatewayConfig{
		JWTEnabled:         true,
		JWTSecret:          "test-secret",
		RateLimitPerSecond: 1000,
		AdminAPIKey:        "test-admin-key",
		AdminUsername:      "admin",
		AdminPassword:      "admin-pass",
	}
}

func testRouterWithClients(clients *Clients) *httptest.Server {
	r := SetupRouter(RouterOptions{
		Clients:  clients,
		Settings: NewRuntimeSettings(testGatewayConfig()),
	})
	return httptest.NewServer(r)
}

func bearerToken(t *testing.T, userID string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &middleware.Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userID,
		},
	})
	signed, err := token.SignedString([]byte(testGatewayConfig().JWTSecret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return "Bearer " + signed
}

func adminBearer(t *testing.T, baseURL string) string {
	t.Helper()
	code, out := doJSON(t, http.MethodPost, baseURL+"/admin/auth/login", "", `{"username":"admin","password":"admin-pass"}`)
	if code != http.StatusOK {
		t.Fatalf("admin login: status %d", code)
	}
	token, _ := out["token"].(string)
	if token == "" {
		t.Fatal("admin login: empty token")
	}
	return "Bearer " + token
}

func doJSONAdminKey(t *testing.T, method, url, body string) (int, map[string]any) {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = bytes.NewBufferString(body)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-Admin-Key", testGatewayConfig().AdminAPIKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil && resp.StatusCode != http.StatusNoContent {
		if resp.ContentLength != 0 {
			t.Fatalf("decode %d body: %v", resp.StatusCode, err)
		}
	}
	return resp.StatusCode, out
}

func doJSON(t *testing.T, method, url, auth, body string) (int, map[string]any) {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = bytes.NewBufferString(body)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil && resp.StatusCode != http.StatusNoContent {
		// empty body is ok for some endpoints
		if resp.ContentLength != 0 {
			t.Fatalf("decode %d body: %v", resp.StatusCode, err)
		}
	}
	return resp.StatusCode, out
}
