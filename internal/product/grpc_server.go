package product

import (
	"context"

	pb "minimall-protocol/gen/go/pb"
)

type GRPCServer struct {
	pb.UnimplementedProductServiceServer
	svc *Service
}

func NewGRPCServer(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.Product, error) {
	p, err := s.svc.CreateProduct(ctx, req.ProductId, req.Name, req.Price)
	if err != nil {
		return nil, err
	}
	return &pb.Product{ProductId: p.ProductID, Name: p.Name, Price: p.Price}, nil
}

func (s *GRPCServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	p, err := s.svc.GetProduct(ctx, req.ProductId)
	if err != nil {
		return nil, err
	}
	return &pb.Product{ProductId: p.ProductID, Name: p.Name, Price: p.Price}, nil
}

func (s *GRPCServer) ListProducts(ctx context.Context, _ *pb.Empty) (*pb.ListProductsResponse, error) {
	items, err := s.svc.ListProducts(ctx)
	if err != nil {
		return nil, err
	}
	resp := &pb.ListProductsResponse{}
	for _, item := range items {
		resp.Products = append(resp.Products, &pb.Product{
			ProductId: item.ProductID,
			Name:      item.Name,
			Price:     item.Price,
		})
	}
	return resp, nil
}
