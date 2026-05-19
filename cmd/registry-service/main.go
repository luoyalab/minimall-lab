package main

import (
	"log"
	"net/http"
	"strings"
	"sync"

	"minimall-lab/internal/kit"
)

func main() {
	const service = "registry-service"
	addr := kit.Env("ADDR", ":8080")
	metrics := kit.NewMetrics(service)
	mux := http.NewServeMux()

	var (
		mu       sync.RWMutex
		services = make(map[string]string)
	)

	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req kit.RegisterRequest
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		if req.Name == "" || req.Address == "" {
			kit.WriteError(w, http.StatusBadRequest, "name and address are required")
			return
		}
		mu.Lock()
		services[req.Name] = strings.TrimRight(req.Address, "/")
		mu.Unlock()
		metrics.Inc("minimall_services_registered_total")
		log.Printf("registered %s -> %s", req.Name, req.Address)
		kit.WriteJSON(w, http.StatusOK, req)
	})

	mux.HandleFunc("/resolve/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/resolve/")
		mu.RLock()
		address, ok := services[name]
		mu.RUnlock()
		if !ok {
			kit.WriteError(w, http.StatusNotFound, "service not found")
			return
		}
		kit.WriteJSON(w, http.StatusOK, kit.ResolveResponse{Name: name, Address: address})
	})

	mux.HandleFunc("/services", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		kit.WriteJSON(w, http.StatusOK, services)
	})

	if err := kit.Serve(service, addr, metrics, mux); err != nil {
		log.Fatal(err)
	}
}
