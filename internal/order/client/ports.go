package client

import (
	"fmt"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/order"
)

// Ports bundles outbound gRPC adapters for order-service.
type Ports struct {
	User      order.UserPort
	Product   order.ProductPort
	Inventory order.InventoryPort
	Payment   order.PaymentPort
	FlashSale order.FlashSalePort
	Cart      order.CartPort
}

// NewPorts dials all downstream services required by the order domain.
func NewPorts(pool *kit.RPCPool) (Ports, error) {
	user, err := NewUser(pool)
	if err != nil {
		return Ports{}, fmt.Errorf("user client: %w", err)
	}
	product, err := NewProduct(pool)
	if err != nil {
		return Ports{}, fmt.Errorf("product client: %w", err)
	}
	inventory, err := NewInventory(pool)
	if err != nil {
		return Ports{}, fmt.Errorf("inventory client: %w", err)
	}
	payment, err := NewPayment(pool)
	if err != nil {
		return Ports{}, fmt.Errorf("payment client: %w", err)
	}
	flashSale, err := NewFlashSale(pool)
	if err != nil {
		return Ports{}, fmt.Errorf("flash sale client: %w", err)
	}
	cart, err := NewCart(pool)
	if err != nil {
		return Ports{}, fmt.Errorf("cart client: %w", err)
	}
	return Ports{
		User:      user,
		Product:   product,
		Inventory: inventory,
		Payment:   payment,
		FlashSale: flashSale,
		Cart:      cart,
	}, nil
}
