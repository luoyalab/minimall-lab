package main

import (
	"context"
	"log"
	"net/http"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
)

func main() {
	cfg, err := kit.LoadConfig("configs/user-service.yml")
	if err != nil {
		log.Fatal(err)
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	db, err := kit.OpenMySQL(cfg.MySQL.UserDSN)
	if err != nil {
		logger.Error("connect mysql", "error", err)
		return
	}
	defer db.Close()
	if err := kit.InitMySQLSchema(db); err != nil {
		logger.Error("init schema", "error", err)
		return
	}
	discovery, err := kit.NewEtcdDiscovery(cfg.Etcd)
	if err != nil {
		logger.Error("connect etcd", "error", err)
		return
	}
	defer discovery.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := discovery.Register(ctx, cfg.Service.Name, cfg.GRPC.PublicURL); err != nil {
		logger.Error("register service", "error", err)
		return
	}
	go func() {
		mux := http.NewServeMux()
		if err := kit.Serve(cfg.Service.Name, cfg.HTTP.Addr, metrics, mux); err != nil {
			logger.Error("http server stopped", "error", err)
			cancel()
		}
	}()
	err = kit.ServeGRPC(ctx, cfg.Service.Name, cfg.GRPC.Addr, metrics, func(server *grpc.Server) {
		kit.RegisterStructService(server, "user-service", map[string]kit.StructHandler{
			"CreateUser": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				userID, nickname := kit.String(in["userID"]), kit.String(in["nickname"])
				_, err := db.Exec(`INSERT INTO users(user_id, nickname) VALUES(?, ?)
					ON DUPLICATE KEY UPDATE nickname = VALUES(nickname)`, userID, nickname)
				if err != nil {
					return nil, err
				}
				metrics.Inc("minimall_users_created_total")
				logger.Info("user upserted", "trace_id", kit.TraceID(ctx), "user_id", userID)
				return map[string]any{"userID": userID, "nickname": nickname}, nil
			},
			"GetUser": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				userID := kit.String(in["userID"])
				var nickname string
				if err := db.QueryRow(`SELECT nickname FROM users WHERE user_id = ?`, userID).Scan(&nickname); err != nil {
					return nil, err
				}
				return map[string]any{"userID": userID, "nickname": nickname}, nil
			},
		})
	})
	if err != nil {
		logger.Error("grpc server stopped", "error", err)
	}
}
