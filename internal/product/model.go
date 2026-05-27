package product

import (
	"fmt"
	"strings"
	"time"

	pb "minimall-protocol/gen/go/pb"
)

const (
	StatusOnSale  = "ON_SALE"
	StatusOffSale = "OFF_SALE"

	defaultPageSize = 20
	maxPageSize     = 100
)

type Category struct {
	CategoryID string
	Name       string
	ParentID   string
	SortOrder  int
}

type Brand struct {
	BrandID string
	Name    string
}

type Spu struct {
	SpuID          string
	Title          string
	CategoryID     string
	BrandID        string
	Description    string
	Status         string
	ImageObjectKey string
	ImageURL       string
	CreatedAt      time.Time
}

type Sku struct {
	SkuID          string
	SpuID          string
	Spec           string
	Price          int64
	Status         string
	ImageObjectKey string
	ImageURL       string
	Title          string // from SPU
}

// ProductItem is the legacy sellable view (product_id == sku_id).
type ProductItem struct {
	ProductID      string
	Name           string
	Price          int64
	Spec           string
	Status         string
	SpuID          string
	CategoryID     string
	BrandID        string
	ImageObjectKey string
	ImageURL       string
}

type ListProductsFilter struct {
	CategoryID string
	BrandID    string
	Status     string
	Page       int
	PageSize   int
}

type ListSpusFilter struct {
	CategoryID string
	BrandID    string
	Status     string
	Page       int
	PageSize   int
}

func NormalizeListProductsQuery(in *pb.ListProductsQuery) (ListProductsFilter, error) {
	if in == nil {
		in = &pb.ListProductsQuery{}
	}
	f := ListProductsFilter{
		CategoryID: strings.TrimSpace(in.CategoryId),
		BrandID:    strings.TrimSpace(in.BrandId),
		Status:     strings.TrimSpace(in.Status),
		Page:       int(in.Page),
		PageSize:   int(in.PageSize),
	}
	if f.Status == "" {
		f.Status = StatusOnSale
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize <= 0 {
		f.PageSize = defaultPageSize
	}
	if f.PageSize > maxPageSize {
		f.PageSize = maxPageSize
	}
	return f, nil
}

func NormalizeSpuQuery(in *pb.SpuQuery) (ListSpusFilter, error) {
	if in == nil {
		in = &pb.SpuQuery{}
	}
	f := ListSpusFilter{
		CategoryID: strings.TrimSpace(in.CategoryId),
		BrandID:    strings.TrimSpace(in.BrandId),
		Status:     strings.TrimSpace(in.Status),
		Page:       int(in.Page),
		PageSize:   int(in.PageSize),
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize <= 0 {
		f.PageSize = defaultPageSize
	}
	if f.PageSize > maxPageSize {
		f.PageSize = maxPageSize
	}
	return f, nil
}

func validateStatus(status string) error {
	switch status {
	case "", StatusOnSale, StatusOffSale:
		return nil
	default:
		return fmt.Errorf("invalid status: %s", status)
	}
}

func toPBProduct(p ProductItem) *pb.Product {
	return &pb.Product{
		ProductId:  p.ProductID,
		Name:       p.Name,
		Price:      p.Price,
		ImageUrl:   p.ImageURL,
		SpuId:      p.SpuID,
		CategoryId: p.CategoryID,
		BrandId:    p.BrandID,
		Status:     p.Status,
		Spec:       p.Spec,
	}
}

func toPBCategory(c Category) *pb.Category {
	return &pb.Category{
		CategoryId: c.CategoryID,
		Name:       c.Name,
		ParentId:   c.ParentID,
		SortOrder:  int32(c.SortOrder),
	}
}

func toPBBrand(b Brand) *pb.Brand {
	return &pb.Brand{BrandId: b.BrandID, Name: b.Name}
}

func toPBSpu(s Spu) *pb.Spu {
	return &pb.Spu{
		SpuId:         s.SpuID,
		Title:         s.Title,
		CategoryId:    s.CategoryID,
		BrandId:       s.BrandID,
		Description:   s.Description,
		Status:        s.Status,
		ImageUrl:      s.ImageURL,
		CreatedAtUnix: s.CreatedAt.Unix(),
	}
}

func toPBSku(s Sku) *pb.Sku {
	return &pb.Sku{
		SkuId:    s.SkuID,
		SpuId:    s.SpuID,
		Spec:     s.Spec,
		Price:    s.Price,
		Status:   s.Status,
		ImageUrl: s.ImageURL,
		Title:    s.Title,
	}
}
