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
	return &pb.User{UserId: u.UserID, Nickname: u.Nickname, Username: u.Username}, nil
}

func (s *GRPCServer) RegisterUser(ctx context.Context, req *pb.RegisterUserRequest) (*pb.User, error) {
	u, err := s.svc.Register(ctx, req.Username, req.Password, req.Nickname)
	if err != nil {
		return nil, err
	}
	return &pb.User{UserId: u.UserID, Nickname: u.Nickname, Username: u.Username}, nil
}

func (s *GRPCServer) LoginUser(ctx context.Context, req *pb.LoginUserRequest) (*pb.LoginUserResponse, error) {
	u, err := s.svc.Login(ctx, req.Username, req.Password)
	if err != nil {
		return nil, err
	}
	return &pb.LoginUserResponse{UserId: u.UserID, Nickname: u.Nickname, Username: u.Username}, nil
}

func toPBCartItems(items []CartItem) []*pb.CartItem {
	out := make([]*pb.CartItem, 0, len(items))
	for _, item := range items {
		out = append(out, &pb.CartItem{
			ProductId: item.ProductID, ProductName: item.ProductName,
			PriceCents: item.PriceCents, Quantity: item.Quantity,
		})
	}
	return out
}

func (s *GRPCServer) GetCart(ctx context.Context, req *pb.GetCartRequest) (*pb.GetCartResponse, error) {
	items, err := s.svc.GetCart(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return &pb.GetCartResponse{Items: toPBCartItems(items)}, nil
}

func (s *GRPCServer) AddCartItem(ctx context.Context, req *pb.AddCartItemRequest) (*pb.GetCartResponse, error) {
	items, err := s.svc.AddCartItem(ctx, req.UserId, req.ProductId, req.ProductName, req.PriceCents, req.Quantity)
	if err != nil {
		return nil, err
	}
	return &pb.GetCartResponse{Items: toPBCartItems(items)}, nil
}

func (s *GRPCServer) UpdateCartItem(ctx context.Context, req *pb.UpdateCartItemRequest) (*pb.GetCartResponse, error) {
	items, err := s.svc.UpdateCartItem(ctx, req.UserId, req.ProductId, req.Quantity)
	if err != nil {
		return nil, err
	}
	return &pb.GetCartResponse{Items: toPBCartItems(items)}, nil
}

func (s *GRPCServer) RemoveCartItem(ctx context.Context, req *pb.RemoveCartItemRequest) (*pb.GetCartResponse, error) {
	items, err := s.svc.RemoveCartItem(ctx, req.UserId, req.ProductId)
	if err != nil {
		return nil, err
	}
	return &pb.GetCartResponse{Items: toPBCartItems(items)}, nil
}

func (s *GRPCServer) ClearCart(ctx context.Context, req *pb.ClearCartRequest) (*pb.GetCartResponse, error) {
	items, err := s.svc.ClearCart(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return &pb.GetCartResponse{Items: toPBCartItems(items)}, nil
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