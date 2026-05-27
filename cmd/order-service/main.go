package main

import (
	"log/slog"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
	"minimall-lab/internal/events"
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

	orderMetrics := order.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	pub, sub, err := events.Messaging(app.NATS, app.Config.NATS)
	if err != nil {
		slog.Error("order messaging", "error", err)
		return
	}

	if app.Config.Outbox.Enabled && app.DB != nil && app.NATS != nil {
		kit.StartOutboxPublisher(app.Context(), app.DB, pub, app.Logger, app.Metrics, orderMetrics.RecordOutboxPublished)
	}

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
	flashSales, err := client.NewFlashSale(app.RPC)
	if err != nil {
		slog.Error("flash sale client", "error", err)
		return
	}

	svc := order.NewService(order.NewMySQLRepository(app.DB), users, products, inventory, payments, flashSales, orderMetrics)
	if err := order.NewConsumer(sub, svc, app.Logger).Start(); err != nil {
		slog.Error("order event consumer", "error", err)
		return
	}
	go order.StartPaymentTimeoutCompensator(app.Context(), svc, app.Logger)
	if err := app.Serve(func(s *grpc.Server) {
		pb.RegisterOrderServiceServer(s, order.NewGRPCServer(svc))
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
