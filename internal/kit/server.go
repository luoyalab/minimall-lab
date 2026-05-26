package kit

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

type ReadinessCheck func(context.Context) map[string]error

func Serve(service, addr string, metrics *Metrics, mux *http.ServeMux) error {
	if mux == nil {
		mux = http.NewServeMux()
	}
	RegisterHealthHandlers(mux, service, metrics, nil)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return ServeHTTP(ctx, service, addr, metrics, mux)
}

func RegisterHealthHandlers(mux *http.ServeMux, service string, metrics *Metrics, readiness ReadinessCheck) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"service": service, "status": "ok"})
	})
	mux.HandleFunc("/readyz", ReadyHandler(service, readiness))
	if metrics != nil {
		mux.Handle("/metrics", metrics.Handler())
	}
}

func ReadyHandler(service string, readiness ReadinessCheck) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if readiness == nil {
			WriteJSON(w, http.StatusOK, map[string]any{"service": service, "status": "ready"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		status := http.StatusOK
		checks := make(map[string]string)
		for name, err := range readiness(ctx) {
			if err != nil {
				status = http.StatusServiceUnavailable
				checks[name] = err.Error()
				continue
			}
			checks[name] = "ok"
		}
		bodyStatus := "ready"
		if status != http.StatusOK {
			bodyStatus = "not_ready"
		}
		WriteJSON(w, status, map[string]any{
			"service": service,
			"status":  bodyStatus,
			"checks":  checks,
		})
	}
}

func dependencyMissing(name string) error {
	return fmt.Errorf("%s is not configured", name)
}

func ServeHTTP(ctx context.Context, service, addr string, metrics *Metrics, handler http.Handler) error {
	if handler == nil {
		handler = http.NewServeMux()
	}
	if metrics != nil {
		handler = metrics.Middleware(handler)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		slog.Info("http server listening", "service", service, "addr", addr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	case <-ctx.Done():
		slog.Info("shutting down http server", "service", service)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return ctx.Err()
	}
}
