package analytics

import (
	"context"
	"database/sql"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) UpsertReadModel(ctx context.Context, orderID, userID, status string, amount int64) error {
	_, err := r.db.Exec(`INSERT INTO order_read_model(order_id, user_id, amount, status) VALUES(?, ?, ?, ?) ON DUPLICATE KEY UPDATE amount = VALUES(amount), status = VALUES(status)`,
		orderID, userID, amount, status)
	return err
}

func (r *mysqlRepo) UpdatePaymentStatus(ctx context.Context, orderID, paymentID string) error {
	_, err := r.db.Exec(`UPDATE order_read_model SET status = ?, payment_id = ? WHERE order_id = ?`, "PAID", paymentID, orderID)
	return err
}

func (r *mysqlRepo) Overview(ctx context.Context) (int64, int64, int64, error) {
	var totalOrders, paidOrders int64
	var revenue int64
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM order_read_model`).Scan(&totalOrders); err != nil {
		return 0, 0, 0, err
	}
	_ = r.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(amount), 0) FROM order_read_model WHERE status = 'PAID'`).Scan(&paidOrders, &revenue)
	return totalOrders, paidOrders, revenue, nil
}
