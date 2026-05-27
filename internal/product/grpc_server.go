package product

import (
	"context"

	pb "minimall-protocol/gen/go/pb"
)

type GRPCServer struct {
	pb.UnimplementedProductServiceServer
	svc   *Service
	stock *StockService
}

func NewGRPCServer(svc *Service, stock *StockService) *GRPCServer {
	return &GRPCServer{svc: svc, stock: stock}
}

func toPB(p ProductItem) *pb.Product {
	return &pb.Product{
		ProductId: p.ProductID,
		Name:      p.Name,
		Price:     p.Price,
		ImageUrl:  p.ImageURL,
	}
}

func (s *GRPCServer) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.Product, error) {
	p, err := s.svc.CreateProduct(ctx, req.ProductId, req.Name, req.Price)
	if err != nil {
		return nil, err
	}
	return toPB(p), nil
}

func (s *GRPCServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	p, err := s.svc.GetProduct(ctx, req.ProductId)
	if err != nil {
		return nil, err
	}
	return toPB(p), nil
}

func (s *GRPCServer) ListProducts(ctx context.Context, _ *pb.Empty) (*pb.ListProductsResponse, error) {
	items, err := s.svc.ListProducts(ctx)
	if err != nil {
		return nil, err
	}
	resp := &pb.ListProductsResponse{}
	for _, item := range items {
		resp.Products = append(resp.Products, toPB(item))
	}
	return resp, nil
}

func (s *GRPCServer) GetImageUploadURL(ctx context.Context, req *pb.GetProductRequest) (*pb.ImageUploadURL, error) {
	uploadURL, objectKey, err := s.svc.IssueImageUploadURL(ctx, req.ProductId)
	if err != nil {
		return nil, err
	}
	return &pb.ImageUploadURL{UploadUrl: uploadURL, ObjectKey: objectKey}, nil
}

func (s *GRPCServer) ConfirmProductImage(ctx context.Context, req *pb.ConfirmProductImageRequest) (*pb.Product, error) {
	p, err := s.svc.ConfirmProductImage(ctx, req.ProductId, req.ObjectKey)
	if err != nil {
		return nil, err
	}
	return toPB(p), nil
}

func stockPB(st Stock) *pb.StockResponse {
	return &pb.StockResponse{ProductId: st.ProductID, Quantity: int32(st.Quantity)}
}

func (s *GRPCServer) SetStock(ctx context.Context, req *pb.SetStockRequest) (*pb.StockResponse, error) {
	st, err := s.stock.SetStock(ctx, req.ProductId, int(req.Quantity))
	if err != nil {
		return nil, err
	}
	return stockPB(st), nil
}

func (s *GRPCServer) GetStock(ctx context.Context, req *pb.GetStockRequest) (*pb.StockResponse, error) {
	st, err := s.stock.GetStock(ctx, req.ProductId)
	if err != nil {
		return nil, err
	}
	return stockPB(st), nil
}

func (s *GRPCServer) DeductStock(ctx context.Context, req *pb.StockMutationRequest) (*pb.StockResponse, error) {
	st, err := s.stock.DeductStock(ctx, req.ProductId, int(req.Quantity))
	if err != nil {
		return nil, err
	}
	return stockPB(st), nil
}

func (s *GRPCServer) RollbackStock(ctx context.Context, req *pb.StockMutationRequest) (*pb.StockResponse, error) {
	if err := s.stock.RollbackStock(ctx, req.ProductId, int(req.Quantity)); err != nil {
		return nil, err
	}
	return &pb.StockResponse{ProductId: req.ProductId}, nil
}
