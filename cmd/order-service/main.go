package main

import (
	"context"
	"log/slog"
	"net/http"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/order"
)

func main() {
	cfg, err := kit.LoadConfig("configs/order-service.yml")
	if err != nil {
		slog.Error("load config", "error", err)
		return
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)

	db, err := kit.OpenMySQL(cfg.MySQL.OrderDSN)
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

	grpcClient := kit.NewGRPCClient(discovery)
	bus, err := kit.NewEventBus(cfg.NATS.URL)
	if err != nil {
		logger.Error("connect nats", "error", err)
		return
	}
	defer bus.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	kit.StartOutboxPublisher(ctx, db, bus, logger, metrics)

	if err := discovery.Register(ctx, cfg.Service.Name, cfg.GRPC.PublicURL); err != nil {
		logger.Error("register service", "error", err)
		return
	}

	repo := order.NewMySQLRepository(db)
	svc := order.NewService(
		repo,
		order.NewUserClient(grpcClient),
		order.NewProductClient(grpcClient),
		order.NewInventoryClient(grpcClient),
		order.NewPaymentClient(grpcClient),
		bus,
	)
	handler := order.NewHandler(svc)

	go func() {
		if err := kit.Serve(cfg.Service.Name, cfg.HTTP.Addr, metrics, http.NewServeMux()); err != nil {
			logger.Error("http server stopped", "error", err)
			cancel()
		}
	}()

	err = kit.ServeGRPC(ctx, cfg.Service.Name, cfg.GRPC.Addr, func(server *grpc.Server) {
		kit.RegisterStructService(server, "order-service", map[string]kit.StructHandler{
			"CreateOrder": handler.CreateOrder,
			"GetOrder":    handler.GetOrder,
		})
	})
	if err != nil {
		logger.Error("grpc server stopped", "error", err)
	}
}
