package kit

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

type App struct {
	Config    Config
	Logger    *slog.Logger
	Metrics   *Metrics
	DB        *sql.DB
	Discovery *EtcdDiscovery
	NATS      *NATSClient
	RPC       *RPCPool
	Redis     *redis.Client
	Assets    *AssetStore

	tracerShutdown func(context.Context) error

	ctx    context.Context
	cancel context.CancelFunc
}

type AppOptions struct {
	ConfigPath    string
	Schema        []string
	MigrationFS   fs.FS
	MigrationPath string // goose directory within MigrationFS; default "." for per-service embeds
}

func Bootstrap(opts AppOptions) (*App, error) {
	cfg, err := LoadConfig(opts.ConfigPath)
	if err != nil {
		return nil, err
	}
	logger := InitLogger(cfg.Service.Name)
	metrics := NewMetrics(cfg.Service.Name)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	app := &App{
		Config:  cfg,
		Logger:  logger,
		Metrics: metrics,
		ctx:     ctx,
		cancel:  cancel,
	}

	failed := true
	defer func() {
		if failed {
			cancel()
			app.cleanup()
		}
	}()

	if err := app.wireMySQL(opts); err != nil {
		return nil, err
	}
	if err := app.wireEtcd(); err != nil {
		return nil, err
	}
	if err := app.wireRedis(); err != nil {
		return nil, err
	}
	if err := app.wireMinIO(); err != nil {
		return nil, err
	}
	if err := app.wireNATS(); err != nil {
		return nil, err
	}

	shutdown, err := InitTracer(ctx, cfg.Service.Name, cfg.Observability)
	if err != nil {
		return nil, err
	}
	app.tracerShutdown = shutdown

	failed = false
	return app, nil
}

func (a *App) wireMySQL(opts AppOptions) error {
	cfg := a.Config
	if cfg.MySQL.DSN == "" {
		if opts.MigrationFS != nil {
			return fmt.Errorf("mysql.dsn is required when migrations are configured for %s", cfg.Service.Name)
		}
		return nil
	}

	db, err := OpenMySQL(cfg.MySQL.DSN)
	if err != nil {
		return err
	}
	a.DB = db

	migrationDir := opts.MigrationPath
	if migrationDir == "" {
		migrationDir = "."
	}
	switch {
	case opts.MigrationFS != nil:
		if err := RunMigrations(db, opts.MigrationFS, migrationDir); err != nil {
			return fmt.Errorf("mysql migrations: %w", err)
		}
	case len(opts.Schema) > 0:
		if err := InitSchema(db, opts.Schema); err != nil {
			return err
		}
	}
	a.Metrics.RegisterDB(db)
	return nil
}

func (a *App) wireEtcd() error {
	if len(a.Config.Etcd.Endpoints) == 0 {
		return nil
	}
	discovery, err := NewEtcdDiscovery(a.Config.Etcd)
	if err != nil {
		return fmt.Errorf("etcd discovery: %w", err)
	}
	a.Discovery = discovery
	a.RPC = NewRPCPool(discovery)
	a.Logger.Info("etcd discovery ready",
		"endpoints", a.Config.Etcd.Endpoints,
		"ttl", a.Config.Etcd.TTL,
	)
	return nil
}

func (a *App) wireRedis() error {
	if a.Config.Redis.Addr == "" {
		return nil
	}
	rdb, err := NewRedisClient(a.Config.Redis)
	if err != nil {
		return err
	}
	a.Redis = rdb
	a.Metrics.RegisterRedis(rdb)
	return nil
}

func (a *App) wireMinIO() error {
	if a.Config.MinIO.Endpoint == "" {
		return nil
	}
	assets, err := NewAssetStore(a.Config.MinIO)
	if err != nil {
		return err
	}
	a.Assets = assets
	return nil
}

func (a *App) wireNATS() error {
	if a.Config.NATS.URL == "" {
		return nil
	}
	natsClient, err := NewNATSClient(a.Config.NATS)
	if err != nil {
		return err
	}
	a.NATS = natsClient
	return nil
}

func (a *App) Register() error {
	if a.Discovery == nil {
		return nil
	}
	addr := a.serviceAdvertiseAddr()
	if addr == "" {
		return fmt.Errorf("etcd register: grpc.publicURL or http.publicURL is required")
	}
	if err := a.Discovery.Register(a.ctx, a.Config.Service.Name, addr); err != nil {
		return err
	}
	a.Logger.Info("registered in etcd", "service", a.Config.Service.Name, "address", addr)
	return nil
}

func (a *App) serviceAdvertiseAddr() string {
	if a.Config.GRPC.PublicURL != "" {
		return a.Config.GRPC.PublicURL
	}
	return a.Config.HTTP.PublicURL
}

func (a *App) Serve(register func(*grpc.Server)) error {
	if err := a.Register(); err != nil {
		return err
	}

	go func() {
		mux := http.NewServeMux()
		RegisterHealthHandlers(mux, a.Config.Service.Name, a.Metrics, a.ReadinessStatus)
		if err := ServeHTTP(a.ctx, a.Config.Service.Name, a.Config.HTTP.Addr, a.Metrics, mux); err != nil && err != context.Canceled {
			a.Logger.Error("http server stopped", "error", err)
			a.cancel()
		}
	}()

	if a.Config.GRPC.Addr == "" {
		<-a.ctx.Done()
		return a.ctx.Err()
	}

	if err := ServeGRPC(a.ctx, a.Config.Service.Name, a.Config.GRPC.Addr, a.Metrics, register); err != nil {
		a.Logger.Error("grpc server stopped", "error", err)
	}
	return nil
}

func (a *App) Context() context.Context { return a.ctx }

func (a *App) ReadinessStatus(ctx context.Context) map[string]error {
	checks := make(map[string]error)
	if a.DB != nil {
		checks["mysql"] = a.DB.PingContext(ctx)
	}
	if len(a.Config.Etcd.Endpoints) > 0 {
		if a.Discovery == nil {
			checks["etcd"] = dependencyMissing("etcd")
		} else {
			checks["etcd"] = a.Discovery.Ready(ctx)
			checks["etcd_registration"] = a.Discovery.Registered(ctx)
		}
	}
	if a.Config.NATS.URL != "" {
		if a.NATS == nil {
			checks["nats"] = dependencyMissing("nats")
		} else {
			checks["nats"] = a.NATS.Ready()
		}
	}
	if a.Config.Redis.Addr != "" {
		checks["redis"] = RedisReady(ctx, a.Redis)
	}
	return checks
}

func (a *App) Close() {
	a.cancel()
	a.cleanup()
}

func (a *App) cleanup() {
	if a.tracerShutdown != nil {
		_ = a.tracerShutdown(context.Background())
	}
	if a.Redis != nil {
		_ = a.Redis.Close()
	}
	if a.NATS != nil {
		a.NATS.Close()
	}
	if a.RPC != nil {
		_ = a.RPC.Close()
	}
	if a.Discovery != nil {
		a.Discovery.Close()
	}
	if a.DB != nil {
		a.DB.Close()
	}
}
