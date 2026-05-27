package main

import (
	"log/slog"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
	"minimall-lab/internal/flashsale"
	"minimall-lab/internal/kit"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/flash-sale-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.FlashSaleDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "flash_sale_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	repo := flashsale.NewMySQLRepository(app.DB)
	cache := flashsale.NewStockCache(app.Redis)
	metrics := flashsale.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := flashsale.NewService(repo, cache, metrics)

	if err := app.Serve(func(s *grpc.Server) {
		pb.RegisterFlashSaleServiceServer(s, flashsale.NewGRPCServer(svc))
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
