package main

import (
	"context"
	"log/slog"

	"minimall-lab/internal/gateway"
	"minimall-lab/internal/kit"
)

func main() {
	cfg, err := kit.LoadConfig("configs/api-gateway.yml")
	if err != nil {
		slog.Error("load config", "error", err)
		return
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	discovery, err := kit.NewEtcdDiscovery(cfg.Etcd)
	if err != nil {
		logger.Error("connect etcd", "error", err)
		return
	}
	defer discovery.Close()
	client := kit.NewGRPCClient(discovery)
	_ = discovery.Register(context.Background(), cfg.Service.Name, cfg.HTTP.PublicURL)

	r := gateway.SetupRouter(client, metrics)
	logger.Info("api gateway listening", "addr", cfg.HTTP.Addr)
	if err := r.Run(cfg.HTTP.Addr); err != nil {
		logger.Error("api gateway stopped", "error", err)
	}
}
