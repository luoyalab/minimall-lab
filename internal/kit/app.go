package kit

import (
	"context"
	"database/sql"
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
	DSN           func(MySQLConfig) string
	Schema        []string
	MigrationFS   fs.FS
	MigrationPath string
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

	// MySQL
	if opts.DSN != nil {
		dsn := opts.DSN(cfg.MySQL)
		if dsn != "" {
			db, err := OpenMySQL(dsn)
			if err != nil {
				cancel()
				return nil, err
			}
			if opts.MigrationFS != nil && opts.MigrationPath != "" {
				if err := RunMigrations(db, opts.MigrationFS, opts.MigrationPath); err != nil {
					db.Close()
					cancel()
					return nil, err
				}
			} else if len(opts.Schema) > 0 {
				if err := InitSchema(db, opts.Schema); err != nil {
					db.Close()
					cancel()
					return nil, err
				}
			}
			app.DB = db
			app.Metrics.RegisterDB(db)
		}
	}

	// etcd
	if len(cfg.Etcd.Endpoints) > 0 {
		discovery, err := NewEtcdDiscovery(cfg.Etcd)
		if err != nil {
			app.cleanup()
			return nil, err
		}
		app.Discovery = discovery
		app.RPC = NewRPCPool(discovery)
	}

	if cfg.Redis.Addr != "" {
		rdb, err := NewRedisClient(cfg.Redis)
		if err != nil {
			app.cleanup()
			return nil, err
		}
		app.Redis = rdb
		app.Metrics.RegisterRedis(rdb)
	}

	if cfg.MinIO.Endpoint != "" {
		assets, err := NewAssetStore(cfg.MinIO)
		if err != nil {
			app.cleanup()
			return nil, err
		}
		app.Assets = assets
	}

	if cfg.NATS.URL != "" {
		natsClient, err := NewNATSClient(cfg.NATS)
		if err != nil {
			app.cleanup()
			return nil, err
		}
		app.NATS = natsClient
	}

	shutdown, err := InitTracer(ctx, cfg.Service.Name, cfg.Observability)
	if err != nil {
		app.cleanup()
		return nil, err
	}
	app.tracerShutdown = shutdown

	return app, nil
}

func (a *App) Register() error {
	if a.Discovery == nil {
		return nil
	}
	addr := a.Config.GRPC.PublicURL
	if addr == "" {
		addr = a.Config.HTTP.PublicURL
	}
	return a.Discovery.Register(a.ctx, a.Config.Service.Name, addr)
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
