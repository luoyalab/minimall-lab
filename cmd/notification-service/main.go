package main

import (
	"context"
	"log"
	"net/http"

	"minimall-lab/internal/kit"
)

func main() {
	cfg, err := kit.LoadConfig("configs/notification-service.yml")
	if err != nil {
		log.Fatal(err)
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	discovery, err := kit.NewEtcdDiscovery(cfg.Etcd)
	if err != nil {
		logger.Error("connect etcd", "error", err)
		return
	}
	defer discovery.Close()
	bus, err := kit.NewEventBus(cfg.NATS.URL)
	if err != nil {
		logger.Error("connect nats", "error", err)
		return
	}
	defer bus.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := discovery.Register(ctx, cfg.Service.Name, cfg.HTTP.PublicURL); err != nil {
		logger.Warn("register service", "error", err)
	}
	if _, err := bus.Subscribe("order.events", "notification-service", func(event kit.Event) {
		metrics.Inc("minimall_notifications_total")
		logger.Info("send notification", "event_type", event.Type, "payload", event.Payload)
	}); err != nil {
		logger.Error("subscribe nats", "error", err)
		return
	}
	if err := kit.Serve(cfg.Service.Name, cfg.HTTP.Addr, metrics, http.NewServeMux()); err != nil {
		logger.Error("http server stopped", "error", err)
	}
}
