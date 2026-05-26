//go:build mage

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	for _, service := range services {
		if err := run("go", "build", "./cmd/"+service); err != nil {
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
	return run("docker", "compose", "up", "--build")
}

func Down() error {
	return run("docker", "compose", "down", "-v")
}

func Logs() error {
	return run("docker", "compose", "logs", "-f")
}

func Proto() {
	_ = os.MkdirAll("internal/pb", 0o755)
	if err := run("protoc",
		"--go_out=.",
		"--go_opt=paths=source_relative",
		"--go-grpc_out=.",
		"--go-grpc_opt=paths=source_relative",
		"proto/minimall.proto",
	); err != nil {
		panic(err)
	}
	mustRename("proto/minimall.pb.go", "internal/pb/minimall.pb.go")
	mustRename("proto/minimall_grpc.pb.go", "internal/pb/minimall_grpc.pb.go")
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

func mustRename(from, to string) {
	_ = os.MkdirAll(filepath.Dir(to), 0o755)
	_ = os.Remove(to)
	if err := os.Rename(from, to); err != nil {
		panic(err)
	}
}
