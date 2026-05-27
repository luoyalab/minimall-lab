package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"minimall-lab/internal/kit"
)

func testRouter() *httptest.Server {
	r := SetupRouter(RouterOptions{
		Clients:  &Clients{},
		Settings: NewRuntimeSettings(kit.GatewayConfig{JWTEnabled: true, JWTSecret: "test-secret", RateLimitPerSecond: 1000}),
	})
	return httptest.NewServer(r)
}

func TestIssueTokenEndpoint(t *testing.T) {
	ts := testRouter()
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/auth/token", "application/json", bytes.NewBufferString(`{"userID":"u1"}`))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if out["token"] == "" {
		t.Fatal("expected token in response")
	}
}

func TestProtectedOrdersRequiresJWT(t *testing.T) {
	ts := testRouter()
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/orders", bytes.NewBufferString(`{"userID":"u1","items":[]}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}
