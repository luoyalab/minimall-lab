package client

import (
	"context"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/order"
	pb "minimall-protocol/gen/go/pb"
)

type User struct {
	users pb.UserServiceClient
}

func NewUser(pool *kit.RPCPool) (User, error) {
	conn, err := pool.Conn(context.Background(), kit.ServiceUser)
	if err != nil {
		return User{}, err
	}
	return User{users: pb.NewUserServiceClient(conn)}, nil
}

func (c User) GetUser(ctx context.Context, userID string) error {
	_, err := c.users.GetUser(ctx, &pb.GetUserRequest{UserId: userID})
	return err
}

type Product struct {
	products pb.ProductServiceClient
}

func NewProduct(pool *kit.RPCPool) (Product, error) {
	conn, err := pool.Conn(context.Background(), kit.ServiceProduct)
	if err != nil {
		return Product{}, err
	}
	return Product{products: pb.NewProductServiceClient(conn)}, nil
}

func (c Product) GetProduct(ctx context.Context, productID string) (order.ProductQuote, error) {
	p, err := c.products.GetProduct(ctx, &pb.GetProductRequest{ProductId: productID})
	if err != nil {
		return order.ProductQuote{}, err
	}
	return order.ProductQuote{ID: p.GetProductId(), Price: p.GetPrice(), Status: p.GetStatus()}, nil
}

type Inventory struct {
	inventory pb.InventoryServiceClient
}

func NewInventory(pool *kit.RPCPool) (Inventory, error) {
	conn, err := pool.Conn(context.Background(), kit.ServiceInventory)
	if err != nil {
		return Inventory{}, err
	}
	return Inventory{inventory: pb.NewInventoryServiceClient(conn)}, nil
}

func (c Inventory) DeductStock(ctx context.Context, productID string, quantity int32) error {
	_, err := c.inventory.DeductStock(ctx, &pb.StockMutationRequest{ProductId: productID, Quantity: quantity})
	return err
}

func (c Inventory) RollbackStock(ctx context.Context, productID string, quantity int32) error {
	_, err := c.inventory.RollbackStock(ctx, &pb.StockMutationRequest{ProductId: productID, Quantity: quantity})
	return err
}

type Payment struct {
	payments pb.PaymentServiceClient
}

func NewPayment(pool *kit.RPCPool) (Payment, error) {
	conn, err := pool.Conn(context.Background(), kit.ServicePayment)
	if err != nil {
		return Payment{}, err
	}
	return Payment{payments: pb.NewPaymentServiceClient(conn)}, nil
}

func (c Payment) CreatePayment(ctx context.Context, orderID string, amount int64, idempotencyKey string) (*pb.Payment, error) {
	return c.payments.CreatePayment(ctx, &pb.CreatePaymentRequest{OrderId: orderID, Amount: amount, IdempotencyKey: idempotencyKey})
}

type FlashSale struct {
	flash pb.FlashSaleServiceClient
}

func NewFlashSale(pool *kit.RPCPool) (FlashSale, error) {
	conn, err := pool.Conn(context.Background(), kit.ServiceFlashSale)
	if err != nil {
		return FlashSale{}, err
	}
	return FlashSale{flash: pb.NewFlashSaleServiceClient(conn)}, nil
}

func (c FlashSale) ValidateReservation(ctx context.Context, reservationID, userID string) (*pb.ValidateFlashSaleReservationResponse, error) {
	return c.flash.ValidateReservation(ctx, &pb.ValidateFlashSaleReservationRequest{
		ReservationId: reservationID,
		UserId:        userID,
	})
}

func (c FlashSale) ConfirmReservation(ctx context.Context, reservationID string) error {
	_, err := c.flash.ConfirmReservation(ctx, &pb.ConfirmFlashSaleReservationRequest{
		ReservationId: reservationID,
	})
	return err
}

func (c FlashSale) CancelReservation(ctx context.Context, reservationID string) error {
	_, err := c.flash.CancelReservation(ctx, &pb.CancelFlashSaleReservationRequest{
		ReservationId: reservationID,
	})
	return err
}

type Cart struct {
	users pb.UserServiceClient
}

func NewCart(pool *kit.RPCPool) (Cart, error) {
	conn, err := pool.Conn(context.Background(), kit.ServiceUser)
	if err != nil {
		return Cart{}, err
	}
	return Cart{users: pb.NewUserServiceClient(conn)}, nil
}

func (c Cart) ClearCart(ctx context.Context, userID string) error {
	_, err := c.users.ClearCart(ctx, &pb.ClearCartRequest{UserId: userID})
	return err
}
