package order

import (
	"context"
	"database/sql"
	"time"

	"minimall-lab/internal/kit"
)

type mysqlRepo struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) Repository {
	return &mysqlRepo{db: db}
}

func (r *mysqlRepo) CreateOrder(ctx context.Context, order Order, items []OrderItem, outbox kit.OutboxMessage) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO orders(order_id, user_id, amount, status, reservation_id, idempotency_key) VALUES(?, ?, ?, ?, ?, ?)`,
		order.OrderID, order.UserID, order.Amount, order.Status, order.ReservationID, order.IdempotencyKey); err != nil {
		_ = tx.Rollback()
		return err
	}
	for _, item := range items {
		if _, err := tx.Exec(`INSERT INTO order_items(order_id, product_id, quantity, price) VALUES(?, ?, ?, ?)`,
			order.OrderID, item.ProductID, item.Quantity, item.Price); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO outbox_events(subject, event_type, payload) VALUES(?, ?, ?)`,
		outbox.Subject, outbox.EventType, string(outbox.Payload)); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *mysqlRepo) GetOrder(ctx context.Context, orderID string) (Order, []OrderItem, error) {
	return r.loadOrder(ctx, "order_id = ?", orderID)
}

func (r *mysqlRepo) GetOrderByIdempotency(ctx context.Context, key string) (Order, []OrderItem, error) {
	return r.loadOrder(ctx, "idempotency_key = ?", key)
}

func (r *mysqlRepo) loadOrder(ctx context.Context, where string, arg any) (Order, []OrderItem, error) {
	var order Order
	if err := r.db.QueryRowContext(ctx, `SELECT order_id, user_id, amount, status, COALESCE(reservation_id, ''), COALESCE(idempotency_key, '') FROM orders WHERE `+where, arg).
		Scan(&order.OrderID, &order.UserID, &order.Amount, &order.Status, &order.ReservationID, &order.IdempotencyKey); err != nil {
		return order, nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT product_id, quantity, price FROM order_items WHERE order_id = ?`, order.OrderID)
	if err != nil {
		return order, nil, err
	}
	defer rows.Close()
	var items []OrderItem
	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(&item.ProductID, &item.Quantity, &item.Price); err != nil {
			return order, nil, err
		}
		items = append(items, item)
	}
	return order, items, nil
}

func (r *mysqlRepo) UpdateStatus(ctx context.Context, orderID, status string) error {
	_, err := r.db.Exec(`UPDATE orders SET status = ? WHERE order_id = ?`, status, orderID)
	return err
}

func (r *mysqlRepo) UpdateStatusIfCurrent(ctx context.Context, orderID, fromStatus, toStatus string) (bool, error) {
	res, err := r.db.Exec(`UPDATE orders SET status = ? WHERE order_id = ? AND status = ?`, toStatus, orderID, fromStatus)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *mysqlRepo) WithAdvisoryLock(ctx context.Context, lockName string, fn func(context.Context) error) (bool, error) {
	if lockName == "" {
		return false, nil
	}
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return false, err
	}
	defer conn.Close()

	var acquired int
	if err := conn.QueryRowContext(ctx, `SELECT GET_LOCK(?, 0)`, lockName).Scan(&acquired); err != nil {
		return false, err
	}
	if acquired != 1 {
		return false, nil
	}
	defer func() {
		var released int
		_ = conn.QueryRowContext(context.Background(), `SELECT RELEASE_LOCK(?)`, lockName).Scan(&released)
	}()

	if fn == nil {
		return true, nil
	}
	if err := fn(ctx); err != nil {
		return true, err
	}
	return true, nil
}

func (r *mysqlRepo) ListTimedOutPendingOrders(ctx context.Context, createdBeforeUnix int64, limit int) ([]Order, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT order_id, user_id, amount, status, COALESCE(reservation_id, '')
FROM orders
WHERE status = ? AND created_at < ?
ORDER BY created_at ASC
LIMIT ?
`, StatusPaymentPending, time.Unix(createdBeforeUnix, 0), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]Order, 0, limit)
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.OrderID, &o.UserID, &o.Amount, &o.Status, &o.ReservationID); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *mysqlRepo) ListUserOrders(ctx context.Context, userID, status string, page, pageSize int) ([]Order, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	where := "WHERE user_id = ?"
	args := []any{userID}
	if status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM orders `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	queryArgs := append(append([]any{}, args...), pageSize, offset)
	rows, err := r.db.QueryContext(ctx, `
SELECT order_id, user_id, amount, status, COALESCE(reservation_id, '')
FROM orders `+where+`
ORDER BY created_at DESC
LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.OrderID, &o.UserID, &o.Amount, &o.Status, &o.ReservationID); err != nil {
			return nil, 0, err
		}
		orders = append(orders, o)
	}
	return orders, total, rows.Err()
}

func (r *mysqlRepo) UpsertCompensationTask(ctx context.Context, orderID, taskType, lastError string, nextAttemptAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO compensation_tasks(order_id, task_type, status, attempts, next_attempt_at, last_error)
VALUES (?, ?, ?, 1, ?, ?)
ON DUPLICATE KEY UPDATE
  status = VALUES(status),
  attempts = attempts + 1,
  next_attempt_at = VALUES(next_attempt_at),
  last_error = VALUES(last_error)
`, orderID, taskType, TaskStatusPending, nextAttemptAt, lastError)
	return err
}

func (r *mysqlRepo) ListDueCompensationTasks(ctx context.Context, taskType string, now time.Time, limit int) ([]CompensationTask, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT task_id, order_id, task_type, status, attempts, COALESCE(last_error, '')
FROM compensation_tasks
WHERE task_type = ? AND status = ? AND next_attempt_at <= ?
ORDER BY next_attempt_at ASC
LIMIT ?
`, taskType, TaskStatusPending, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CompensationTask, 0, limit)
	for rows.Next() {
		var t CompensationTask
		if err := rows.Scan(&t.TaskID, &t.OrderID, &t.TaskType, &t.Status, &t.Attempts, &t.LastError); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *mysqlRepo) MarkCompensationTaskDone(ctx context.Context, taskID int64) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE compensation_tasks SET status = ? WHERE task_id = ?
`, TaskStatusDone, taskID)
	return err
}
