package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"minimall-lab/internal/kit"
)

type createOrderRequest struct {
	UserID string          `json:"userID"`
	Items  []kit.OrderItem `json:"items"`
}

func main() {
	const service = "order-service"
	addr := kit.Env("ADDR", ":8080")
	publicURL := kit.Env("PUBLIC_URL", "http://order-service:8080")
	registry := kit.Env("REGISTRY_URL", "http://registry-service:8080")
	mysqlDSN := kit.Env("MYSQL_DSN", "root:minimall@tcp(mysql:3306)/minimall?parseTime=true")
	metrics := kit.NewMetrics(service)
	discovery := kit.NewDiscovery(registry)
	client := kit.NewServiceClient(discovery)
	mux := http.NewServeMux()
	db, err := kit.OpenMySQL(mysqlDSN)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	defer db.Close()
	if err := kit.InitMySQLSchema(db); err != nil {
		log.Fatalf("init schema: %v", err)
	}

	if err := discovery.Register(service, publicURL); err != nil {
		log.Printf("registry unavailable at startup: %v", err)
	}

	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req createOrderRequest
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		if req.UserID == "" || len(req.Items) == 0 {
			kit.WriteError(w, http.StatusBadRequest, "userID and items are required")
			return
		}
		var user kit.User
		if err := client.Get("user-service", "/users/"+req.UserID, &user); err != nil {
			kit.WriteError(w, http.StatusBadRequest, "invalid user: "+err.Error())
			return
		}

		enriched := make([]kit.OrderItem, 0, len(req.Items))
		var amount int64
		deducted := make([]kit.OrderItem, 0, len(req.Items))
		for _, item := range req.Items {
			if item.ProductID == "" || item.Quantity <= 0 {
				kit.WriteError(w, http.StatusBadRequest, "each item needs productID and positive quantity")
				return
			}
			var product kit.Product
			if err := client.Get("product-service", "/products/"+item.ProductID, &product); err != nil {
				rollback(client, deducted)
				kit.WriteError(w, http.StatusBadRequest, "invalid product: "+err.Error())
				return
			}
			if err := client.Post("inventory-service", "/inventory/"+item.ProductID+"?action=deduct", item, nil); err != nil {
				rollback(client, deducted)
				kit.WriteError(w, http.StatusConflict, "inventory deduct failed: "+err.Error())
				return
			}
			deducted = append(deducted, item)
			line := kit.OrderItem{ProductID: item.ProductID, Quantity: item.Quantity, Price: product.Price}
			enriched = append(enriched, line)
			amount += product.Price * int64(item.Quantity)
		}

		orderID := fmt.Sprintf("ord-%d", time.Now().UnixNano())
		order := kit.Order{OrderID: orderID, UserID: req.UserID, Items: enriched, Amount: amount, Status: "CREATED"}
		tx, err := db.Begin()
		if err != nil {
			rollback(client, deducted)
			kit.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if _, err := tx.Exec(`INSERT INTO orders(order_id, user_id, amount, status) VALUES(?, ?, ?, ?)`,
			order.OrderID, order.UserID, order.Amount, order.Status); err != nil {
			_ = tx.Rollback()
			rollback(client, deducted)
			kit.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		for _, item := range enriched {
			if _, err := tx.Exec(`INSERT INTO order_items(order_id, product_id, quantity, price) VALUES(?, ?, ?, ?)`,
				order.OrderID, item.ProductID, item.Quantity, item.Price); err != nil {
				_ = tx.Rollback()
				rollback(client, deducted)
				kit.WriteError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		if err := tx.Commit(); err != nil {
			rollback(client, deducted)
			kit.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}

		var payment kit.Payment
		if err := client.Post("payment-service", "/payments", map[string]any{
			"orderID": order.OrderID,
			"amount":  order.Amount,
		}, &payment); err != nil {
			rollback(client, deducted)
			kit.WriteError(w, http.StatusBadGateway, "payment creation failed: "+err.Error())
			return
		}

		metrics.Inc("minimall_orders_created_total")
		kit.WriteJSON(w, http.StatusCreated, map[string]any{"order": order, "payment": payment})
	})

	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/orders/")
		var order kit.Order
		err := db.QueryRow(`SELECT order_id, user_id, amount, status FROM orders WHERE order_id = ?`, id).
			Scan(&order.OrderID, &order.UserID, &order.Amount, &order.Status)
		if err != nil {
			kit.WriteError(w, http.StatusNotFound, "order not found")
			return
		}
		rows, err := db.Query(`SELECT product_id, quantity, price FROM order_items WHERE order_id = ? ORDER BY product_id`, id)
		if err != nil {
			kit.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()
		for rows.Next() {
			var item kit.OrderItem
			if err := rows.Scan(&item.ProductID, &item.Quantity, &item.Price); err != nil {
				kit.WriteError(w, http.StatusInternalServerError, err.Error())
				return
			}
			order.Items = append(order.Items, item)
		}
		kit.WriteJSON(w, http.StatusOK, order)
	})

	if err := kit.Serve(service, addr, metrics, mux); err != nil {
		log.Fatal(err)
	}
}

func rollback(client *kit.ServiceClient, items []kit.OrderItem) {
	for _, item := range items {
		_ = client.Post("inventory-service", "/inventory/"+item.ProductID+"?action=rollback", item, nil)
	}
}
