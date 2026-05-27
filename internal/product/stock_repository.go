package product

import "context"

type StockRepository interface {
	SetStock(ctx context.Context, productID string, quantity int) error
	GetStock(ctx context.Context, productID string) (int, error)
	DeductStock(ctx context.Context, productID string, quantity int) (int, error)
	RollbackStock(ctx context.Context, productID string, quantity int) error
}
