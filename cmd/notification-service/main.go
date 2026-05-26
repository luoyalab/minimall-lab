package main

import (
	"log/slog"

	"minimall-lab/internal/events"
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

	_, sub, err := events.Messaging(app.NATS, app.Config.NATS)
	if err != nil {
		slog.Error("notification event subscriber", "error", err)
		return
	}

	notifyMetrics := notification.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	if err := notification.NewService(sub, notifyMetrics, app.Logger).Start(); err != nil {
		app.Logger.Error("subscribe nats", "error", err)
		return
	}

	if err := app.Serve(nil); err != nil {
		slog.Error("serve", "error", err)
	}
}
