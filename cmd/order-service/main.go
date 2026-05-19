package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
)

const (
	OrderCreated        = "CREATED"
	OrderStockLocked    = "STOCK_LOCKED"
	OrderPaymentPending = "PAYMENT_PENDING"
)

func main() {
	cfg, err := kit.LoadConfig("configs/order-service.yml")
	if err != nil {
		log.Fatal(err)
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	db, err := kit.OpenMySQL(cfg.MySQL.OrderDSN)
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
	grpcClient := kit.NewGRPCClient(discovery)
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
		kit.RegisterStructService(server, "order-service", map[string]kit.StructHandler{
			"CreateOrder": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				userID := kit.String(in["userID"])
				if _, err := grpcClient.Call(ctx, "user-service", "GetUser", map[string]any{"userID": userID}); err != nil {
					return nil, err
				}
				rawItems, _ := in["items"].([]any)
				orderID := kit.NewID("ord")
				var amount int64
				var items []map[string]any
				var deducted []map[string]any
				for _, raw := range rawItems {
					item := raw.(map[string]any)
					productID, quantity := kit.String(item["productID"]), kit.Int(item["quantity"])
					product, err := grpcClient.Call(ctx, "product-service", "GetProduct", map[string]any{"productID": productID})
					if err != nil {
						rollback(ctx, grpcClient, deducted)
						return nil, err
					}
					if _, err := grpcClient.Call(ctx, "inventory-service", "DeductStock", map[string]any{"productID": productID, "quantity": quantity}); err != nil {
						rollback(ctx, grpcClient, deducted)
						return nil, err
					}
					price := kit.Int64(product["price"])
					amount += price * int64(quantity)
					line := map[string]any{"productID": productID, "quantity": quantity, "price": price}
					items = append(items, line)
					deducted = append(deducted, line)
				}
				tx, err := db.Begin()
				if err != nil {
					rollback(ctx, grpcClient, deducted)
					return nil, err
				}
				status := OrderStockLocked
				if _, err := tx.Exec(`INSERT INTO orders(order_id, user_id, amount, status) VALUES(?, ?, ?, ?)`, orderID, userID, amount, status); err != nil {
					_ = tx.Rollback()
					rollback(ctx, grpcClient, deducted)
					return nil, err
				}
				for _, item := range items {
					if _, err := tx.Exec(`INSERT INTO order_items(order_id, product_id, quantity, price) VALUES(?, ?, ?, ?)`,
						orderID, item["productID"], item["quantity"], item["price"]); err != nil {
						_ = tx.Rollback()
						rollback(ctx, grpcClient, deducted)
						return nil, err
					}
				}
				payload, _ := json.Marshal(map[string]any{"orderID": orderID, "userID": userID, "amount": amount, "status": status})
				if _, err := tx.Exec(`INSERT INTO outbox_events(subject, event_type, payload) VALUES(?, ?, ?)`, "order.events", "OrderCreated", string(payload)); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				if err := tx.Commit(); err != nil {
					rollback(ctx, grpcClient, deducted)
					return nil, err
				}
				payment, err := grpcClient.Call(ctx, "payment-service", "CreatePayment", map[string]any{"orderID": orderID, "amount": amount})
				if err != nil {
					return nil, err
				}
				_, _ = db.Exec(`UPDATE orders SET status = ? WHERE order_id = ?`, OrderPaymentPending, orderID)
				metrics.Inc("minimall_orders_created_total")
				return map[string]any{"orderID": orderID, "userID": userID, "amount": amount, "status": OrderPaymentPending, "items": items, "payment": payment}, nil
			},
			"GetOrder": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				orderID := kit.String(in["orderID"])
				var userID, status string
				var amount int64
				if err := db.QueryRow(`SELECT user_id, amount, status FROM orders WHERE order_id = ?`, orderID).Scan(&userID, &amount, &status); err != nil {
					return nil, err
				}
				rows, err := db.Query(`SELECT product_id, quantity, price FROM order_items WHERE order_id = ?`, orderID)
				if err != nil {
					return nil, err
				}
				defer rows.Close()
				var items []any
				for rows.Next() {
					var productID string
					var quantity int
					var price int64
					if err := rows.Scan(&productID, &quantity, &price); err != nil {
						return nil, err
					}
					items = append(items, map[string]any{"productID": productID, "quantity": quantity, "price": price})
				}
				return map[string]any{"orderID": orderID, "userID": userID, "amount": amount, "status": status, "items": items}, nil
			},
		})
	})
	if err != nil && err != sql.ErrNoRows {
		logger.Error("grpc server stopped", "error", err)
	}
}

func rollback(ctx context.Context, client *kit.GRPCClient, items []map[string]any) {
	for _, item := range items {
		_, _ = client.Call(ctx, "inventory-service", "RollbackStock", item)
	}
}
