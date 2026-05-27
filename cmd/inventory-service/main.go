package main

import (
	"log/slog"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
	"minimall-lab/internal/inventory"
	"minimall-lab/internal/kit"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/inventory-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.InventoryDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "inventory_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	repo := inventory.NewMySQLRepository(app.DB)
	if app.Redis != nil {
		repo = inventory.NewRedisLockRepository(repo, app.Redis)
	}
	metrics := inventory.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := inventory.NewService(repo, metrics)

	if err := app.Serve(func(s *grpc.Server) {
		pb.RegisterInventoryServiceServer(s, inventory.NewGRPCServer(svc))
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
