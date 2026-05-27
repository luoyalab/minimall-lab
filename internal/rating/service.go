package rating

import (
	"context"
	"database/sql"
	"log/slog"
	"strings"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

type Service struct {
	repo    Repository
	metrics *Metrics
	logger  *slog.Logger
}

func NewService(repo Repository, metrics *Metrics) *Service {
	return &Service{
		repo:    repo,
		metrics: metrics,
		logger:  slog.Default(),
	}
}

type CreateRatingInput struct {
	OrderID   string
	ProductID string
	UserID    string
	Stars     int32
	Content   string
}

func (s *Service) CreateRating(ctx context.Context, in CreateRatingInput) (Rating, error) {
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.ProductID = strings.TrimSpace(in.ProductID)
	in.UserID = strings.TrimSpace(in.UserID)
	in.Content = strings.TrimSpace(in.Content)

	if in.OrderID == "" || in.ProductID == "" || in.UserID == "" {
		return Rating{}, errors.ErrBadRequestErr.Wrap("order_id/product_id/user_id is required")
	}
	if in.Stars < 1 || in.Stars > 5 {
		return Rating{}, errors.ErrBadRequestErr.Wrap("stars must be between 1 and 5")
	}

	purchased, err := s.repo.IsPurchased(ctx, in.UserID, in.OrderID, in.ProductID)
	if err != nil {
		return Rating{}, err
	}
	if !purchased {
		return Rating{}, errors.ErrBadRequestErr.Wrap("order not paid for product")
	}

	r := Rating{
		RatingID:  kit.NewID("rat"),
		OrderID:   in.OrderID,
		ProductID: in.ProductID,
		UserID:    in.UserID,
		Stars:     in.Stars,
		Content:   in.Content,
	}

	out, err := s.repo.CreateRating(ctx, r)
	if err != nil {
		return Rating{}, err
	}
	s.metrics.Record("create_rating", "success")
	return out, nil
}

func (s *Service) GetRating(ctx context.Context, ratingID string) (Rating, error) {
	ratingID = strings.TrimSpace(ratingID)
	if ratingID == "" {
		return Rating{}, errors.ErrBadRequestErr.Wrap("rating_id is required")
	}

	m, err := s.repo.GetRating(ctx, ratingID)
	if err != nil {
		if err == sql.ErrNoRows {
			return Rating{}, errors.ErrNotFoundErr.Wrap("rating not found")
		}
		return Rating{}, err
	}
	return m, nil
}

type ListProductRatingsInput struct {
	ProductID string
	Page      int
	PageSize  int
}

func (s *Service) ListProductRatings(ctx context.Context, in ListProductRatingsInput) ([]Rating, int64, float64, error) {
	if in.ProductID == "" {
		return nil, 0, 0, errors.ErrBadRequestErr.Wrap("product_id is required")
	}
	items, total, avgStars, err := s.repo.ListProductRatings(ctx, in.ProductID, in.Page, in.PageSize)
	if err != nil {
		return nil, 0, 0, err
	}
	return items, total, avgStars, nil
}

type CreateRatingReplyInput struct {
	RatingID      string
	ParentReplyID string
	UserID        string
	Content       string
}

func (s *Service) CreateRatingReply(ctx context.Context, in CreateRatingReplyInput) (RatingReply, error) {
	in.RatingID = strings.TrimSpace(in.RatingID)
	in.ParentReplyID = strings.TrimSpace(in.ParentReplyID)
	in.UserID = strings.TrimSpace(in.UserID)
	in.Content = strings.TrimSpace(in.Content)

	if in.RatingID == "" || in.UserID == "" || in.Content == "" {
		return RatingReply{}, errors.ErrBadRequestErr.Wrap("rating_id/user_id/content is required")
	}

	rating, err := s.repo.GetRating(ctx, in.RatingID)
	if err != nil {
		if err == sql.ErrNoRows {
			return RatingReply{}, errors.ErrNotFoundErr.Wrap("rating not found")
		}
		return RatingReply{}, err
	}

	if in.ParentReplyID != "" {
		parent, err := s.repo.GetReply(ctx, in.ParentReplyID)
		if err != nil {
			if err == sql.ErrNoRows {
				return RatingReply{}, errors.ErrNotFoundErr.Wrap("parent reply not found")
			}
			return RatingReply{}, err
		}
		if parent.RatingID != rating.RatingID {
			return RatingReply{}, errors.ErrBadRequestErr.Wrap("parent reply belongs to another rating")
		}
	}

	purchased, err := s.repo.HasPurchasedProduct(ctx, in.UserID, rating.ProductID)
	if err != nil {
		return RatingReply{}, err
	}
	if !purchased {
		return RatingReply{}, errors.ErrBadRequestErr.Wrap("user not purchased product")
	}

	reply := RatingReply{
		ReplyID:       kit.NewID("rpl"),
		RatingID:      rating.RatingID,
		ParentReplyID: in.ParentReplyID,
		UserID:        in.UserID,
		Content:       in.Content,
	}

	out, err := s.repo.CreateReply(ctx, reply)
	if err != nil {
		return RatingReply{}, err
	}
	s.metrics.Record("create_reply", "success")
	return out, nil
}

type ListRatingRepliesInput struct {
	RatingID string
}

func (s *Service) ListRatingReplies(ctx context.Context, in ListRatingRepliesInput) ([]RatingReply, int64, error) {
	if in.RatingID == "" {
		return nil, 0, errors.ErrBadRequestErr.Wrap("rating_id is required")
	}
	flat, err := s.repo.ListAllReplies(ctx, in.RatingID)
	if err != nil {
		return nil, 0, err
	}
	tree := BuildReplyTree(flat)
	return tree, int64(len(flat)), nil
}

