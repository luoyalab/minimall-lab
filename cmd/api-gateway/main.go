package main

import (
	"context"
	"log/slog"

	"minimall-lab/internal/gateway"
	"minimall-lab/internal/kit"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath: "configs/api-gateway.yml",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	if err := app.Register(); err != nil {
		app.Logger.Warn("register gateway", "error", err)
	}

	settings := gateway.NewRuntimeSettings(app.Config.Gateway)
	gateway.WatchGatewayConfig(app.Context(), app.Discovery, app.Config.Gateway.EtcdConfigKey, settings)

	clients, err := gateway.NewClients(app.Context(), app.RPC)
	if err != nil {
		slog.Error("grpc clients", "error", err)
		return
	}

	gwMetrics := gateway.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	r := gateway.SetupRouter(gateway.RouterOptions{
		Clients:        clients,
		Platform:       app.Metrics,
		GatewayMetrics: gwMetrics,
		Settings:       settings,
		Redis:          app.Redis,
		Ready:          app.ReadinessStatus,
		ServiceName:    app.Config.Service.Name,
		TracingEnabled: app.Config.Observability.TracingEnabled,
	})
	app.Logger.Info("api gateway listening", "addr", app.Config.HTTP.Addr)
	if err := kit.ServeHTTP(app.Context(), app.Config.Service.Name, app.Config.HTTP.Addr, nil, r); err != nil {
		if err == context.Canceled {
			return
		}
		app.Logger.Error("api gateway stopped", "error", err)
	}
}
