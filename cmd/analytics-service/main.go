package main

import (
	"context"
	"log"
	"net/http"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
)

func main() {
	cfg, err := kit.LoadConfig("configs/analytics-service.yml")
	if err != nil {
		log.Fatal(err)
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	db, err := kit.OpenMySQL(cfg.MySQL.ReadDSN)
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
	bus, err := kit.NewEventBus(cfg.NATS.URL)
	if err != nil {
		logger.Error("connect nats", "error", err)
		return
	}
	defer bus.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := discovery.Register(ctx, cfg.Service.Name, cfg.GRPC.PublicURL); err != nil {
		logger.Error("register service", "error", err)
		return
	}
	if _, err := bus.Subscribe("order.events", "analytics-service", func(event kit.Event) {
		switch event.Type {
		case "OrderCreated":
			_, err := db.Exec(`INSERT INTO order_read_model(order_id, user_id, amount, status)
				VALUES(?, ?, ?, ?)
				ON DUPLICATE KEY UPDATE amount = VALUES(amount), status = VALUES(status)`,
				kit.String(event.Payload["orderID"]), kit.String(event.Payload["userID"]), kit.Int64(event.Payload["amount"]), kit.String(event.Payload["status"]))
			if err != nil {
				logger.Warn("update read model failed", "error", err)
			}
		case "PaymentSucceeded":
			_, err := db.Exec(`UPDATE order_read_model SET status = ?, payment_id = ? WHERE order_id = ?`,
				"PAID", kit.String(event.Payload["paymentID"]), kit.String(event.Payload["orderID"]))
			if err != nil {
				logger.Warn("mark paid read model failed", "error", err)
			}
		}
		metrics.Inc("minimall_read_model_events_total")
	}); err != nil {
		logger.Error("subscribe nats", "error", err)
		return
	}
	go func() {
		if err := kit.Serve(cfg.Service.Name, cfg.HTTP.Addr, metrics, http.NewServeMux()); err != nil {
			logger.Error("http server stopped", "error", err)
			cancel()
		}
	}()
	err = kit.ServeGRPC(ctx, cfg.Service.Name, cfg.GRPC.Addr, metrics, func(server *grpc.Server) {
		kit.RegisterStructService(server, "analytics-service", map[string]kit.StructHandler{
			"Overview": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				var totalOrders, paidOrders int64
				var revenue int64
				_ = db.QueryRow(`SELECT COUNT(*) FROM order_read_model`).Scan(&totalOrders)
				_ = db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(amount), 0) FROM order_read_model WHERE status = 'PAID'`).Scan(&paidOrders, &revenue)
				return map[string]any{"totalOrders": totalOrders, "paidOrders": paidOrders, "revenue": revenue}, nil
			},
		})
	})
	if err != nil {
		logger.Error("grpc server stopped", "error", err)
	}
}
