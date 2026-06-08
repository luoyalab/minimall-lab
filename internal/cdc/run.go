package cdc

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"minimall-lab/internal/analytics"
	"minimall-lab/internal/kit"
)

// Run wires dependencies and starts cdc-sync-service.
func Run(app *kit.App) error {
	if app.Config.CDC.SourceDSN == "" || app.Config.CDC.Addr == "" {
		return fmt.Errorf("cdc config missing: sourceDSN=%q addr=%q", app.Config.CDC.SourceDSN, app.Config.CDC.Addr)
	}

	source, err := sql.Open("mysql", app.Config.CDC.SourceDSN)
	if err != nil {
		return fmt.Errorf("cdc source db: %w", err)
	}
	defer source.Close()

	repo := analytics.NewMySQLRepository(app.DB)
	metrics := NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	stream := app.Config.CDC.StreamName
	if stream == "" {
		stream = "order_payment_sync"
	}
	checkpoint := NewCheckpointStore(app.DB, stream)
	syncer := NewSyncer(app.Config.CDC, source, repo, checkpoint, metrics, app.Logger)

	go func() {
		for app.Context().Err() == nil {
			if err := syncer.Run(app.Context()); err != nil && app.Context().Err() == nil {
				app.Logger.Error("cdc syncer stopped", "error", err)
				time.Sleep(5 * time.Second)
				continue
			}
			return
		}
	}()

	app.Logger.Info("cdc-sync-service listening", "addr", app.Config.HTTP.Addr, "stream", stream)
	return app.ListenHTTP(app.HealthMux())
}
