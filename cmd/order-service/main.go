package main

import (
	"log/slog"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/order"
	"minimall-lab/internal/order/client"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/order-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.OrderDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "order_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	users, err := client.NewUser(app.RPC)
	if err != nil {
		slog.Error("user client", "error", err)
		return
	}
	products, err := client.NewProduct(app.RPC)
	if err != nil {
		slog.Error("product client", "error", err)
		return
	}
	inventory, err := client.NewInventory(app.RPC)
	if err != nil {
		slog.Error("inventory client", "error", err)
		return
	}
	payments, err := client.NewPayment(app.RPC)
	if err != nil {
		slog.Error("payment client", "error", err)
		return
	}

	svc := order.NewService(order.NewMySQLRepository(app.DB), users, products, inventory, payments)
	if err := app.Serve(func(s *grpc.Server) {
		pb.RegisterOrderServiceServer(s, order.NewGRPCServer(svc))
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
