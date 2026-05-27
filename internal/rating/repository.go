package rating

import (
	"context"
	"time"
)

type Repository interface {
	// IsPurchased returns true if the (userID, orderID, productID) represents a paid order item.
	IsPurchased(ctx context.Context, userID, orderID, productID string) (bool, error)

	// HasPurchasedProduct returns true if user has at least one paid order item for the product.
	HasPurchasedProduct(ctx context.Context, userID, productID string) (bool, error)

	GetRating(ctx context.Context, ratingID string) (Rating, error)

	CreateRating(ctx context.Context, r Rating) (Rating, error)

	ListProductRatings(ctx context.Context, productID string, page, pageSize int) (items []Rating, total int64, avgStars float64, err error)

	GetReply(ctx context.Context, replyID string) (RatingReply, error)

	CreateReply(ctx context.Context, reply RatingReply) (RatingReply, error)

	ListAllReplies(ctx context.Context, ratingID string) ([]RatingReply, error)
}

// withTimes is a small helper for normalizing timestamps.
func withTimes(t time.Time) time.Time { return t.UTC() }

