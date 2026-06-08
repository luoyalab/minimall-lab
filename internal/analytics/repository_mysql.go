package analytics

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) UpsertReadModel(ctx context.Context, orderID, userID, status string, amount int64) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO order_read_model(order_id, user_id, amount, status, created_at)
VALUES(?, ?, ?, ?, CURRENT_TIMESTAMP)
ON DUPLICATE KEY UPDATE
  user_id = VALUES(user_id),
  amount = VALUES(amount),
  status = IF(status = 'PAID', status, VALUES(status))`,
		orderID, userID, amount, status)
	return err
}

func (r *mysqlRepo) MarkOrderPaid(ctx context.Context, orderID, paymentID string, amount int64) error {
	res, err := r.db.ExecContext(ctx, `
UPDATE order_read_model SET status = 'PAID', payment_id = ?, paid_at = CURRENT_TIMESTAMP
WHERE order_id = ?`, paymentID, orderID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		_, err = r.db.ExecContext(ctx, `
INSERT INTO order_read_model(order_id, user_id, amount, status, payment_id, paid_at, created_at)
VALUES(?, '', ?, 'PAID', ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON DUPLICATE KEY UPDATE status = 'PAID', payment_id = VALUES(payment_id), paid_at = CURRENT_TIMESTAMP`,
			orderID, amount, paymentID)
		if err != nil {
			return err
		}
	}
	return r.IncrDailyPaid(ctx, time.Now().UTC(), amount)
}

func (r *mysqlRepo) IncrDailyOrderCreated(ctx context.Context, day time.Time) error {
	d := day.Format("2006-01-02")
	_, err := r.db.ExecContext(ctx, `
INSERT INTO order_daily_stats(stat_date, order_count) VALUES(?, 1)
ON DUPLICATE KEY UPDATE order_count = order_count + 1`, d)
	return err
}

func (r *mysqlRepo) IncrDailyPaid(ctx context.Context, day time.Time, amount int64) error {
	d := day.Format("2006-01-02")
	_, err := r.db.ExecContext(ctx, `
INSERT INTO order_daily_stats(stat_date, paid_count, revenue) VALUES(?, 1, ?)
ON DUPLICATE KEY UPDATE paid_count = paid_count + 1, revenue = revenue + VALUES(revenue)`, d, amount)
	return err
}

func (r *mysqlRepo) Overview(ctx context.Context) (int64, int64, int64, error) {
	var totalOrders, paidOrders int64
	var revenue int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM order_read_model`).Scan(&totalOrders); err != nil {
		return 0, 0, 0, err
	}
	if err := r.db.QueryRowContext(ctx, `
SELECT COUNT(*), COALESCE(SUM(amount), 0) FROM order_read_model WHERE status = 'PAID'`).Scan(&paidOrders, &revenue); err != nil {
		return 0, 0, 0, err
	}
	return totalOrders, paidOrders, revenue, nil
}

func (r *mysqlRepo) ListOrders(ctx context.Context, q OrderQuery) ([]OrderReadModel, int64, error) {
	where, args := buildOrderWhere(q)
	var total int64
	countSQL := "SELECT COUNT(*) FROM order_read_model" + where
	if err := r.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	sortCol := mapSortColumn(q.SortBy)
	order := "DESC"
	if q.SortOrder == sortAsc {
		order = "ASC"
	}
	offset := (q.Page - 1) * q.PageSize
	listSQL := fmt.Sprintf(`
SELECT order_id, user_id, amount, status, COALESCE(payment_id, ''), created_at, paid_at
FROM order_read_model%s ORDER BY %s %s LIMIT ? OFFSET ?`, where, sortCol, order)
	listArgs := append(append([]any{}, args...), q.PageSize, offset)
	rows, err := r.db.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []OrderReadModel
	for rows.Next() {
		var m OrderReadModel
		var paidAt sql.NullTime
		if err := rows.Scan(&m.OrderID, &m.UserID, &m.Amount, &m.Status, &m.PaymentID, &m.CreatedAt, &paidAt); err != nil {
			return nil, 0, err
		}
		if paidAt.Valid {
			t := paidAt.Time
			m.PaidAt = &t
		}
		out = append(out, m)
	}
	return out, total, rows.Err()
}

