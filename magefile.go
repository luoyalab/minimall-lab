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
	"api-gateway",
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
	return run("go", "test", "./...")
}

func Tidy() error {
	return run("go", "mod", "tidy")
}

func Up() error {
	return run("docker", "compose", "up", "--build", "--remove-orphans")
}

func Down() error {
	return run("docker", "compose", "down", "-v", "--remove-orphans")
}

func Logs() error {
	return run("docker", "compose", "logs", "-f")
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

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}
