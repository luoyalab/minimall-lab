package main

import (
	"context"
	"log"
	"net/http"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
)

func main() {
	cfg, err := kit.LoadConfig("configs/product-service.yml")
	if err != nil {
		log.Fatal(err)
	}
	logger := kit.InitLogger(cfg.Service.Name)
	metrics := kit.NewMetrics(cfg.Service.Name)
	db, err := kit.OpenMySQL(cfg.MySQL.ProductDSN)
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
		kit.RegisterStructService(server, "product-service", map[string]kit.StructHandler{
			"CreateProduct": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				productID, name := kit.String(in["productID"]), kit.String(in["name"])
				price := kit.Int64(in["price"])
				_, err := db.Exec(`INSERT INTO products(product_id, name, price) VALUES(?, ?, ?)
					ON DUPLICATE KEY UPDATE name = VALUES(name), price = VALUES(price)`, productID, name, price)
				if err != nil {
					return nil, err
				}
				metrics.Inc("minimall_products_created_total")
				return map[string]any{"productID": productID, "name": name, "price": price}, nil
			},
			"GetProduct": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				productID := kit.String(in["productID"])
				var name string
				var price int64
				if err := db.QueryRow(`SELECT name, price FROM products WHERE product_id = ?`, productID).Scan(&name, &price); err != nil {
					return nil, err
				}
				return map[string]any{"productID": productID, "name": name, "price": price}, nil
			},
			"ListProducts": func(ctx context.Context, in map[string]any) (map[string]any, error) {
				rows, err := db.Query(`SELECT product_id, name, price FROM products ORDER BY product_id`)
				if err != nil {
					return nil, err
				}
				defer rows.Close()
				var products []any
				for rows.Next() {
					var id, name string
					var price int64
					if err := rows.Scan(&id, &name, &price); err != nil {
						return nil, err
					}
					products = append(products, map[string]any{"productID": id, "name": name, "price": price})
				}
				return map[string]any{"products": products}, nil
			},
		})
	})
	if err != nil {
		logger.Error("grpc server stopped", "error", err)
	}
}
