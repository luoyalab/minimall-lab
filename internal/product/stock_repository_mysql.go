package product

import (
	"context"
	"database/sql"

	"minimall-lab/internal/kit/errors"
)

type stockMySQLRepo struct{ db *sql.DB }

func NewStockMySQLRepository(db *sql.DB) StockRepository {
	return &stockMySQLRepo{db: db}
}

func (r *stockMySQLRepo) SetStock(ctx context.Context, productID string, quantity int) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO inventory(product_id, quantity) VALUES(?, ?) ON DUPLICATE KEY UPDATE quantity = VALUES(quantity)`, productID, quantity)
	return err
}

func (r *stockMySQLRepo) GetStock(ctx context.Context, productID string) (int, error) {
	var qty int
	err := r.db.QueryRowContext(ctx, `SELECT quantity FROM inventory WHERE product_id = ?`, productID).Scan(&qty)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return qty, err
}

func (r *stockMySQLRepo) DeductStock(ctx context.Context, productID string, quantity int) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	var current int
	if err := tx.QueryRowContext(ctx, `SELECT quantity FROM inventory WHERE product_id = ? FOR UPDATE`, productID).Scan(&current); err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	if current < quantity {
		_ = tx.Rollback()
		return 0, errors.ErrInsufficientStock.Wrap("insufficient stock", "productID", productID, "need", quantity, "have", current)
	}
	current -= quantity
	if _, err := tx.ExecContext(ctx, `UPDATE inventory SET quantity = ? WHERE product_id = ?`, current, productID); err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	return current, tx.Commit()
}

func (r *stockMySQLRepo) RollbackStock(ctx context.Context, productID string, quantity int) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO inventory(product_id, quantity) VALUES(?, ?) ON DUPLICATE KEY UPDATE quantity = quantity + VALUES(quantity)`, productID, quantity)
	return err
}
