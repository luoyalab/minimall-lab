package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
)

func main() {
	cfg, err := kit.LoadConfig("configs/inventory-service.yml")
	if err != nil {
		log.Fatal(err)
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	db, err := kit.OpenMySQL(cfg.MySQL.InventoryDSN)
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
		if err := kit.Serve(cfg.Service.Name, cfg.HTTP.Addr, metrics, http.NewServeMux()); err != nil {
			logger.Error("http server stopped", "error", err)
			cancel()
		}
	}()
	err = kit.ServeGRPC(ctx, cfg.Service.Name, cfg.GRPC.Addr, metrics, func(server *grpc.Server) {
		kit.RegisterStructService(server, "inventory-service", map[string]kit.StructHandler{
			"SetStock": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				productID, qty := kit.String(in["productID"]), kit.Int(in["quantity"])
				_, err := db.Exec(`INSERT INTO inventory(product_id, quantity) VALUES(?, ?)
					ON DUPLICATE KEY UPDATE quantity = VALUES(quantity)`, productID, qty)
				return map[string]any{"productID": productID, "quantity": qty}, err
			},
			"GetStock": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				productID := kit.String(in["productID"])
				var qty int
				err := db.QueryRow(`SELECT quantity FROM inventory WHERE product_id = ?`, productID).Scan(&qty)
				if err == sql.ErrNoRows {
					return map[string]any{"productID": productID, "quantity": 0}, nil
				}
				return map[string]any{"productID": productID, "quantity": qty}, err
			},
			"DeductStock": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				productID, qty := kit.String(in["productID"]), kit.Int(in["quantity"])
				tx, err := db.Begin()
				if err != nil {
					return nil, err
				}
				var current int
				if err := tx.QueryRow(`SELECT quantity FROM inventory WHERE product_id = ? FOR UPDATE`, productID).Scan(&current); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				if current < qty {
					_ = tx.Rollback()
					return nil, sql.ErrNoRows
				}
				current -= qty
				if _, err := tx.Exec(`UPDATE inventory SET quantity = ? WHERE product_id = ?`, current, productID); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				metrics.Inc("minimall_inventory_deduct_total")
				return map[string]any{"productID": productID, "quantity": current}, tx.Commit()
			},
			"RollbackStock": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				productID, qty := kit.String(in["productID"]), kit.Int(in["quantity"])
				_, err := db.Exec(`INSERT INTO inventory(product_id, quantity) VALUES(?, ?)
					ON DUPLICATE KEY UPDATE quantity = quantity + VALUES(quantity)`, productID, qty)
				metrics.Inc("minimall_inventory_rollback_total")
				return map[string]any{"productID": productID}, err
			},
		})
	})
	if err != nil {
		logger.Error("grpc server stopped", "error", err)
	}
}
