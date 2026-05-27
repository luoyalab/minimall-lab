package order

import (
	"context"
	"database/sql"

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
	if _, err := tx.Exec(`INSERT INTO orders(order_id, user_id, amount, status, reservation_id) VALUES(?, ?, ?, ?, ?)`,
		order.OrderID, order.UserID, order.Amount, order.Status, order.ReservationID); err != nil {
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
	var order Order
	if err := r.db.QueryRow(`SELECT order_id, user_id, amount, status, COALESCE(reservation_id, '') FROM orders WHERE order_id = ?`, orderID).
		Scan(&order.OrderID, &order.UserID, &order.Amount, &order.Status, &order.ReservationID); err != nil {
		return order, nil, err
	}
	rows, err := r.db.Query(`SELECT product_id, quantity, price FROM order_items WHERE order_id = ?`, orderID)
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
