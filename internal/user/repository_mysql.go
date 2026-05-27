package user

import (
	"context"
	"database/sql"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) Upsert(ctx context.Context, userID, nickname string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO users(user_id, nickname) VALUES(?, ?) ON DUPLICATE KEY UPDATE nickname = VALUES(nickname)`, userID, nickname)
	return err
}

func (r *mysqlRepo) Get(ctx context.Context, userID string) (string, error) {
	var nickname string
	err := r.db.QueryRowContext(ctx, `SELECT nickname FROM users WHERE user_id = ?`, userID).Scan(&nickname)
	return nickname, err
}

func (r *mysqlRepo) ListAddresses(ctx context.Context, userID string) ([]Address, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT address_id, contact_name, phone, region, detail, is_default
FROM addresses WHERE user_id = ? ORDER BY is_default DESC, created_at DESC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Address
	for rows.Next() {
		var a Address
		var def int
		if err := rows.Scan(&a.AddressID, &a.ContactName, &a.Phone, &a.Region, &a.Detail, &def); err != nil {
			return nil, err
		}
		a.UserID = userID
		a.IsDefault = def != 0
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *mysqlRepo) CreateAddress(ctx context.Context, a Address, setDefault bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if setDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE addresses SET is_default = 0 WHERE user_id = ?`, a.UserID); err != nil {
			return err
		}
	}
	def := 0
	if setDefault {
		def = 1
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO addresses(address_id, user_id, contact_name, phone, region, detail, is_default)
VALUES(?, ?, ?, ?, ?, ?, ?)`,
		a.AddressID, a.UserID, a.ContactName, a.Phone, a.Region, a.Detail, def)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *mysqlRepo) DeleteAddress(ctx context.Context, userID, addressID string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM addresses WHERE user_id = ? AND address_id = ?`, userID, addressID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *mysqlRepo) SetDefaultAddress(ctx context.Context, userID, addressID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `UPDATE addresses SET is_default = 0 WHERE user_id = ?`, userID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE addresses SET is_default = 1 WHERE user_id = ? AND address_id = ?`, userID, addressID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}