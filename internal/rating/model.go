package rating

import (
	"fmt"
	"strings"
	"time"

	pb "minimall-protocol/gen/go/pb"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type Rating struct {
	RatingID  string
	OrderID   string
	ProductID string
	UserID    string
	Stars     int32
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RatingReply struct {
	ReplyID       string
	RatingID      string
	ParentReplyID string
	UserID        string
	Content       string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Children      []RatingReply
}

type ProductRatingsQuery struct {
	ProductID string
	Page      int
	PageSize  int
}

type RatingRepliesQuery struct {
	RatingID string
}

func NormalizeProductRatingsQuery(in *pb.ListProductRatingsQuery) (ProductRatingsQuery, error) {
	if in == nil {
		in = &pb.ListProductRatingsQuery{}
	}
	q := ProductRatingsQuery{
		ProductID: strings.TrimSpace(in.ProductId),
		Page:      int(in.Page),
		PageSize:  int(in.PageSize),
	}
	if q.ProductID == "" {
		return ProductRatingsQuery{}, fmt.Errorf("product_id is required")
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = defaultPageSize
	}
	if q.PageSize > maxPageSize {
		q.PageSize = maxPageSize
	}
	return q, nil
}

func NormalizeRatingRepliesQuery(in *pb.ListRatingRepliesQuery) (RatingRepliesQuery, error) {
	if in == nil {
		in = &pb.ListRatingRepliesQuery{}
	}
	q := RatingRepliesQuery{
		RatingID: strings.TrimSpace(in.RatingId),
	}
	if q.RatingID == "" {
		return RatingRepliesQuery{}, fmt.Errorf("rating_id is required")
	}
	return q, nil
}

func toPBRating(r Rating) *pb.Rating {
	return &pb.Rating{
		RatingId:     r.RatingID,
		OrderId:      r.OrderID,
		ProductId:    r.ProductID,
		UserId:       r.UserID,
		Stars:        r.Stars,
		Content:      r.Content,
		CreatedAtUnix: r.CreatedAt.Unix(),
		UpdatedAtUnix: r.UpdatedAt.Unix(),
	}
}

func toPBReply(r RatingReply) *pb.RatingReply {
	out := &pb.RatingReply{
		ReplyId:        r.ReplyID,
		RatingId:       r.RatingID,
		ParentReplyId:  r.ParentReplyID,
		UserId:         r.UserID,
		Content:        r.Content,
		CreatedAtUnix:  r.CreatedAt.Unix(),
		UpdatedAtUnix:  r.UpdatedAt.Unix(),
	}
	if len(r.Children) > 0 {
		out.Children = make([]*pb.RatingReply, 0, len(r.Children))
		for _, child := range r.Children {
			out.Children = append(out.Children, toPBReply(child))
		}
	}
	return out
}

