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
