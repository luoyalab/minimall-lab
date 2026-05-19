package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"minimall-lab/internal/kit"
)

type createPaymentRequest struct {
	OrderID string `json:"orderID"`
	Amount  int64  `json:"amount"`
}

func main() {
	const service = "payment-service"
	addr := kit.Env("ADDR", ":8080")
	publicURL := kit.Env("PUBLIC_URL", "http://payment-service:8080")
	registry := kit.Env("REGISTRY_URL", "http://registry-service:8080")
	natsURL := kit.Env("NATS_URL", "nats://nats:4222")
	mysqlDSN := kit.Env("MYSQL_DSN", "root:minimall@tcp(mysql:3306)/minimall?parseTime=true")
	metrics := kit.NewMetrics(service)
	discovery := kit.NewDiscovery(registry)
	bus, err := kit.NewEventBus(natsURL)
	if err != nil {
		log.Fatalf("connect nats: %v", err)
	}
	defer bus.Close()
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

	mux.HandleFunc("/payments", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req createPaymentRequest
		if err := kit.DecodeJSON(r, &req); err != nil {
			kit.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		if req.OrderID == "" || req.Amount <= 0 {
			kit.WriteError(w, http.StatusBadRequest, "orderID and positive amount are required")
			return
		}
		payment := kit.Payment{
			PaymentID: fmt.Sprintf("pay-%d", time.Now().UnixNano()),
			OrderID:   req.OrderID,
			Amount:    req.Amount,
			Status:    "PENDING",
		}
		_, err := db.Exec(`INSERT INTO payments(payment_id, order_id, amount, status) VALUES(?, ?, ?, ?)`,
			payment.PaymentID, payment.OrderID, payment.Amount, payment.Status)
		if err != nil {
			kit.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		metrics.Inc("minimall_payments_created_total")
		publish(bus, "order.events", "PaymentCreated", map[string]any{
			"paymentID": payment.PaymentID,
			"orderID":   payment.OrderID,
			"amount":    payment.Amount,
		})
		kit.WriteJSON(w, http.StatusCreated, payment)
	})

	mux.HandleFunc("/payments/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/payments/")
		if strings.HasSuffix(rest, "/pay") {
			orderID := strings.TrimSuffix(rest, "/pay")
			if r.Method != http.MethodPost {
				kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}
			var payment kit.Payment
			err := db.QueryRow(`SELECT payment_id, order_id, amount, status FROM payments WHERE order_id = ?`, orderID).
				Scan(&payment.PaymentID, &payment.OrderID, &payment.Amount, &payment.Status)
			if err != nil {
				kit.WriteError(w, http.StatusNotFound, "payment not found for order")
				return
			}
			payment.Status = "PAID"
			if _, err := db.Exec(`UPDATE payments SET status = ? WHERE payment_id = ?`, payment.Status, payment.PaymentID); err != nil {
				kit.WriteError(w, http.StatusInternalServerError, err.Error())
				return
			}
			metrics.Inc("minimall_payments_succeeded_total")
			publish(bus, "order.events", "PaymentSucceeded", map[string]any{
				"paymentID": payment.PaymentID,
				"orderID":   payment.OrderID,
				"amount":    payment.Amount,
			})
			kit.WriteJSON(w, http.StatusOK, payment)
			return
		}
		if r.Method != http.MethodGet {
			kit.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var payment kit.Payment
		err := db.QueryRow(`SELECT payment_id, order_id, amount, status FROM payments WHERE payment_id = ?`, rest).
			Scan(&payment.PaymentID, &payment.OrderID, &payment.Amount, &payment.Status)
		if err != nil {
			kit.WriteError(w, http.StatusNotFound, "payment not found")
			return
		}
		kit.WriteJSON(w, http.StatusOK, payment)
	})

	if err := kit.Serve(service, addr, metrics, mux); err != nil {
		log.Fatal(err)
	}
}

func publish(bus *kit.EventBus, subject, typ string, payload map[string]any) {
	if err := bus.Publish(subject, kit.Event{
		Type:    typ,
		Payload: payload,
	}); err != nil {
		log.Printf("publish %s failed: %v", typ, err)
	}
}
