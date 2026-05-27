package main

import (
	"log/slog"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/product"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/product-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.ProductDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "product_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	repo := product.NewMySQLRepository(app.DB)
	if app.Redis != nil {
		repo = product.NewCachedRepository(repo, app.Redis)
	}
	productMetrics := product.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := product.NewService(repo, app.Assets, productMetrics)

	stockRepo := product.NewStockMySQLRepository(app.DB)
	if app.Redis != nil {
		stockRepo = product.NewRedisLockStockRepository(stockRepo, app.Redis)
	}
	stockSvc := product.NewStockService(stockRepo, productMetrics)

	if err := app.Serve(func(s *grpc.Server) {
		pb.RegisterProductServiceServer(s, product.NewGRPCServer(svc, stockSvc))
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
