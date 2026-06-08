package flashsale

import (
	"context"

	"minimall-lab/internal/kit/errors"
	pb "minimall-protocol/gen/go/pb"
)

type FlashSaleService interface {
	CreateActivity(ctx context.Context, in CreateActivityInput) (Activity, error)
	PublishActivity(ctx context.Context, activityID string) (Activity, error)
	GetActivity(ctx context.Context, activityID string) (Activity, error)
	GetStorefrontActivity(ctx context.Context) (Activity, bool, error)
	TryReserve(ctx context.Context, in TryReserveInput) (Reservation, error)
	ConfirmReservation(ctx context.Context, reservationID string) (Reservation, error)
	CancelReservation(ctx context.Context, reservationID string) (Reservation, error)
	ValidateReservation(ctx context.Context, reservationID, userID string) (Reservation, bool, error)
}

type GRPCServer struct {
	pb.UnimplementedFlashSaleServiceServer
	svc FlashSaleService
}

func NewGRPCServer(svc FlashSaleService) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) CreateActivity(ctx context.Context, req *pb.CreateFlashSaleActivityRequest) (*pb.FlashSaleActivity, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	skus := make([]ActivitySKU, 0, len(req.Skus))
	for _, sku := range req.Skus {
		if sku == nil {
			continue
		}
		skus = append(skus, ActivitySKU{
			ProductID:       sku.ProductId,
			FlashPriceCents: sku.FlashPriceCents,
			TotalQuota:      sku.TotalQuota,
			LimitPerUser:    sku.LimitPerUser,
		})
	}
	a, err := s.svc.CreateActivity(ctx, CreateActivityInput{
		Title:     req.Title,
		StartUnix: req.StartUnix,
		EndUnix:   req.EndUnix,
		SKUs:      skus,
	})
	if err != nil {
		return nil, err
	}
	out := toPBActivity(a)
	return &out, nil
}

func (s *GRPCServer) PublishActivity(ctx context.Context, req *pb.PublishFlashSaleActivityRequest) (*pb.FlashSaleActivity, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	a, err := s.svc.PublishActivity(ctx, req.ActivityId)
	if err != nil {
		return nil, err
	}
	out := toPBActivity(a)
	return &out, nil
}

func (s *GRPCServer) GetActivity(ctx context.Context, req *pb.GetFlashSaleActivityRequest) (*pb.FlashSaleActivity, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	a, err := s.svc.GetActivity(ctx, req.ActivityId)
	if err != nil {
		return nil, err
	}
	out := toPBActivity(a)
	return &out, nil
}

func (s *GRPCServer) GetStorefrontActivity(ctx context.Context, _ *pb.GetStorefrontActivityRequest) (*pb.StorefrontActivityResponse, error) {
	a, ok, err := s.svc.GetStorefrontActivity(ctx)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &pb.StorefrontActivityResponse{Found: false}, nil
	}
	act := toPBActivity(a)
	return &pb.StorefrontActivityResponse{Found: true, Activity: &act}, nil
}

func (s *GRPCServer) TryReserve(ctx context.Context, req *pb.TryFlashSaleReserveRequest) (*pb.TryFlashSaleReserveResponse, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	res, err := s.svc.TryReserve(ctx, TryReserveInput{
		ActivityID:     req.ActivityId,
		ProductID:      req.ProductId,
		UserID:         req.UserId,
		Quantity:       req.Quantity,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	return &pb.TryFlashSaleReserveResponse{Reservation: toPBReservation(res)}, nil
}

func (s *GRPCServer) ConfirmReservation(ctx context.Context, req *pb.ConfirmFlashSaleReservationRequest) (*pb.FlashSaleReservation, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	res, err := s.svc.ConfirmReservation(ctx, req.ReservationId)
	if err != nil {
		return nil, err
	}
	return toPBReservation(res), nil
}

func (s *GRPCServer) CancelReservation(ctx context.Context, req *pb.CancelFlashSaleReservationRequest) (*pb.FlashSaleReservation, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	res, err := s.svc.CancelReservation(ctx, req.ReservationId)
	if err != nil {
		return nil, err
	}
	return toPBReservation(res), nil
}

func (s *GRPCServer) ValidateReservation(ctx context.Context, req *pb.ValidateFlashSaleReservationRequest) (*pb.ValidateFlashSaleReservationResponse, error) {
	if req == nil {
		return nil, errors.ErrBadRequestErr.Wrap("request is required")
	}
	res, ok, err := s.svc.ValidateReservation(ctx, req.ReservationId, req.UserId)
	if err != nil {
		return nil, err
	}
	return &pb.ValidateFlashSaleReservationResponse{
		Valid:       ok,
		Reservation: toPBReservation(res),
	}, nil
}

func toPBActivity(a Activity) pb.FlashSaleActivity {
	out := pb.FlashSaleActivity{
		ActivityId:  a.ActivityID,
		Title:       a.Title,
		Status:      a.Status,
		StartUnix:   a.StartAt.Unix(),
		EndUnix:     a.EndAt.Unix(),
		CreatedUnix: a.CreatedAt.Unix(),
		Skus:        make([]*pb.FlashSaleSKU, 0, len(a.SKUs)),
	}
	for _, sku := range a.SKUs {
		out.Skus = append(out.Skus, &pb.FlashSaleSKU{
			ProductId:       sku.ProductID,
			FlashPriceCents: sku.FlashPriceCents,
			TotalQuota:      sku.TotalQuota,
			LimitPerUser:    sku.LimitPerUser,
			Remaining:       sku.Remaining,
			SoldCount:       sku.SoldCount,
		})
	}
	return out
}

func toPBReservation(r Reservation) *pb.FlashSaleReservation {
	return &pb.FlashSaleReservation{
		ReservationId:   r.ReservationID,
		ActivityId:      r.ActivityID,
		ProductId:       r.ProductID,
		UserId:          r.UserID,
		Quantity:        r.Quantity,
		FlashPriceCents: r.FlashPriceCents,
		Status:          r.Status,
		ExpiresUnix:     r.ExpiresAt.Unix(),
	}
}
