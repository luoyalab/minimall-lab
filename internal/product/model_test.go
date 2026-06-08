package product

import (
	"testing"

	pb "minimall-protocol/gen/go/pb"
)

func TestNormalizeListProductsQuery_DefaultsAndCaps(t *testing.T) {
	f, err := NormalizeListProductsQuery(&pb.ListProductsQuery{Page: 0, PageSize: 999})
	if err != nil {
		t.Fatal(err)
	}
	if f.Page != 1 {
		t.Fatalf("page=%d", f.Page)
	}
	if f.PageSize != maxPageSize {
		t.Fatalf("pageSize=%d", f.PageSize)
	}
	if f.Status != StatusOnSale {
		t.Fatalf("status=%s", f.Status)
	}
}

func TestNormalizeSpuQuery_Defaults(t *testing.T) {
	f, err := NormalizeSpuQuery(&pb.SpuQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if f.Page != 1 || f.PageSize != defaultPageSize {
		t.Fatalf("unexpected pagination: page=%d size=%d", f.Page, f.PageSize)
	}
}

func TestValidateStatus(t *testing.T) {
	if err := validateStatus(StatusOnSale); err != nil {
		t.Fatalf("expected valid status: %v", err)
	}
	if err := validateStatus("BROKEN"); err == nil {
		t.Fatal("expected invalid status error")
	}
}

func TestToPBMappings(t *testing.T) {
	p := toPBProduct(ProductItem{ProductID: "prd_1", Name: "N", Price: 100, Spec: "S", Status: StatusOnSale})
	if p.ProductId != "prd_1" || p.Price != 100 {
		t.Fatalf("unexpected product mapping: %+v", p)
	}
	spu := toPBSpu(Spu{SpuID: "spu_1", Title: "T", Status: StatusOnSale})
	if spu.SpuId != "spu_1" || spu.Title != "T" {
		t.Fatalf("unexpected spu mapping: %+v", spu)
	}
	sku := toPBSku(Sku{SkuID: "sku_1", SpuID: "spu_1", Price: 99, Status: StatusOffSale})
	if sku.SkuId != "sku_1" || sku.Status != StatusOffSale {
		t.Fatalf("unexpected sku mapping: %+v", sku)
	}
}

