package main

import (
	"log"
	"net/http"
	"strings"

	"minimall-lab/internal/kit"
)

func main() {
	const service = "product-service"
	addr := kit.Env("ADDR", ":8080")
	publicURL := kit.Env("PUBLIC_URL", "http://product-service:8080")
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

	mux.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var product kit.Product
			if err := kit.DecodeJSON(r, &product); err != nil {
				kit.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}
			if product.ProductID == "" || product.Name == "" || product.Price <= 0 {
				kit.WriteError(w, http.StatusBadRequest, "productID, name and positive price are required")
				return
			}
			_, err := db.Exec(`INSERT INTO products(product_id, name, price) VALUES(?, ?, ?)
				ON DUPLICATE KEY UPDATE name = VALUES(name), price = VALUES(price)`, product.ProductID, product.Name, product.Price)
			if err != nil {
				kit.WriteError(w, http.StatusInternalServerError, err.Error())
				return
			}
			metrics.Inc("minimall_products_created_total")
			kit.WriteJSON(w, http.StatusCreated, product)
		case http.MethodGet:
			rows, err := db.Query(`SELECT product_id, name, price FROM products ORDER BY product_id`)
			if err != nil {
				kit.WriteError(w, http.StatusInternalServerError, err.Error())
				return
			}
			defer rows.Close()
			var products []kit.Product
			for rows.Next() {
				var p kit.Product
				if err := rows.Scan(&p.ProductID, &p.Name, &p.Price); err != nil {
					kit.WriteError(w, http.StatusInternalServerError, err.Error())
					return
				}
				products = append(products, p)
			}
			kit.WriteJSON(w, http.StatusOK, products)
		default:
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	mux.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/products/")
		var product kit.Product
		err := db.QueryRow(`SELECT product_id, name, price FROM products WHERE product_id = ?`, id).Scan(&product.ProductID, &product.Name, &product.Price)
		if err != nil {
			kit.WriteError(w, http.StatusNotFound, "product not found")
			return
		}
		kit.WriteJSON(w, http.StatusOK, product)
	})

	if err := kit.Serve(service, addr, metrics, mux); err != nil {
		log.Fatal(err)
	}
}
