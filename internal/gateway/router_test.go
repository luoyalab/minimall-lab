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
		Clients: &Clients{},
		Settings: NewRuntimeSettings(kit.GatewayConfig{
			JWTEnabled:         true,
			JWTSecret:          "test-secret",
			RateLimitPerSecond: 1000,
			AdminAPIKey:        "test-admin-key",
			AdminUsername:      "admin",
			AdminPassword:      "admin-pass",
		}),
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

func TestAdminLoginAndTokenAuth(t *testing.T) {
	ts := testRouter()
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/admin/auth/login", "application/json", bytes.NewBufferString(`{"username":"admin","password":"admin-pass"}`))
	if err != nil {
		t.Fatalf("login request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var login map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&login); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	token, _ := login["token"].(string)
	if token == "" {
		t.Fatal("expected admin token")
	}

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/admin/overview", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("overview request failed: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode == http.StatusForbidden {
		t.Fatalf("admin token should authorize overview, got 403")
	}
}

func TestCreateProductRequiresAdmin(t *testing.T) {
	ts := testRouter()
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/products", bytes.NewBufferString(`{"productID":"p1","name":"n","price":100}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 without admin auth, got %d", resp.StatusCode)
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
