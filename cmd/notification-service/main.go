package main

import (
	"log"
	"net/http"
	"time"

	"minimall-lab/internal/kit"
)

func main() {
	const service = "notification-service"
	addr := kit.Env("ADDR", ":8080")
	publicURL := kit.Env("PUBLIC_URL", "http://notification-service:8080")
	registry := kit.Env("REGISTRY_URL", "http://registry-service:8080")
	natsURL := kit.Env("NATS_URL", "nats://nats:4222")
	metrics := kit.NewMetrics(service)
	mux := http.NewServeMux()

	if err := kit.NewDiscovery(registry).Register(service, publicURL); err != nil {
		log.Printf("registry unavailable at startup: %v", err)
	}

	bus, err := kit.NewEventBus(natsURL)
	if err != nil {
		log.Fatalf("connect nats: %v", err)
	}
	defer bus.Close()

	if _, err := bus.Subscribe("order.events", service, func(event kit.Event) {
		metrics.Inc("minimall_notifications_total")
		log.Printf("notification received: type=%s payload=%v", event.Type, event.Payload)
	}); err != nil {
		log.Fatalf("subscribe nats: %v", err)
	}

	// Give NATS queue subscription a moment to flush before the HTTP server blocks.
	time.Sleep(100 * time.Millisecond)

	if err := kit.Serve(service, addr, metrics, mux); err != nil {
		log.Fatal(err)
	}
}
