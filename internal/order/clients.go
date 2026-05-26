package order

import (
	"context"

	"minimall-lab/internal/kit"
)

type userClient struct{ cli kit.ServiceClient }

func NewUserClient(cli kit.ServiceClient) UserClient { return &userClient{cli: cli} }
func (c *userClient) GetUser(ctx context.Context, userID string) error {
	_, err := c.cli.Call(ctx, kit.ServiceUser, "GetUser", map[string]any{"userID": userID})
	return err
}

type productClient struct{ cli kit.ServiceClient }

func NewProductClient(cli kit.ServiceClient) ProductClient { return &productClient{cli: cli} }
func (c *productClient) GetProduct(ctx context.Context, productID string) (map[string]any, error) {
	return c.cli.Call(ctx, kit.ServiceProduct, "GetProduct", map[string]any{"productID": productID})
}

type inventoryClient struct{ cli kit.ServiceClient }

func NewInventoryClient(cli kit.ServiceClient) InventoryClient { return &inventoryClient{cli: cli} }
func (c *inventoryClient) DeductStock(ctx context.Context, productID string, quantity int) error {
	_, err := c.cli.Call(ctx, kit.ServiceInventory, "DeductStock", map[string]any{"productID": productID, "quantity": quantity})
	return err
}
func (c *inventoryClient) RollbackStock(ctx context.Context, productID string, quantity int) error {
	_, err := c.cli.Call(ctx, kit.ServiceInventory, "RollbackStock", map[string]any{"productID": productID, "quantity": quantity})
	return err
}

type paymentClient struct{ cli kit.ServiceClient }

func NewPaymentClient(cli kit.ServiceClient) PaymentClient { return &paymentClient{cli: cli} }
func (c *paymentClient) CreatePayment(ctx context.Context, orderID string, amount int64) (map[string]any, error) {
	return c.cli.Call(ctx, kit.ServicePayment, "CreatePayment", map[string]any{"orderID": orderID, "amount": amount})
}
