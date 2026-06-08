package kit

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
)

// ConfigOptions returns bootstrap options for services whose database migrations
// are handled by the standalone db-migrator job.
func ConfigOptions(configPath string) AppOptions {
	return AppOptions{ConfigPath: configPath}
}

// MySQLOptions returns bootstrap options: config file + this service's embedded migrations only.
func MySQLOptions(configPath string, migrationFS fs.FS) AppOptions {
	return AppOptions{
		ConfigPath:    configPath,
		MigrationFS:   migrationFS,
		MigrationPath: ".",
	}
}

// MySQLOptionsWithPath is like MySQLOptions but sets a sub-directory inside migrationFS (tests).
func MySQLOptionsWithPath(configPath string, migrationFS fs.FS, migrationPath string) AppOptions {
	opts := MySQLOptions(configPath, migrationFS)
	opts.MigrationPath = migrationPath
	return opts
}

// Run bootstraps the application, runs fn, and ensures cleanup.
func Run(opts AppOptions, fn func(*App) error) {
	app, err := Bootstrap(opts)
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()
	if err := fn(app); err != nil {
		slog.Error("serve", "error", err)
	}
}

// ListenHTTP serves handler until the process receives a shutdown signal.
func (a *App) ListenHTTP(handler http.Handler) error {
	a.Logger.Info("http server listening", "addr", a.Config.HTTP.Addr)
	err := ServeHTTP(a.Context(), a.Config.Service.Name, a.Config.HTTP.Addr, a.Metrics, handler)
	if err == context.Canceled {
		return nil
	}
	return err
}

// HealthMux returns a mux with standard health and metrics endpoints.
func (a *App) HealthMux() *http.ServeMux {
	mux := http.NewServeMux()
	RegisterHealthHandlers(mux, a.Config.Service.Name, a.Metrics, a.ReadinessStatus)
	return mux
}
