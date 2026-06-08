package payment

import (
	"context"
	"database/sql"

	"minimall-lab/internal/kit"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) CreatePayment(ctx context.Context, p Payment, outbox kit.OutboxMessage) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO payments(payment_id, order_id, amount, status, idempotency_key) VALUES(?, ?, ?, ?, ?)`,
		p.PaymentID, p.OrderID, p.Amount, p.Status, p.IdempotencyKey); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`INSERT INTO outbox_events(subject, event_type, payload) VALUES(?, ?, ?)`,
		outbox.Subject, outbox.EventType, string(outbox.Payload)); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *mysqlRepo) GetPaymentByIdempotency(ctx context.Context, key string) (Payment, error) {
	var p Payment
	err := r.db.QueryRowContext(ctx, `
SELECT payment_id, order_id, amount, status, COALESCE(idempotency_key, '')
FROM payments WHERE idempotency_key = ?
`, key).Scan(&p.PaymentID, &p.OrderID, &p.Amount, &p.Status, &p.IdempotencyKey)
	return p, err
}

func (r *mysqlRepo) PayOrder(ctx context.Context, orderID string) (Payment, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return Payment{}, err
	}
	var p Payment
	if err := tx.QueryRow(`
SELECT payment_id, order_id, amount, status, COALESCE(idempotency_key, '')
FROM payments WHERE order_id = ? FOR UPDATE
`, orderID).Scan(&p.PaymentID, &p.OrderID, &p.Amount, &p.Status, &p.IdempotencyKey); err != nil {
		_ = tx.Rollback()
		return Payment{}, err
	}
	if p.Status == StatusPaid {
		if err := tx.Commit(); err != nil {
			return Payment{}, err
		}
		return p, nil
	}
	if _, err := tx.Exec(`UPDATE payments SET status = ? WHERE payment_id = ?`, StatusPaid, p.PaymentID); err != nil {
		_ = tx.Rollback()
		return Payment{}, err
	}
	p.Status = StatusPaid
	outbox, err := outboxPaymentSucceeded(p)
	if err != nil {
		_ = tx.Rollback()
		return Payment{}, err
	}
	if _, err := tx.Exec(`INSERT INTO outbox_events(subject, event_type, payload) VALUES(?, ?, ?)`,
		outbox.Subject, outbox.EventType, string(outbox.Payload)); err != nil {
		_ = tx.Rollback()
		return Payment{}, err
	}
	return p, tx.Commit()
}

func (r *mysqlRepo) GetPayment(ctx context.Context, paymentID string) (Payment, error) {
	var p Payment
	p.PaymentID = paymentID
	err := r.db.QueryRowContext(ctx, `SELECT order_id, amount, status, COALESCE(idempotency_key, '') FROM payments WHERE payment_id = ?`, paymentID).
		Scan(&p.OrderID, &p.Amount, &p.Status, &p.IdempotencyKey)
	return p, err
}
