package main

import (
	"log/slog"
	"net/http"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/notification"
)

func main() {
	cfg, err := kit.LoadConfig("configs/notification-service.yml")
	if err != nil {
		slog.Error("load config", "error", err)
		return
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	bus, err := kit.NewEventBus(cfg.NATS.URL)
	if err != nil {
		logger.Error("connect nats", "error", err)
		return
	}
	defer bus.Close()

	svc := notification.NewService(bus)
	if err := svc.Start(); err != nil {
		logger.Error("subscribe nats", "error", err)
		return
	}

	if err := kit.Serve(cfg.Service.Name, cfg.HTTP.Addr, metrics, http.NewServeMux()); err != nil {
		logger.Error("http server stopped", "error", err)
	}
}
