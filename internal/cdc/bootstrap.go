package cdc

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/go-mysql-org/go-mysql/mysql"

	"minimall-lab/internal/readmodel"
)

// Bootstrap performs a full table copy before streaming binlog (cold start / rebuild).
func Bootstrap(ctx context.Context, source *sql.DB, writer readmodel.CDCWriter, logger *slog.Logger) error {
	if logger == nil {
		logger = slog.Default()
	}
	logger.Info("cdc bootstrap start")
	if err := copyOrders(ctx, source, writer); err != nil {
		return fmt.Errorf("bootstrap orders: %w", err)
	}
	if err := copyOrderItems(ctx, source, writer); err != nil {
		return fmt.Errorf("bootstrap order_items: %w", err)
	}
	if err := copyPayments(ctx, source, writer); err != nil {
		return fmt.Errorf("bootstrap payments: %w", err)
	}
	logger.Info("cdc bootstrap done")
	return nil
}

func copyOrders(ctx context.Context, db *sql.DB, w readmodel.CDCWriter) error {
	rows, err := db.QueryContext(ctx, `SELECT order_id, user_id, amount, status, created_at FROM order_db.orders`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var orderID, userID, status string
		var amount int64
		var createdAt sql.NullTime
		if err := rows.Scan(&orderID, &userID, &amount, &status, &createdAt); err != nil {
			return err
		}
		t := createdAt.Time
		if !createdAt.Valid {
			t = cellTime(nil, -1)
		}
		if err := w.UpsertOrderFromCDC(ctx, orderID, userID, status, amount, t); err != nil {
			return err
		}
	}
	return rows.Err()
}

func copyOrderItems(ctx context.Context, db *sql.DB, w readmodel.CDCWriter) error {
	rows, err := db.QueryContext(ctx, `SELECT order_id, product_id, quantity, price FROM order_db.order_items`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var orderID, productID string
		var qty int
		var price int64
		if err := rows.Scan(&orderID, &productID, &qty, &price); err != nil {
			return err
		}
		if err := w.UpsertOrderItemFromCDC(ctx, orderID, productID, qty, price, cellTime(nil, -1)); err != nil {
			return err
		}
	}
	return rows.Err()
}

func copyPayments(ctx context.Context, db *sql.DB, w readmodel.CDCWriter) error {
	rows, err := db.QueryContext(ctx, `SELECT payment_id, order_id, amount, status, created_at FROM payment_db.payments WHERE status = 'PAID'`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var paymentID, orderID, status string
		var amount int64
		var createdAt sql.NullTime
		if err := rows.Scan(&paymentID, &orderID, &amount, &status, &createdAt); err != nil {
			return err
		}
		t := createdAt.Time
		if !createdAt.Valid {
			t = cellTime(nil, -1)
		}
		if err := w.ApplyPaymentFromCDC(ctx, paymentID, orderID, status, amount, t); err != nil {
			return err
		}
	}
	return rows.Err()
}

func MasterPosition(ctx context.Context, db *sql.DB) (mysql.Position, error) {
	var file string
	var pos uint32
	var doDB, ignoreDB, gtid sql.NullString
	if err := db.QueryRowContext(ctx, `SHOW MASTER STATUS`).Scan(&file, &pos, &doDB, &ignoreDB, &gtid); err != nil {
		return mysql.Position{}, err
	}
	return mysql.Position{Name: file, Pos: pos}, nil
}
