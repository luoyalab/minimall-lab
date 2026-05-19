package main

import (
	"io"
	"log"
	"net/http"
	"strings"

	"minimall-lab/internal/kit"
)

func main() {
	const service = "api-gateway"
	addr := kit.Env("ADDR", ":8080")
	publicURL := kit.Env("PUBLIC_URL", "http://api-gateway:8080")
	registry := kit.Env("REGISTRY_URL", "http://registry-service:8080")
	metrics := kit.NewMetrics(service)
	discovery := kit.NewDiscovery(registry)
	client := kit.NewServiceClient(discovery)
	mux := http.NewServeMux()

	if err := discovery.Register(service, publicURL); err != nil {
		log.Printf("registry unavailable at startup: %v", err)
	}

	mux.HandleFunc("/users", proxyPost(client, "user-service", "/users"))
	mux.HandleFunc("/users/", proxyGetPrefix(client, "user-service", "/users/"))
	mux.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			var out []kit.Product
			if err := client.Get("product-service", "/products", &out); err != nil {
				kit.WriteError(w, http.StatusBadGateway, err.Error())
				return
			}
			kit.WriteJSON(w, http.StatusOK, out)
		case http.MethodPost:
			proxyPost(client, "product-service", "/products")(w, r)
		default:
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})
	mux.HandleFunc("/products/", proxyGetPrefix(client, "product-service", "/products/"))
	mux.HandleFunc("/inventory", proxyPost(client, "inventory-service", "/inventory"))
	mux.HandleFunc("/inventory/", proxyGetPrefix(client, "inventory-service", "/inventory/"))
	mux.HandleFunc("/orders", proxyPost(client, "order-service", "/orders"))
	mux.HandleFunc("/orders/", proxyGetPrefix(client, "order-service", "/orders/"))
	mux.HandleFunc("/payments/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/pay") {
			proxyPost(client, "payment-service", path)(w, r)
			return
		}
		proxyGetPrefix(client, "payment-service", "/payments/")(w, r)
	})

	if err := kit.Serve(service, addr, metrics, mux); err != nil {
		log.Fatal(err)
	}
}

func proxyPost(client *kit.ServiceClient, service, path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var payload map[string]any
		if err := kit.DecodeJSON(r, &payload); err != nil {
			if err != io.EOF {
				kit.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}
			payload = map[string]any{}
		}
		var out any
		if err := client.Post(service, path, payload, &out); err != nil {
			kit.WriteError(w, http.StatusBadGateway, err.Error())
			return
		}
		kit.WriteJSON(w, http.StatusOK, out)
	}
}

func proxyGetPrefix(client *kit.ServiceClient, service, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var out any
		if err := client.Get(service, r.URL.Path, &out); err != nil {
			kit.WriteError(w, http.StatusBadGateway, err.Error())
			return
		}
		kit.WriteJSON(w, http.StatusOK, out)
	}
}
