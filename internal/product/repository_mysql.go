package product

import (
	"context"
	"database/sql"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) Upsert(ctx context.Context, productID, name string, price int64) error {
	_, err := r.db.Exec(`INSERT INTO products(product_id, name, price) VALUES(?, ?, ?) ON DUPLICATE KEY UPDATE name = VALUES(name), price = VALUES(price)`, productID, name, price)
	return err
}

func (r *mysqlRepo) Get(ctx context.Context, productID string) (string, int64, error) {
	var name string
	var price int64
	err := r.db.QueryRow(`SELECT name, price FROM products WHERE product_id = ?`, productID).Scan(&name, &price)
	return name, price, err
}

func (r *mysqlRepo) List(ctx context.Context) ([]ProductItem, error) {
	rows, err := r.db.Query(`SELECT product_id, name, price FROM products ORDER BY product_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []ProductItem
	for rows.Next() {
		var item ProductItem
		if err := rows.Scan(&item.ProductID, &item.Name, &item.Price); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
