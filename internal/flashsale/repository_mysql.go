package flashsale

import (
	"context"
	"database/sql"
	"time"

	"minimall-lab/internal/kit/errors"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) CreateActivity(ctx context.Context, a Activity) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
INSERT INTO flash_activities (activity_id, title, status, start_at, end_at)
VALUES (?, ?, ?, ?, ?)
`, a.ActivityID, a.Title, StatusDraft, a.StartAt, a.EndAt)
	if err != nil {
		return err
	}
	for _, sku := range a.SKUs {
		limit := sku.LimitPerUser
		if limit <= 0 {
			limit = 1
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO flash_activity_skus (activity_id, product_id, flash_price_cents, total_quota, limit_per_user)
VALUES (?, ?, ?, ?, ?)
`, a.ActivityID, sku.ProductID, sku.FlashPriceCents, sku.TotalQuota, limit)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *mysqlRepo) GetActivity(ctx context.Context, activityID string) (Activity, error) {
	var a Activity
	err := r.db.QueryRowContext(ctx, `
SELECT activity_id, title, status, start_at, end_at, created_at
FROM flash_activities WHERE activity_id = ?
`, activityID).Scan(&a.ActivityID, &a.Title, &a.Status, &a.StartAt, &a.EndAt, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return Activity{}, errors.ErrNotFoundErr.Wrap("activity not found")
	}
	if err != nil {
		return Activity{}, err
	}

	rows, err := r.db.QueryContext(ctx, `
SELECT activity_id, product_id, flash_price_cents, total_quota, sold_count, limit_per_user
FROM flash_activity_skus WHERE activity_id = ?
`, activityID)
	if err != nil {
		return Activity{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var sku ActivitySKU
		if err := rows.Scan(&sku.ActivityID, &sku.ProductID, &sku.FlashPriceCents, &sku.TotalQuota, &sku.SoldCount, &sku.LimitPerUser); err != nil {
			return Activity{}, err
		}
		a.SKUs = append(a.SKUs, sku)
	}
	return a, rows.Err()
}

func (r *mysqlRepo) PublishActivity(ctx context.Context, activityID string) error {
	res, err := r.db.ExecContext(ctx, `
UPDATE flash_activities SET status = ? WHERE activity_id = ? AND status = ?
`, StatusPublished, activityID, StatusDraft)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		a, err := r.GetActivity(ctx, activityID)
		if err != nil {
			return err
		}
		if a.Status == StatusPublished {
			return nil
		}
		return errors.ErrConflictErr.Wrap("activity not in draft state")
	}
	return nil
}

func (r *mysqlRepo) SetStorefrontActivity(ctx context.Context, activityID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE flash_activities SET is_storefront = 0 WHERE is_storefront = 1`); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `
UPDATE flash_activities SET is_storefront = 1 WHERE activity_id = ? AND status = ?
`, activityID, StatusPublished)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.ErrNotFoundErr.Wrap("published activity not found")
	}
	return tx.Commit()
}

func (r *mysqlRepo) GetStorefrontActivity(ctx context.Context) (Activity, bool, error) {
	var a Activity
	err := r.db.QueryRowContext(ctx, `
SELECT activity_id, title, status, start_at, end_at, created_at
FROM flash_activities
WHERE is_storefront = 1 AND status = ?
LIMIT 1
`, StatusPublished).Scan(&a.ActivityID, &a.Title, &a.Status, &a.StartAt, &a.EndAt, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return Activity{}, false, nil
	}
	if err != nil {
		return Activity{}, false, err
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT activity_id, product_id, flash_price_cents, total_quota, sold_count, limit_per_user
FROM flash_activity_skus WHERE activity_id = ?
`, a.ActivityID)
	if err != nil {
		return Activity{}, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var sku ActivitySKU
		if err := rows.Scan(&sku.ActivityID, &sku.ProductID, &sku.FlashPriceCents, &sku.TotalQuota, &sku.SoldCount, &sku.LimitPerUser); err != nil {
			return Activity{}, false, err
		}
		a.SKUs = append(a.SKUs, sku)
	}
	if err := rows.Err(); err != nil {
		return Activity{}, false, err
	}
	return a, true, nil
}

func (r *mysqlRepo) GetSKU(ctx context.Context, activityID, productID string) (ActivitySKU, error) {
	var sku ActivitySKU
	err := r.db.QueryRowContext(ctx, `
SELECT activity_id, product_id, flash_price_cents, total_quota, sold_count, limit_per_user
FROM flash_activity_skus WHERE activity_id = ? AND product_id = ?
`, activityID, productID).Scan(
		&sku.ActivityID, &sku.ProductID, &sku.FlashPriceCents, &sku.TotalQuota, &sku.SoldCount, &sku.LimitPerUser,
	)
	if err == sql.ErrNoRows {
		return ActivitySKU{}, errors.ErrNotFoundErr.Wrap("sku not in activity")
	}
	return sku, err
}

