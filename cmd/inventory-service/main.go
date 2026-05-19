package main

import (
	"database/sql"
	"log"
	"net/http"
	"strings"

	"minimall-lab/internal/kit"
)

type stockRequest struct {
	ProductID string `json:"productID"`
	Quantity  int    `json:"quantity"`
}

func main() {
	const service = "inventory-service"
	addr := kit.Env("ADDR", ":8080")
	publicURL := kit.Env("PUBLIC_URL", "http://inventory-service:8080")
	registry := kit.Env("REGISTRY_URL", "http://registry-service:8080")
	mysqlDSN := kit.Env("MYSQL_DSN", "root:minimall@tcp(mysql:3306)/minimall?parseTime=true")
	metrics := kit.NewMetrics(service)
	mux := http.NewServeMux()
	db, err := kit.OpenMySQL(mysqlDSN)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	defer db.Close()
	if err := kit.InitMySQLSchema(db); err != nil {
		log.Fatalf("init schema: %v", err)
	}

	if err := kit.NewDiscovery(registry).Register(service, publicURL); err != nil {
		log.Printf("registry unavailable at startup: %v", err)
	}

	mux.HandleFunc("/inventory", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req stockRequest
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		if req.ProductID == "" || req.Quantity < 0 {
			kit.WriteError(w, http.StatusBadRequest, "productID and non-negative quantity are required")
			return
		}
		_, err := db.Exec(`INSERT INTO inventory(product_id, quantity) VALUES(?, ?)
			ON DUPLICATE KEY UPDATE quantity = VALUES(quantity)`, req.ProductID, req.Quantity)
		if err != nil {
			kit.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		kit.WriteJSON(w, http.StatusOK, req)
	})

	mux.HandleFunc("/inventory/", func(w http.ResponseWriter, r *http.Request) {
		productID := strings.TrimPrefix(r.URL.Path, "/inventory/")
		switch r.Method {
		case http.MethodGet:
			var quantity int
			err := db.QueryRow(`SELECT quantity FROM inventory WHERE product_id = ?`, productID).Scan(&quantity)
			if err == sql.ErrNoRows {
				kit.WriteJSON(w, http.StatusOK, map[string]any{"productID": productID, "quantity": 0})
				return
			}
			if err != nil {
				kit.WriteError(w, http.StatusInternalServerError, err.Error())
				return
			}
			kit.WriteJSON(w, http.StatusOK, map[string]any{"productID": productID, "quantity": quantity})
		case http.MethodPost:
			action := r.URL.Query().Get("action")
			var req stockRequest
			if err := kit.DecodeJSON(r, &req); err != nil {
				kit.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}
			if req.Quantity <= 0 {
				kit.WriteError(w, http.StatusBadRequest, "positive quantity is required")
				return
			}
			switch action {
			case "deduct":
				tx, err := db.Begin()
				if err != nil {
					kit.WriteError(w, http.StatusInternalServerError, err.Error())
					return
				}
				var quantity int
				err = tx.QueryRow(`SELECT quantity FROM inventory WHERE product_id = ? FOR UPDATE`, productID).Scan(&quantity)
				if err != nil {
					_ = tx.Rollback()
					kit.WriteError(w, http.StatusNotFound, "inventory not found")
					return
				}
				if quantity < req.Quantity {
					_ = tx.Rollback()
					kit.WriteError(w, http.StatusConflict, "insufficient inventory")
					return
				}
				quantity -= req.Quantity
				if _, err := tx.Exec(`UPDATE inventory SET quantity = ? WHERE product_id = ?`, quantity, productID); err != nil {
					_ = tx.Rollback()
					kit.WriteError(w, http.StatusInternalServerError, err.Error())
					return
				}
				if err := tx.Commit(); err != nil {
					kit.WriteError(w, http.StatusInternalServerError, err.Error())
					return
				}
				metrics.Inc("minimall_inventory_deduct_total")
				kit.WriteJSON(w, http.StatusOK, map[string]any{"productID": productID, "quantity": quantity})
			case "rollback":
				_, err := db.Exec(`INSERT INTO inventory(product_id, quantity) VALUES(?, ?)
					ON DUPLICATE KEY UPDATE quantity = quantity + VALUES(quantity)`, productID, req.Quantity)
				if err != nil {
					kit.WriteError(w, http.StatusInternalServerError, err.Error())
					return
				}
				metrics.Inc("minimall_inventory_rollback_total")
				kit.WriteJSON(w, http.StatusOK, map[string]any{"productID": productID})
			default:
				kit.WriteError(w, http.StatusBadRequest, "action must be deduct or rollback")
				return
			}
		default:
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	if err := kit.Serve(service, addr, metrics, mux); err != nil {
		log.Fatal(err)
	}
}
