package product

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"minimall-lab/internal/kit/errors"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) UpsertLegacyProduct(ctx context.Context, skuID, title, categoryID, brandID, spec string, price int64) error {
	spuID := "spu-" + skuID
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
INSERT INTO spus(spu_id, title, category_id, brand_id, status)
VALUES(?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE title = VALUES(title), category_id = VALUES(category_id), brand_id = VALUES(brand_id)`,
		spuID, title, categoryID, brandID, StatusOnSale); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO skus(sku_id, spu_id, spec, price, status)
VALUES(?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE spec = VALUES(spec), price = VALUES(price), status = VALUES(status)`,
		skuID, spuID, spec, price, StatusOnSale); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *mysqlRepo) SetSkuImageKey(ctx context.Context, skuID, objectKey string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE skus SET image_object_key = ? WHERE sku_id = ?`, objectKey, skuID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *mysqlRepo) scanSellable(row interface{ Scan(dest ...any) error }) (ProductItem, error) {
	var item ProductItem
	if err := row.Scan(
		&item.ProductID, &item.SpuID, &item.Name, &item.Spec, &item.Price, &item.Status,
		&item.CategoryID, &item.BrandID, &item.ImageObjectKey,
	); err != nil {
		return ProductItem{}, err
	}
	return item, nil
}

const sellableSelect = `
SELECT k.sku_id, k.spu_id, s.title, k.spec, k.price, k.status, s.category_id, s.brand_id, k.image_object_key
FROM skus k
JOIN spus s ON s.spu_id = k.spu_id`

func (r *mysqlRepo) GetSellable(ctx context.Context, skuID string) (ProductItem, error) {
	row := r.db.QueryRowContext(ctx, sellableSelect+` WHERE k.sku_id = ?`, skuID)
	return r.scanSellable(row)
}

func (r *mysqlRepo) ListSellable(ctx context.Context, f ListProductsFilter) ([]ProductItem, int64, error) {
	where, args := sellableWhere(f)
	var total int64
	if err := r.db.QueryRowContext(ctx, `
SELECT COUNT(1) FROM skus k JOIN spus s ON s.spu_id = k.spu_id`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (f.Page - 1) * f.PageSize
	qArgs := append(args, f.PageSize, offset)
	rows, err := r.db.QueryContext(ctx, sellableSelect+where+` ORDER BY k.created_at DESC LIMIT ? OFFSET ?`, qArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []ProductItem
	for rows.Next() {
		item, err := r.scanSellable(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func sellableWhere(f ListProductsFilter) (string, []any) {
	var parts []string
	var args []any
	if f.CategoryID != "" {
		parts = append(parts, "s.category_id = ?")
		args = append(args, f.CategoryID)
	}
	if f.BrandID != "" {
		parts = append(parts, "s.brand_id = ?")
		args = append(args, f.BrandID)
	}
	if f.Status != "" {
		parts = append(parts, "k.status = ? AND s.status = ?")
		args = append(args, f.Status, f.Status)
	}
	if len(parts) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(parts, " AND "), args
}

func (r *mysqlRepo) UpsertCategory(ctx context.Context, c Category) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO categories(category_id, name, parent_id, sort_order) VALUES(?, ?, ?, ?)
ON DUPLICATE KEY UPDATE name = VALUES(name), parent_id = VALUES(parent_id), sort_order = VALUES(sort_order)`,
		c.CategoryID, c.Name, c.ParentID, c.SortOrder)
	return err
}

func (r *mysqlRepo) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT category_id, name, parent_id, sort_order FROM categories ORDER BY sort_order, category_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.CategoryID, &c.Name, &c.ParentID, &c.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *mysqlRepo) UpsertBrand(ctx context.Context, b Brand) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO brands(brand_id, name) VALUES(?, ?) ON DUPLICATE KEY UPDATE name = VALUES(name)`,
		b.BrandID, b.Name)
	return err
}

func (r *mysqlRepo) ListBrands(ctx context.Context) ([]Brand, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT brand_id, name FROM brands ORDER BY brand_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Brand
	for rows.Next() {
		var b Brand
		if err := rows.Scan(&b.BrandID, &b.Name); err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, rows.Err()
}

func (r *mysqlRepo) CreateSpu(ctx context.Context, s Spu) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO spus(spu_id, title, category_id, brand_id, description, status, image_object_key)
VALUES(?, ?, ?, ?, ?, ?, ?)`,
		s.SpuID, s.Title, s.CategoryID, s.BrandID, s.Description, s.Status, s.ImageObjectKey)
	if err != nil && strings.Contains(err.Error(), "Duplicate entry") {
		return errors.ErrConflictErr.Wrap("spu already exists")
	}
	return err
}

