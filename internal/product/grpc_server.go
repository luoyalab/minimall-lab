package product

import (
	"context"

	"minimall-lab/internal/kit/errors"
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
	p, err := s.svc.CreateProduct(ctx, req.ProductId, req.Name, req.Price, req.CategoryId, req.BrandId, req.Spec)
	if err != nil {
		return nil, err
	}
	return toPBProduct(p), nil
}

func (s *GRPCServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	p, err := s.svc.GetProduct(ctx, req.ProductId)
	if err != nil {
		return nil, err
	}
	return toPBProduct(p), nil
}

func (s *GRPCServer) ListProducts(ctx context.Context, req *pb.ListProductsQuery) (*pb.ListProductsResponse, error) {
	f, err := NormalizeListProductsQuery(req)
	if err != nil {
		return nil, errors.ErrBadRequestErr.Wrap(err.Error())
	}
	items, total, err := s.svc.ListProducts(ctx, f)
	if err != nil {
		return nil, err
	}
	out := &pb.ListProductsResponse{Total: total, Page: int32(f.Page), PageSize: int32(f.PageSize)}
	for _, item := range items {
		out.Products = append(out.Products, toPBProduct(item))
	}
	return out, nil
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
	return toPBProduct(p), nil
}

func (s *GRPCServer) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) (*pb.Category, error) {
	c, err := s.svc.CreateCategory(ctx, req.CategoryId, req.Name, req.ParentId, int(req.SortOrder))
	if err != nil {
		return nil, err
	}
	return toPBCategory(c), nil
}

func (s *GRPCServer) ListCategories(ctx context.Context, _ *pb.Empty) (*pb.ListCategoriesResponse, error) {
	items, err := s.svc.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	out := &pb.ListCategoriesResponse{}
	for _, c := range items {
		out.Categories = append(out.Categories, toPBCategory(c))
	}
	return out, nil
}

func (s *GRPCServer) CreateBrand(ctx context.Context, req *pb.CreateBrandRequest) (*pb.Brand, error) {
	b, err := s.svc.CreateBrand(ctx, req.BrandId, req.Name)
	if err != nil {
		return nil, err
	}
	return toPBBrand(b), nil
}

func (s *GRPCServer) ListBrands(ctx context.Context, _ *pb.Empty) (*pb.ListBrandsResponse, error) {
	items, err := s.svc.ListBrands(ctx)
	if err != nil {
		return nil, err
	}
	out := &pb.ListBrandsResponse{}
	for _, b := range items {
		out.Brands = append(out.Brands, toPBBrand(b))
	}
	return out, nil
}

func (s *GRPCServer) CreateSpu(ctx context.Context, req *pb.CreateSpuRequest) (*pb.Spu, error) {
	spu, err := s.svc.CreateSpu(ctx, req.SpuId, req.Title, req.CategoryId, req.BrandId, req.Description, req.Status)
	if err != nil {
		return nil, err
	}
	return toPBSpu(spu), nil
}

func (s *GRPCServer) GetSpu(ctx context.Context, req *pb.GetSpuRequest) (*pb.Spu, error) {
	spu, err := s.svc.GetSpu(ctx, req.SpuId)
	if err != nil {
		return nil, err
	}
	return toPBSpu(spu), nil
}

func (s *GRPCServer) ListSpus(ctx context.Context, req *pb.SpuQuery) (*pb.ListSpusResponse, error) {
	f, err := NormalizeSpuQuery(req)
	if err != nil {
		return nil, errors.ErrBadRequestErr.Wrap(err.Error())
	}
	items, total, err := s.svc.ListSpus(ctx, f)
	if err != nil {
		return nil, err
	}
	out := &pb.ListSpusResponse{Total: total, Page: int32(f.Page), PageSize: int32(f.PageSize)}
	for _, spu := range items {
		out.Spus = append(out.Spus, toPBSpu(spu))
	}
	return out, nil
}

func (s *GRPCServer) CreateSku(ctx context.Context, req *pb.CreateSkuRequest) (*pb.Sku, error) {
	sku, err := s.svc.CreateSku(ctx, req.SkuId, req.SpuId, req.Spec, req.Price, req.Status)
	if err != nil {
		return nil, err
	}
	return toPBSku(sku), nil
}

func (s *GRPCServer) GetSku(ctx context.Context, req *pb.GetSkuRequest) (*pb.Sku, error) {
	sku, err := s.svc.GetSku(ctx, req.SkuId)
	if err != nil {
		return nil, err
	}
	return toPBSku(sku), nil
}

func (s *GRPCServer) ListSkusBySpu(ctx context.Context, req *pb.ListSkusBySpuRequest) (*pb.ListSkusResponse, error) {
	items, err := s.svc.ListSkusBySpu(ctx, req.SpuId)
	if err != nil {
		return nil, err
	}
	out := &pb.ListSkusResponse{}
	for _, sku := range items {
		out.Skus = append(out.Skus, toPBSku(sku))
	}
	return out, nil
}

func (s *GRPCServer) UpdateSkuStatus(ctx context.Context, req *pb.UpdateSkuStatusRequest) (*pb.Sku, error) {
	sku, err := s.svc.UpdateSkuStatus(ctx, req.SkuId, req.Status)
	if err != nil {
		return nil, err
	}
	return toPBSku(sku), nil
}
