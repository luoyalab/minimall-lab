package gateway

import (
	"context"

	"minimall-lab/internal/orchestration"
	pb "minimall-protocol/gen/go/pb"
)

// grpcCatalog implements orchestration.CatalogPort.
type grpcCatalog struct {
	client pb.ProductServiceClient
}

func (a grpcCatalog) CreateProduct(ctx context.Context, productID, name string, price int64) error {
	_, err := a.client.CreateProduct(ctx, &pb.CreateProductRequest{
		ProductId: productID, Name: name, Price: price,
	})
	return err
}

// grpcStock implements orchestration.StockPort.
type grpcStock struct {
	client pb.InventoryServiceClient
}

func (a grpcStock) SetStock(ctx context.Context, productID string, quantity int32) error {
	_, err := a.client.SetStock(ctx, &pb.SetStockRequest{ProductId: productID, Quantity: quantity})
	return err
}

// grpcFlashSale implements orchestration.FlashSalePort.
type grpcFlashSale struct {
	client pb.FlashSaleServiceClient
}

func (a grpcFlashSale) CreateActivity(ctx context.Context, in orchestration.FlashActivityInput) (string, error) {
	created, err := a.client.CreateActivity(ctx, &pb.CreateFlashSaleActivityRequest{
		Title: in.Title, StartUnix: in.StartUnix, EndUnix: in.EndUnix,
		Skus: []*pb.FlashSaleSKU{{
			ProductId: in.ProductID, FlashPriceCents: in.FlashPriceCents,
			TotalQuota: in.TotalQuota, LimitPerUser: in.LimitPerUser,
		}},
	})
	if err != nil {
		return "", err
	}
	return created.GetActivityId(), nil
}

func (a grpcFlashSale) PublishActivity(ctx context.Context, activityID string) (string, error) {
	published, err := a.client.PublishActivity(ctx, &pb.PublishFlashSaleActivityRequest{ActivityId: activityID})
	if err != nil {
		return "", err
	}
	return published.GetStatus(), nil
}

func newPublishProductOrchestrator(clients *Clients) *orchestration.PublishProduct {
	return orchestration.NewPublishProduct(
		grpcCatalog{client: clients.Product},
		grpcStock{client: clients.Inventory},
		grpcFlashSale{client: clients.FlashSale},
	)
}
