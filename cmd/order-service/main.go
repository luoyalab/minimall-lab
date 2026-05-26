package main

import (
	"log/slog"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/order"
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

	repo := order.NewMySQLRepository(app.DB)
	svc := order.NewService(repo,
		order.NewUserClient(app.Client),
		order.NewProductClient(app.Client),
		order.NewInventoryClient(app.Client),
		order.NewPaymentClient(app.Client),
		app.Bus,
	)

	if err := app.Serve(func(s *grpc.Server) {
		h := order.NewHandler(svc)
		kit.RegisterMapService(s, kit.ServiceOrder, map[string]kit.StructHandler{
			"CreateOrder": h.CreateOrder,
			"GetOrder":    h.GetOrder,
		})
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
