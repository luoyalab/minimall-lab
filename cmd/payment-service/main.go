package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
)

func main() {
	cfg, err := kit.LoadConfig("configs/payment-service.yml")
	if err != nil {
		log.Fatal(err)
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	db, err := kit.OpenMySQL(cfg.MySQL.PaymentDSN)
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
	kit.StartOutboxPublisher(ctx, db, bus, logger, metrics)
	if err := discovery.Register(ctx, cfg.Service.Name, cfg.GRPC.PublicURL); err != nil {
		logger.Error("register service", "error", err)
		return
	}
	go func() {
		if err := kit.Serve(cfg.Service.Name, cfg.HTTP.Addr, metrics, http.NewServeMux()); err != nil {
			logger.Error("http server stopped", "error", err)
			cancel()
		}
	}()
	err = kit.ServeGRPC(ctx, cfg.Service.Name, cfg.GRPC.Addr, metrics, func(server *grpc.Server) {
		kit.RegisterStructService(server, "payment-service", map[string]kit.StructHandler{
			"CreatePayment": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				paymentID := kit.NewID("pay")
				orderID, amount := kit.String(in["orderID"]), kit.Int64(in["amount"])
				tx, err := db.Begin()
				if err != nil {
					return nil, err
				}
				if _, err := tx.Exec(`INSERT INTO payments(payment_id, order_id, amount, status) VALUES(?, ?, ?, ?)`, paymentID, orderID, amount, "PENDING"); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				payload, _ := json.Marshal(map[string]any{"paymentID": paymentID, "orderID": orderID, "amount": amount, "status": "PENDING"})
				if _, err := tx.Exec(`INSERT INTO outbox_events(subject, event_type, payload) VALUES(?, ?, ?)`, "order.events", "PaymentCreated", string(payload)); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				if err := tx.Commit(); err != nil {
					return nil, err
				}
				metrics.Inc("minimall_payments_created_total")
				return map[string]any{"paymentID": paymentID, "orderID": orderID, "amount": amount, "status": "PENDING"}, nil
			},
			"PayOrder": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				orderID := kit.String(in["orderID"])
				tx, err := db.Begin()
				if err != nil {
					return nil, err
				}
				var paymentID string
				var amount int64
				if err := tx.QueryRow(`SELECT payment_id, amount FROM payments WHERE order_id = ? FOR UPDATE`, orderID).Scan(&paymentID, &amount); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				if _, err := tx.Exec(`UPDATE payments SET status = ? WHERE payment_id = ?`, "PAID", paymentID); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				payload, _ := json.Marshal(map[string]any{"paymentID": paymentID, "orderID": orderID, "amount": amount, "status": "PAID"})
				if _, err := tx.Exec(`INSERT INTO outbox_events(subject, event_type, payload) VALUES(?, ?, ?)`, "order.events", "PaymentSucceeded", string(payload)); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				if err := tx.Commit(); err != nil {
					return nil, err
				}
				metrics.Inc("minimall_payments_succeeded_total")
				return map[string]any{"paymentID": paymentID, "orderID": orderID, "amount": amount, "status": "PAID"}, nil
			},
			"GetPayment": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				paymentID := kit.String(in["paymentID"])
				var orderID, status string
				var amount int64
				if err := db.QueryRow(`SELECT order_id, amount, status FROM payments WHERE payment_id = ?`, paymentID).Scan(&orderID, &amount, &status); err != nil {
					return nil, err
				}
				return map[string]any{"paymentID": paymentID, "orderID": orderID, "amount": amount, "status": status}, nil
			},
		})
	})
	if err != nil {
		logger.Error("grpc server stopped", "error", err)
	}
}
