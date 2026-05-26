package main

import (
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

	r := gateway.SetupRouter(app.Client, app.Metrics)
	app.Logger.Info("api gateway listening", "addr", app.Config.HTTP.Addr)
	if err := r.Run(app.Config.HTTP.Addr); err != nil {
		app.Logger.Error("api gateway stopped", "error", err)
	}
}
