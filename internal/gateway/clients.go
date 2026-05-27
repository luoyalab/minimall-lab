package gateway

import (
	"context"

	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

// Clients holds typed gRPC stubs resolved through service discovery.
type Clients struct {
	User      pb.UserServiceClient
	Product   pb.ProductServiceClient
	Inventory pb.InventoryServiceClient
	Order     pb.OrderServiceClient
	Payment   pb.PaymentServiceClient
	Analytics pb.AnalyticsServiceClient
	Rating    pb.RatingServiceClient
	FlashSale pb.FlashSaleServiceClient
}

func NewClients(ctx context.Context, pool *kit.RPCPool) (*Clients, error) {
	userConn, err := pool.Conn(ctx, kit.ServiceUser)
	if err != nil {
		return nil, err
	}
	productConn, err := pool.Conn(ctx, kit.ServiceProduct)
	if err != nil {
		return nil, err
	}
	inventoryConn, err := pool.Conn(ctx, kit.ServiceInventory)
	if err != nil {
		return nil, err
	}
	orderConn, err := pool.Conn(ctx, kit.ServiceOrder)
	if err != nil {
		return nil, err
	}
	payConn, err := pool.Conn(ctx, kit.ServicePayment)
	if err != nil {
		return nil, err
	}
	analyticsConn, err := pool.Conn(ctx, kit.ServiceAnalytics)
	if err != nil {
		return nil, err
	}
	ratingConn, err := pool.Conn(ctx, kit.ServiceRating)
	if err != nil {
		return nil, err
	}
	flashConn, err := pool.Conn(ctx, kit.ServiceFlashSale)
	if err != nil {
		return nil, err
	}
	return &Clients{
		User:      pb.NewUserServiceClient(userConn),
		Product:   pb.NewProductServiceClient(productConn),
		Inventory: pb.NewInventoryServiceClient(inventoryConn),
		Order:     pb.NewOrderServiceClient(orderConn),
		Payment:   pb.NewPaymentServiceClient(payConn),
		Analytics: pb.NewAnalyticsServiceClient(analyticsConn),
		Rating:    pb.NewRatingServiceClient(ratingConn),
		FlashSale: pb.NewFlashSaleServiceClient(flashConn),
	}, nil
}
