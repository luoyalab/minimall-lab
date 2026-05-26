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

func (r *mysqlRepo) SetImageKey(ctx context.Context, productID, objectKey string) error {
	res, err := r.db.Exec(`UPDATE products SET image_object_key = ? WHERE product_id = ?`, objectKey, productID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *mysqlRepo) Get(ctx context.Context, productID string) (ProductItem, error) {
	var item ProductItem
	err := r.db.QueryRow(`SELECT name, price, image_object_key FROM products WHERE product_id = ?`, productID).
		Scan(&item.Name, &item.Price, &item.ImageObjectKey)
	if err != nil {
		return ProductItem{}, err
	}
	item.ProductID = productID
	return item, nil
}

func (r *mysqlRepo) List(ctx context.Context) ([]ProductItem, error) {
	rows, err := r.db.Query(`SELECT product_id, name, price, image_object_key FROM products ORDER BY product_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []ProductItem
	for rows.Next() {
		var item ProductItem
		if err := rows.Scan(&item.ProductID, &item.Name, &item.Price, &item.ImageObjectKey); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
