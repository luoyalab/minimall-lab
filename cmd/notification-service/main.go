package main

import (
	"log/slog"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/notification"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath: "configs/notification-service.yml",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	if err := notification.NewService(app.Bus, app.Logger).Start(); err != nil {
		app.Logger.Error("subscribe nats", "error", err)
		return
	}

	if err := app.Serve(nil); err != nil {
		slog.Error("serve", "error", err)
	}
}