func buildOrderWhere(q OrderQuery) (string, []any) {
	var parts []string
	var args []any
	if q.UserID != "" {
		parts = append(parts, "user_id = ?")
		args = append(args, q.UserID)
	}
	if q.Status != "" {
		parts = append(parts, "status = ?")
		args = append(args, q.Status)
	}
	if q.CreatedFrom != nil {
		parts = append(parts, "created_at >= ?")
		args = append(args, *q.CreatedFrom)
	}
	if q.CreatedTo != nil {
		parts = append(parts, "created_at <= ?")
		args = append(args, *q.CreatedTo)
	}
	if len(parts) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(parts, " AND "), args
}

func mapSortColumn(sortBy string) string {
	switch sortBy {
	case sortByAmount:
		return "amount"
	case sortByStatus:
		return "status"
	default:
		return "created_at"
	}
}

func (r *mysqlRepo) UpsertOrderFromCDC(ctx context.Context, orderID, userID, status string, amount int64, createdAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO order_read_model(order_id, user_id, amount, status, created_at)
VALUES(?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE user_id = VALUES(user_id), amount = VALUES(amount), status = VALUES(status)`,
		orderID, userID, amount, status, createdAt)
	return err
}

func (r *mysqlRepo) DeleteOrderFromCDC(ctx context.Context, orderID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM order_read_model WHERE order_id = ?`, orderID)
	return err
}

func (r *mysqlRepo) UpsertOrderItemFromCDC(ctx context.Context, orderID, productID string, quantity int, price int64, createdAt time.Time) error {
	line := price * int64(quantity)
	_, err := r.db.ExecContext(ctx, `
INSERT INTO order_item_read_model(order_id, product_id, quantity, price, line_amount, created_at)
VALUES(?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE quantity = VALUES(quantity), price = VALUES(price), line_amount = VALUES(line_amount)`,
		orderID, productID, quantity, price, line, createdAt)
	return err
}

func (r *mysqlRepo) DeleteOrderItemFromCDC(ctx context.Context, orderID, productID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM order_item_read_model WHERE order_id = ? AND product_id = ?`, orderID, productID)
	return err
}

func (r *mysqlRepo) ApplyPaymentFromCDC(ctx context.Context, paymentID, orderID, status string, amount int64, updatedAt time.Time) error {
	if status != "PAID" {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
UPDATE order_read_model SET status = 'PAID', payment_id = ?, paid_at = ?
WHERE order_id = ? AND status <> 'PAID'`, paymentID, updatedAt, orderID)
	return err
}

func (r *mysqlRepo) ProductSales(ctx context.Context, limit int) ([]ProductSalesRow, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT product_id, COALESCE(SUM(quantity), 0), COALESCE(SUM(line_amount), 0)
FROM order_item_read_model
GROUP BY product_id
ORDER BY SUM(line_amount) DESC
LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProductSalesRow
	for rows.Next() {
		var row ProductSalesRow
		if err := rows.Scan(&row.ProductID, &row.Quantity, &row.Revenue); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *mysqlRepo) CDCCheckpoint(ctx context.Context, streamName string) (string, uint64, *time.Time, bool, error) {
	var file string
	var pos uint64
	var updatedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
SELECT binlog_file, binlog_pos, updated_at FROM cdc_checkpoint WHERE stream_name = ?`, streamName).
		Scan(&file, &pos, &updatedAt)
	if err == sql.ErrNoRows {
		return "", 0, nil, false, nil
	}
	if err != nil {
		return "", 0, nil, false, err
	}
	var t *time.Time
	if updatedAt.Valid {
		t = &updatedAt.Time
	}
	return file, pos, t, true, nil
}

func (r *mysqlRepo) DailyStats(ctx context.Context, q DailyStatsQuery) ([]DailyStatRow, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT stat_date, order_count, paid_count, revenue
FROM order_daily_stats
WHERE stat_date >= ? AND stat_date <= ?
ORDER BY stat_date ASC`,
		q.FromDate.Format("2006-01-02"), q.ToDate.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DailyStatRow
	for rows.Next() {
		var row DailyStatRow
		if err := rows.Scan(&row.StatDate, &row.OrderCount, &row.PaidCount, &row.Revenue); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
