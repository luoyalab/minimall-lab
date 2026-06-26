package kit_test

import (
	"os"
	"path/filepath"
	"testing"

	"minimall-lab/internal/kit"
)

func TestLoadConfigObservabilityFromEnv(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "svc.yml")
	if err := os.WriteFile(cfgPath, []byte(`service:
  name: test-service
http:
  addr: ":8080"
`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("MINIMALL_OBSERVABILITY_TRACINGENABLED", "true")
	t.Setenv("MINIMALL_OBSERVABILITY_OTLPENDPOINT", "jaeger:4317")
	t.Setenv("MINIMALL_OBSERVABILITY_TRACINGINSECURE", "true")

	cfg, err := kit.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Observability.TracingEnabled {
		t.Fatal("expected tracing enabled from env")
	}
	if cfg.Observability.OTLPEndpoint != "jaeger:4317" {
		t.Fatalf("otlp endpoint = %q", cfg.Observability.OTLPEndpoint)
	}
	if !cfg.Observability.TracingInsecure {
		t.Fatal("expected tracing insecure from env")
	}
}

func TestLoadConfigRejectsDefaultGatewaySecretsInStrictRuntime(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "gateway.yml")
	if err := os.WriteFile(cfgPath, []byte(`service:
  name: api-gateway
gateway:
  jwtEnabled: true
  jwtSecret: "minimall-dev-jwt-secret-change-me"
  adminAPIKey: "minimall-admin-key"
  adminUsername: "admin"
  adminPassword: "minimall-admin"
`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("MINIMALL_ENV", "production")
	if _, err := kit.LoadConfig(cfgPath); err == nil {
		t.Fatal("expected strict runtime to reject development gateway credentials")
	}
}

func TestLoadConfigAcceptsStrongGatewayCredentialsFromEnvInStrictRuntime(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "gateway.yml")
	if err := os.WriteFile(cfgPath, []byte(`service:
  name: api-gateway
gateway:
  jwtEnabled: true
  jwtSecret: "minimall-dev-jwt-secret-change-me"
  adminAPIKey: "minimall-admin-key"
  adminUsername: "admin"
  adminPassword: "minimall-admin"
`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("MINIMALL_ENV", "staging")
	t.Setenv("MINIMALL_GATEWAY_JWTSECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("MINIMALL_GATEWAY_ADMINAPIKEY", "staging-admin-key")
	t.Setenv("MINIMALL_GATEWAY_ADMINPASSWORD", "staging-admin-password")

	cfg, err := kit.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Gateway.JWTSecret != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("jwt secret was not overridden from env")
	}
}
