package order

import (
	"context"

	pb "minimall-protocol/gen/go/pb"
)

// Outbound ports — application layer depends on interfaces, adapters live in order/client.

type UserPort interface {
	GetUser(ctx context.Context, userID string) error
}

// ProductQuote is the order domain view of a catalog line (decoupled from protobuf).
type ProductQuote struct {
	ID     string
	Price  int64
	Status string
}

type ProductPort interface {
	GetProduct(ctx context.Context, productID string) (ProductQuote, error)
}

type InventoryPort interface {
	DeductStock(ctx context.Context, productID string, quantity int32) error
	RollbackStock(ctx context.Context, productID string, quantity int32) error
}

type PaymentPort interface {
	CreatePayment(ctx context.Context, orderID string, amount int64, idempotencyKey string) (*pb.Payment, error)
}

type FlashSalePort interface {
	ValidateReservation(ctx context.Context, reservationID, userID string) (*pb.ValidateFlashSaleReservationResponse, error)
	ConfirmReservation(ctx context.Context, reservationID string) error
	CancelReservation(ctx context.Context, reservationID string) error
}

// CartPort clears the buyer cart after a successful order (optional downstream).
type CartPort interface {
	ClearCart(ctx context.Context, userID string) error
}
