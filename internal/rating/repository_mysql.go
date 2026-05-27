package rating

import (
	"context"
	"database/sql"
	"strings"

	"minimall-lab/internal/kit/errors"
)

type mysqlRepo struct{ db *sql.DB }

func NewMySQLRepository(db *sql.DB) Repository { return &mysqlRepo{db: db} }

func (r *mysqlRepo) IsPurchased(ctx context.Context, userID, orderID, productID string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
SELECT COUNT(1)
FROM order_read_model o
JOIN order_item_read_model i ON i.order_id = o.order_id
WHERE o.order_id = ?
  AND o.user_id = ?
  AND o.status = 'PAID'
  AND i.product_id = ?
`, orderID, userID, productID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *mysqlRepo) HasPurchasedProduct(ctx context.Context, userID, productID string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
SELECT COUNT(1)
FROM order_read_model o
JOIN order_item_read_model i ON i.order_id = o.order_id
WHERE o.user_id = ?
  AND o.status = 'PAID'
  AND i.product_id = ?
`, userID, productID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *mysqlRepo) GetRating(ctx context.Context, ratingID string) (Rating, error) {
	var m Rating
	err := r.db.QueryRowContext(ctx, `
SELECT rating_id, order_id, product_id, user_id, stars, content, created_at, updated_at
FROM product_ratings
WHERE rating_id = ?
`, ratingID).Scan(
		&m.RatingID, &m.OrderID, &m.ProductID, &m.UserID, &m.Stars, &m.Content, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return Rating{}, err
	}
	return m, nil
}

func (r *mysqlRepo) CreateRating(ctx context.Context, rr Rating) (Rating, error) {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO product_ratings(rating_id, order_id, product_id, user_id, stars, content)
VALUES(?, ?, ?, ?, ?, ?)
`, rr.RatingID, rr.OrderID, rr.ProductID, rr.UserID, rr.Stars, rr.Content)
	if err != nil {
		// Unique constraint: (order_id, product_id)
		if strings.Contains(err.Error(), "Duplicate entry") {
			return Rating{}, errors.ErrConflictErr.Wrap("rating already exists")
		}
		return Rating{}, err
	}
	return rr, nil
}

func (r *mysqlRepo) ListProductRatings(ctx context.Context, productID string, page, pageSize int) ([]Rating, int64, float64, error) {
	offset := (page - 1) * pageSize

	var total int64
	if err := r.db.QueryRowContext(ctx, `
SELECT COUNT(1)
FROM product_ratings
WHERE product_id = ?
`, productID).Scan(&total); err != nil {
		return nil, 0, 0, err
	}

	var avgStars float64
	if err := r.db.QueryRowContext(ctx, `
SELECT COALESCE(AVG(stars), 0)
FROM product_ratings
WHERE product_id = ?
`, productID).Scan(&avgStars); err != nil {
		return nil, 0, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
SELECT rating_id, order_id, product_id, user_id, stars, content, created_at, updated_at
FROM product_ratings
WHERE product_id = ?
ORDER BY created_at DESC
LIMIT ? OFFSET ?
`, productID, pageSize, offset)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	items := make([]Rating, 0, pageSize)
	for rows.Next() {
		var m Rating
		if err := rows.Scan(
			&m.RatingID, &m.OrderID, &m.ProductID, &m.UserID, &m.Stars, &m.Content, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, 0, 0, err
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, err
	}
	return items, total, avgStars, nil
}

func (r *mysqlRepo) GetReply(ctx context.Context, replyID string) (RatingReply, error) {
	var m RatingReply
	var parent sql.NullString
	err := r.db.QueryRowContext(ctx, `
SELECT reply_id, rating_id, parent_reply_id, user_id, content, created_at, updated_at
FROM rating_replies
WHERE reply_id = ?
`, replyID).Scan(
		&m.ReplyID, &m.RatingID, &parent, &m.UserID, &m.Content, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return RatingReply{}, err
	}
	if parent.Valid {
		m.ParentReplyID = parent.String
	}
	return m, nil
}

func (r *mysqlRepo) CreateReply(ctx context.Context, rr RatingReply) (RatingReply, error) {
	var parent any
	if rr.ParentReplyID != "" {
		parent = rr.ParentReplyID
	}
	_, err := r.db.ExecContext(ctx, `
INSERT INTO rating_replies(reply_id, rating_id, parent_reply_id, user_id, content)
VALUES(?, ?, ?, ?, ?)
`, rr.ReplyID, rr.RatingID, parent, rr.UserID, rr.Content)
	if err != nil {
		return RatingReply{}, err
	}
	return rr, nil
}

func (r *mysqlRepo) ListAllReplies(ctx context.Context, ratingID string) ([]RatingReply, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT reply_id, rating_id, parent_reply_id, user_id, content, created_at, updated_at
FROM rating_replies
WHERE rating_id = ?
ORDER BY created_at ASC
`, ratingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]RatingReply, 0)
	for rows.Next() {
		var m RatingReply
		var parent sql.NullString
		if err := rows.Scan(
			&m.ReplyID, &m.RatingID, &parent, &m.UserID, &m.Content, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if parent.Valid {
			m.ParentReplyID = parent.String
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

