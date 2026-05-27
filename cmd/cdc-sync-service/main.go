package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"

	_ "github.com/go-sql-driver/mysql"

	"minimall-lab/internal/analytics"
	"minimall-lab/internal/cdc"
	"minimall-lab/internal/kit"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/cdc-sync-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.ReadDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "read_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	if app.Config.CDC.SourceDSN == "" || app.Config.CDC.Addr == "" {
		slog.Error("cdc config missing", "sourceDSN", app.Config.CDC.SourceDSN, "addr", app.Config.CDC.Addr)
		return
	}

	source, err := sql.Open("mysql", app.Config.CDC.SourceDSN)
	if err != nil {
		slog.Error("cdc source db", "error", err)
		return
	}
	defer source.Close()

	repo := analytics.NewMySQLRepository(app.DB)
	cdcMetrics := cdc.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	stream := app.Config.CDC.StreamName
	if stream == "" {
		stream = "order_payment_sync"
	}
	checkpoint := cdc.NewCheckpointStore(app.DB, stream)
	syncer := cdc.NewSyncer(app.Config.CDC, source, repo, checkpoint, cdcMetrics, app.Logger)

	go func() {
		if err := syncer.Run(app.Context()); err != nil && app.Context().Err() == nil {
			app.Logger.Error("cdc syncer stopped", "error", err)
		}
	}()

	mux := http.NewServeMux()
	kit.RegisterHealthHandlers(mux, app.Config.Service.Name, app.Metrics, nil)

	app.Logger.Info("cdc-sync-service listening", "addr", app.Config.HTTP.Addr, "stream", stream)
	if err := kit.ServeHTTP(app.Context(), app.Config.Service.Name, app.Config.HTTP.Addr, app.Metrics, mux); err != nil {
		if err != context.Canceled {
			app.Logger.Error("cdc http stopped", "error", err)
		}
	}
}
