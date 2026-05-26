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

	clients, err := gateway.NewClients(app.Context(), app.RPC)
	if err != nil {
		slog.Error("grpc clients", "error", err)
		return
	}

	r := gateway.SetupRouter(clients, app.Metrics, app.ReadinessStatus)
	app.Logger.Info("api gateway listening", "addr", app.Config.HTTP.Addr)
	if err := kit.ServeHTTP(app.Context(), app.Config.Service.Name, app.Config.HTTP.Addr, nil, r); err != nil {
		if err == context.Canceled {
			return
		}
		app.Logger.Error("api gateway stopped", "error", err)
	}
}
