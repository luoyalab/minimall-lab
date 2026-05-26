package user

import (
	"context"

	pb "minimall-protocol/gen/go/pb"
)

type GRPCServer struct {
	pb.UnimplementedUserServiceServer
	svc *Service
}

func NewGRPCServer(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	u, err := s.svc.CreateUser(ctx, req.UserId, req.Nickname)
	if err != nil {
		return nil, err
	}
	return &pb.User{UserId: u.UserID, Nickname: u.Nickname}, nil
}

func (s *GRPCServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	u, err := s.svc.GetUser(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return &pb.User{UserId: u.UserID, Nickname: u.Nickname}, nil
}
