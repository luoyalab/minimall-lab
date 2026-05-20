package payment

import (
	"context"
	"database/sql"
	"encoding/json"

	"minimall-lab/internal/kit"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) CreatePayment(ctx context.Context, p kit.Payment, event kit.Event) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO payments(payment_id, order_id, amount, status) VALUES(?, ?, ?, ?)`,
		p.PaymentID, p.OrderID, p.Amount, p.Status); err != nil {
		_ = tx.Rollback()
		return err
	}
	payload, _ := json.Marshal(event.Payload)
	if _, err := tx.Exec(`INSERT INTO outbox_events(subject, event_type, payload) VALUES(?, ?, ?)`,
		event.Topic, event.Type, string(payload)); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *mysqlRepo) PayOrder(ctx context.Context, orderID string, event kit.Event) (kit.Payment, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return kit.Payment{}, err
	}
	var p kit.Payment
	if err := tx.QueryRow(`SELECT payment_id, order_id, amount FROM payments WHERE order_id = ? FOR UPDATE`, orderID).
		Scan(&p.PaymentID, &p.OrderID, &p.Amount); err != nil {
		_ = tx.Rollback()
		return kit.Payment{}, err
	}
	if _, err := tx.Exec(`UPDATE payments SET status = ? WHERE payment_id = ?`, "PAID", p.PaymentID); err != nil {
		_ = tx.Rollback()
		return kit.Payment{}, err
	}
	payload, _ := json.Marshal(event.Payload)
	if _, err := tx.Exec(`INSERT INTO outbox_events(subject, event_type, payload) VALUES(?, ?, ?)`,
		event.Topic, event.Type, string(payload)); err != nil {
		_ = tx.Rollback()
		return kit.Payment{}, err
	}
	p.Status = "PAID"
	return p, tx.Commit()
}

func (r *mysqlRepo) GetPayment(ctx context.Context, paymentID string) (kit.Payment, error) {
	var p kit.Payment
	p.PaymentID = paymentID
	err := r.db.QueryRow(`SELECT order_id, amount, status FROM payments WHERE payment_id = ?`, paymentID).
		Scan(&p.OrderID, &p.Amount, &p.Status)
	return p, err
}