func (r *mysqlRepo) GetSpu(ctx context.Context, spuID string) (Spu, error) {
	var s Spu
	err := r.db.QueryRowContext(ctx, `
SELECT spu_id, title, category_id, brand_id, COALESCE(description, ''), status, image_object_key, created_at
FROM spus WHERE spu_id = ?`, spuID).Scan(
		&s.SpuID, &s.Title, &s.CategoryID, &s.BrandID, &s.Description, &s.Status, &s.ImageObjectKey, &s.CreatedAt,
	)
	return s, err
}

func (r *mysqlRepo) ListSpus(ctx context.Context, f ListSpusFilter) ([]Spu, int64, error) {
	where, args := spuWhere(f)
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM spus`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (f.Page - 1) * f.PageSize
	qArgs := append(args, f.PageSize, offset)
	rows, err := r.db.QueryContext(ctx, `
SELECT spu_id, title, category_id, brand_id, COALESCE(description, ''), status, image_object_key, created_at
FROM spus`+where+` ORDER BY created_at DESC LIMIT ? OFFSET ?`, qArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []Spu
	for rows.Next() {
		var s Spu
		if err := rows.Scan(&s.SpuID, &s.Title, &s.CategoryID, &s.BrandID, &s.Description, &s.Status, &s.ImageObjectKey, &s.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, s)
	}
	return items, total, rows.Err()
}

func spuWhere(f ListSpusFilter) (string, []any) {
	var parts []string
	var args []any
	if f.CategoryID != "" {
		parts = append(parts, "category_id = ?")
		args = append(args, f.CategoryID)
	}
	if f.BrandID != "" {
		parts = append(parts, "brand_id = ?")
		args = append(args, f.BrandID)
	}
	if f.Status != "" {
		parts = append(parts, "status = ?")
		args = append(args, f.Status)
	}
	if len(parts) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(parts, " AND "), args
}

func (r *mysqlRepo) SetSpuImageKey(ctx context.Context, spuID, objectKey string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE spus SET image_object_key = ? WHERE spu_id = ?`, objectKey, spuID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *mysqlRepo) CreateSku(ctx context.Context, s Sku) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO skus(sku_id, spu_id, spec, price, status, image_object_key) VALUES(?, ?, ?, ?, ?, ?)`,
		s.SkuID, s.SpuID, s.Spec, s.Price, s.Status, s.ImageObjectKey)
	if err != nil && strings.Contains(err.Error(), "Duplicate entry") {
		return errors.ErrConflictErr.Wrap("sku already exists")
	}
	return err
}

func (r *mysqlRepo) GetSku(ctx context.Context, skuID string) (Sku, error) {
	var s Sku
	err := r.db.QueryRowContext(ctx, `
SELECT k.sku_id, k.spu_id, k.spec, k.price, k.status, k.image_object_key, sp.title
FROM skus k JOIN spus sp ON sp.spu_id = k.spu_id WHERE k.sku_id = ?`, skuID).Scan(
		&s.SkuID, &s.SpuID, &s.Spec, &s.Price, &s.Status, &s.ImageObjectKey, &s.Title,
	)
	return s, err
}

func (r *mysqlRepo) ListSkusBySpu(ctx context.Context, spuID string) ([]Sku, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT k.sku_id, k.spu_id, k.spec, k.price, k.status, k.image_object_key, sp.title
FROM skus k JOIN spus sp ON sp.spu_id = k.spu_id WHERE k.spu_id = ? ORDER BY k.created_at`, spuID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Sku
	for rows.Next() {
		var s Sku
		if err := rows.Scan(&s.SkuID, &s.SpuID, &s.Spec, &s.Price, &s.Status, &s.ImageObjectKey, &s.Title); err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	return items, rows.Err()
}

func (r *mysqlRepo) UpdateSkuStatus(ctx context.Context, skuID, status string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE skus SET status = ? WHERE sku_id = ?`, status, skuID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func displayName(title, spec string) string {
	if spec == "" || spec == "默认" {
		return title
	}
	return fmt.Sprintf("%s (%s)", title, spec)
}
