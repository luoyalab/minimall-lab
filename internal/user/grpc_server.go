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

func toPBAddress(a Address) *pb.Address {
	return &pb.Address{
		AddressId:   a.AddressID,
		UserId:      a.UserID,
		ContactName: a.ContactName,
		Phone:       a.Phone,
		Region:      a.Region,
		Detail:      a.Detail,
		IsDefault:   a.IsDefault,
	}
}

func (s *GRPCServer) ListUserAddresses(ctx context.Context, req *pb.ListUserAddressesRequest) (*pb.ListUserAddressesResponse, error) {
	items, err := s.svc.ListAddresses(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	out := &pb.ListUserAddressesResponse{}
	for _, a := range items {
		out.Addresses = append(out.Addresses, toPBAddress(a))
	}
	return out, nil
}

func (s *GRPCServer) CreateUserAddress(ctx context.Context, req *pb.CreateUserAddressRequest) (*pb.Address, error) {
	a, err := s.svc.CreateAddress(ctx, req.UserId, req.ContactName, req.Phone, req.Region, req.Detail, req.SetDefault)
	if err != nil {
		return nil, err
	}
	return toPBAddress(a), nil
}

func (s *GRPCServer) DeleteUserAddress(ctx context.Context, req *pb.DeleteUserAddressRequest) (*pb.EmptyUser, error) {
	if err := s.svc.DeleteAddress(ctx, req.UserId, req.AddressId); err != nil {
		return nil, err
	}
	return &pb.EmptyUser{}, nil
}

func (s *GRPCServer) SetDefaultAddress(ctx context.Context, req *pb.SetDefaultAddressRequest) (*pb.EmptyUser, error) {
	if err := s.svc.SetDefaultAddress(ctx, req.UserId, req.AddressId); err != nil {
		return nil, err
	}
	return &pb.EmptyUser{}, nil
}