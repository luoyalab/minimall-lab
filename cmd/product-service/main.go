package main

import (
	"context"
	"log/slog"
	"net/http"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/product"
)

func main() {
	cfg, err := kit.LoadConfig("configs/product-service.yml")
	if err != nil {
		slog.Error("load config", "error", err)
		return
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	db, err := kit.OpenMySQL(cfg.MySQL.ProductDSN)
	if err != nil {
		logger.Error("connect mysql", "error", err)
		return
	}
	defer db.Close()
	if err := kit.InitMySQLSchema(db); err != nil {
		logger.Error("init schema", "error", err)
		return
	}
	discovery, err := kit.NewEtcdDiscovery(cfg.Etcd)
	if err != nil {
		logger.Error("connect etcd", "error", err)
		return
	}
	defer discovery.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := discovery.Register(ctx, cfg.Service.Name, cfg.GRPC.PublicURL); err != nil {
		logger.Error("register service", "error", err)
		return
	}

	handler := product.NewHandler(product.NewService(product.NewMySQLRepository(db)))

	go func() {
		if err := kit.Serve(cfg.Service.Name, cfg.HTTP.Addr, metrics, http.NewServeMux()); err != nil {
			logger.Error("http server stopped", "error", err)
			cancel()
		}
	}()

	err = kit.ServeGRPC(ctx, cfg.Service.Name, cfg.GRPC.Addr, func(server *grpc.Server) {
		kit.RegisterStructService(server, "product-service", map[string]kit.StructHandler{
			"CreateProduct": handler.CreateProduct,
			"GetProduct":    handler.GetProduct,
			"ListProducts":  handler.ListProducts,
		})
	})
	if err != nil {
		logger.Error("grpc server stopped", "error", err)
	}
}
