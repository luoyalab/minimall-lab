//go:build e2e

package e2e_test

import (
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Layer 4 (E2E): hits a running gateway (BASE_URL). Run via:
//
//	BASE_URL=http://localhost:18000 go test -tags=e2e -count=1 ./test/e2e/...
func TestGatewaySmoke_HealthAndStorefront(t *testing.T) {
	base := os.Getenv("BASE_URL")
	if base == "" {
		base = "http://localhost:18000"
	}
	client := &http.Client{Timeout: 20 * time.Second}

	for _, path := range []string{"/healthz", "/readyz", "/storefront/home"} {
		t.Run(path, func(t *testing.T) {
			resp, err := client.Get(base + path)
			require.NoError(t, err)
			defer resp.Body.Close()
			assert.Equal(t, http.StatusOK, resp.StatusCode, path)
		})
	}
}
