package rating

import (
	"context"

	"minimall-lab/internal/kit/errors"
	pb "minimall-protocol/gen/go/pb"
)

type GRPCServer struct {
	pb.UnimplementedRatingServiceServer
	svc *Service
}

func NewGRPCServer(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) CreateRating(ctx context.Context, req *pb.CreateRatingRequest) (*pb.CreateRatingResponse, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	r, err := s.svc.CreateRating(ctx, CreateRatingInput{
		OrderID:   req.OrderId,
		ProductID: req.ProductId,
		UserID:    req.UserId,
		Stars:     req.Stars,
		Content:   req.Content,
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateRatingResponse{Rating: toPBRating(r)}, nil
}

func (s *GRPCServer) GetRating(ctx context.Context, req *pb.GetRatingRequest) (*pb.GetRatingResponse, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	r, err := s.svc.GetRating(ctx, req.RatingId)
	if err != nil {
		return nil, err
	}
	return &pb.GetRatingResponse{Rating: toPBRating(r)}, nil
}

func (s *GRPCServer) ListProductRatings(ctx context.Context, req *pb.ListProductRatingsQuery) (*pb.ListProductRatingsResponse, error) {
	if req == nil {
		req = &pb.ListProductRatingsQuery{}
	}
	q, err := NormalizeProductRatingsQuery(req)
	if err != nil {
		return nil, errors.ErrBadRequestErr.Wrap(err.Error())
	}

	items, total, avgStars, err := s.svc.ListProductRatings(ctx, ListProductRatingsInput{
		ProductID: q.ProductID,
		Page:      q.Page,
		PageSize:  q.PageSize,
	})
	if err != nil {
		return nil, err
	}

	out := &pb.ListProductRatingsResponse{
		Total:     total,
		AvgStars:  avgStars,
		Page:      int32(q.Page),
		PageSize:  int32(q.PageSize),
		Ratings:   make([]*pb.Rating, 0, len(items)),
	}
	for _, item := range items {
		out.Ratings = append(out.Ratings, toPBRating(item))
	}
	return out, nil
}

func (s *GRPCServer) CreateRatingReply(ctx context.Context, req *pb.CreateRatingReplyRequest) (*pb.CreateRatingReplyResponse, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	reply, err := s.svc.CreateRatingReply(ctx, CreateRatingReplyInput{
		RatingID:      req.RatingId,
		ParentReplyID: req.ParentReplyId,
		UserID:        req.UserId,
		Content:       req.Content,
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateRatingReplyResponse{Reply: toPBReply(reply)}, nil
}

func (s *GRPCServer) ListRatingReplies(ctx context.Context, req *pb.ListRatingRepliesQuery) (*pb.ListRatingRepliesResponse, error) {
	if req == nil {
		req = &pb.ListRatingRepliesQuery{}
	}
	q, err := NormalizeRatingRepliesQuery(req)
	if err != nil {
		return nil, errors.ErrBadRequestErr.Wrap(err.Error())
	}

	items, total, err := s.svc.ListRatingReplies(ctx, ListRatingRepliesInput{
		RatingID: q.RatingID,
	})
	if err != nil {
		return nil, err
	}

	out := &pb.ListRatingRepliesResponse{
		Replies: make([]*pb.RatingReply, 0, len(items)),
		Total:   total,
	}
	for _, item := range items {
		out.Replies = append(out.Replies, toPBReply(item))
	}
	return out, nil
}