func (r *mysqlRepo) IncrSoldCount(ctx context.Context, activityID, productID string, qty int32) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE flash_activity_skus SET sold_count = sold_count + ? WHERE activity_id = ? AND product_id = ?
`, qty, activityID, productID)
	return err
}

func (r *mysqlRepo) DecrSoldCount(ctx context.Context, activityID, productID string, qty int32) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE flash_activity_skus SET sold_count = GREATEST(0, sold_count - ?) WHERE activity_id = ? AND product_id = ?
`, qty, activityID, productID)
	return err
}

func (r *mysqlRepo) CreateReservation(ctx context.Context, res Reservation) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO flash_reservations (
  reservation_id, activity_id, product_id, user_id, quantity,
  flash_price_cents, status, idempotency_key, expires_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`, res.ReservationID, res.ActivityID, res.ProductID, res.UserID, res.Quantity,
		res.FlashPriceCents, res.Status, res.IdempotencyKey, res.ExpiresAt)
	if err != nil {
		return errors.ErrConflictErr.Wrap("duplicate idempotency key")
	}
	return nil
}

func (r *mysqlRepo) GetReservation(ctx context.Context, reservationID string) (Reservation, error) {
	var res Reservation
	err := r.db.QueryRowContext(ctx, `
SELECT reservation_id, activity_id, product_id, user_id, quantity, flash_price_cents,
       status, idempotency_key, expires_at, created_at
FROM flash_reservations WHERE reservation_id = ?
`, reservationID).Scan(
		&res.ReservationID, &res.ActivityID, &res.ProductID, &res.UserID, &res.Quantity,
		&res.FlashPriceCents, &res.Status, &res.IdempotencyKey, &res.ExpiresAt, &res.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return Reservation{}, errors.ErrNotFoundErr.Wrap("reservation not found")
	}
	return res, err
}

func (r *mysqlRepo) GetReservationByIdempotency(ctx context.Context, key string) (Reservation, error) {
	var res Reservation
	err := r.db.QueryRowContext(ctx, `
SELECT reservation_id, activity_id, product_id, user_id, quantity, flash_price_cents,
       status, idempotency_key, expires_at, created_at
FROM flash_reservations WHERE idempotency_key = ?
`, key).Scan(
		&res.ReservationID, &res.ActivityID, &res.ProductID, &res.UserID, &res.Quantity,
		&res.FlashPriceCents, &res.Status, &res.IdempotencyKey, &res.ExpiresAt, &res.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return Reservation{}, errors.ErrNotFoundErr.Wrap("reservation not found")
	}
	return res, err
}

func (r *mysqlRepo) GetActiveUserReservation(ctx context.Context, activityID, productID, userID string) (Reservation, error) {
	var res Reservation
	err := r.db.QueryRowContext(ctx, `
SELECT reservation_id, activity_id, product_id, user_id, quantity, flash_price_cents,
       status, idempotency_key, expires_at, created_at
FROM flash_reservations
WHERE activity_id = ? AND product_id = ? AND user_id = ?
  AND status = ? AND expires_at > ?
ORDER BY created_at DESC
LIMIT 1
`, activityID, productID, userID, ResStatusReserved, time.Now().UTC()).Scan(
		&res.ReservationID, &res.ActivityID, &res.ProductID, &res.UserID, &res.Quantity,
		&res.FlashPriceCents, &res.Status, &res.IdempotencyKey, &res.ExpiresAt, &res.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return Reservation{}, errors.ErrNotFoundErr.Wrap("no active reservation")
	}
	return res, err
}

func (r *mysqlRepo) ListStaleReservations(ctx context.Context, now time.Time) ([]Reservation, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT reservation_id, activity_id, product_id, user_id, quantity, flash_price_cents,
       status, idempotency_key, expires_at, created_at
FROM flash_reservations
WHERE status = ? AND expires_at < ?
`, ResStatusReserved, now.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Reservation
	for rows.Next() {
		var res Reservation
		if err := rows.Scan(
			&res.ReservationID, &res.ActivityID, &res.ProductID, &res.UserID, &res.Quantity,
			&res.FlashPriceCents, &res.Status, &res.IdempotencyKey, &res.ExpiresAt, &res.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, rows.Err()
}

func (r *mysqlRepo) UpdateReservationStatus(ctx context.Context, reservationID, status string) error {
	res, err := r.db.ExecContext(ctx, `
UPDATE flash_reservations SET status = ? WHERE reservation_id = ?
`, status, reservationID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.ErrNotFoundErr.Wrap("reservation not found")
	}
	return nil
}

func (r *mysqlRepo) ExpireStaleReservations(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
UPDATE flash_reservations SET status = ? WHERE status = ? AND expires_at < ?
`, ResStatusExpired, ResStatusReserved, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
