//go:build mage

package main

import (
	"fmt"
	"os"
	"os/exec"
)

var services = []string{
	"user-service",
	"product-service",
	"inventory-service",
	"order-service",
	"payment-service",
	"notification-service",
	"analytics-service",
	"rating-service",
	"flash-sale-service",
	"cdc-sync-service",
	"api-gateway",
	"db-migrator",
	"readmodel-rebuild",
}

func Build() error {
	if err := os.MkdirAll("bin", 0o755); err != nil {
		return err
	}
	for _, service := range services {
		if err := run("go", "build", "-o", "bin/"+service, "./cmd/"+service); err != nil {
			return err
		}
	}
	return nil
}

func Test() error {
	return run("sh", "scripts/test_unit.sh")
}

func TestCover() error {
	if err := run("go", "test", "./...", "-coverprofile=coverage.out", "-covermode=atomic"); err != nil {
		return err
	}
	return run("go", "tool", "cover", "-func=coverage.out")
}

func TestIntegration() error {
	return run("sh", "scripts/test_integration.sh")
}

func Tidy() error {
	return run("go", "mod", "tidy")
}

// Up starts the stack; rebuilds the shared Go image if new service binaries are missing.
func Up() error {
	if err := ensureGoServicesImage(); err != nil {
		return err
	}
	return compose("up", "--remove-orphans", "-d")
}

func ensureGoServicesImage() error {
	image := envDefault("MINIMALL_GO_IMAGE", "minimall/go-services") + ":" + envDefault("MINIMALL_IMAGE_TAG", "dev")
	for _, svc := range services {
		cmd := exec.Command("docker", "run", "--rm", "--entrypoint", "test", image, "-f", "/app/bin/"+svc)
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "image %s missing /app/bin/%s — rebuilding…\n", image, svc)
			return compose("build")
		}
	}
	return nil
}

// Rebuild compiles the shared Go image and recreates containers; prunes dangling images afterward.
func Rebuild() error {
	if err := compose("build"); err != nil {
		return err
	}
	if err := run("docker", "image", "prune", "-f"); err != nil {
		return err
	}
	return compose("up", "--remove-orphans", "--force-recreate")
}

// Prune frees Docker build cache and unused images (run if disk is full after past rebuilds).
func Prune() error {
	if err := run("docker", "builder", "prune", "-f"); err != nil {
		return err
	}
	return run("docker", "image", "prune", "-f")
}

func Down() error {
	return compose("down", "--remove-orphans")
}

// DownVolumes stops the stack and deletes compose volumes (MySQL tmpfs data, MinIO, etc.).
func DownVolumes() error {
	return compose("down", "-v", "--remove-orphans")
}

func Logs() error {
	return compose("logs", "-f")
}

func Proto() {
	files := []string{
		"protocol/proto/common/common.proto",
		"protocol/proto/events/events.proto",
		"protocol/proto/user/user.proto",
		"protocol/proto/product/product.proto",
		"protocol/proto/inventory/inventory.proto",
		"protocol/proto/payment/payment.proto",
		"protocol/proto/order/order.proto",
		"protocol/proto/analytics/analytics.proto",
		"protocol/proto/rating/rating.proto",
		"protocol/proto/flashsale/flashsale.proto",
	}
	args := []string{
		"-I", "protocol/proto",
		"--go_out=protocol",
		"--go_opt=module=minimall-protocol",
		"--go-grpc_out=protocol",
		"--go-grpc_opt=module=minimall-protocol",
	}
	args = append(args, files...)
	if err := run("protoc", args...); err != nil {
		panic(err)
	}
}

func Migrations() {
	fmt.Println("Migrations are stored under migrations/<db>/001_init.sql and are mirrored by service bootstrap schema initialization.")
}

func ContractCheck() error {
	return run("python3", "scripts/contract_check.py")
}

func ContractSmoke() error {
	return run("sh", "scripts/contract_smoke.sh")
}

func LoadLogin() error {
	return runK6("scripts/load/login.js")
}

func LoadFlashsale() error {
	return runK6("scripts/load/flashsale.js")
}

func LoadOrder() error {
	return runK6("scripts/load/order.js")
}

func LoadMixed() error {
	return runK6("scripts/load/mixed.js")
}

func LoadSoak() error {
	return runK6("scripts/load/soak.js")
}

func runK6(script string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	return run("docker", "run", "--rm", "--network", "host",
		"-v", cwd+"/scripts/load:/scripts",
		"-e", "BASE_URL="+envDefault("BASE_URL", "http://localhost:18000"),
		"-e", "ADMIN_KEY="+envDefault("ADMIN_KEY", "minimall-admin-key"),
		"grafana/k6:0.57.0", "run", "/scripts/"+trimLoadPrefix(script))
}

func trimLoadPrefix(script string) string {
	const prefix = "scripts/load/"
	if len(script) >= len(prefix) && script[:len(prefix)] == prefix {
		return script[len(prefix):]
	}
	return script
}

func envDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func compose(args ...string) error {
	cmd := exec.Command("docker", append([]string{"compose"}, args...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Env = append(os.Environ(),
		"DOCKER_BUILDKIT=1",
		"COMPOSE_DOCKER_CLI_BUILD=1",
	)
	return cmd.Run()
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}
