package main

import (
	"log/slog"

	"google.golang.org/grpc"
	"minimall-lab/internal/analytics"
	"minimall-lab/internal/kit"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/analytics-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.ReadDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "read_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	svc := analytics.NewService(analytics.NewMySQLRepository(app.DB), app.Bus, app.Logger)
	if err := svc.Start(); err != nil {
		app.Logger.Error("subscribe nats", "error", err)
		return
	}

	if err := app.Serve(func(s *grpc.Server) {
		h := analytics.NewHandler(svc)
		kit.RegisterMapService(s, kit.ServiceAnalytics, map[string]kit.StructHandler{
			"Overview": h.Overview,
		})
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
