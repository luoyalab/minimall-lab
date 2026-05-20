package product

import "context"

type Repository interface {
	Upsert(ctx context.Context, productID, name string, price int64) error
	Get(ctx context.Context, productID string) (name string, price int64, err error)
	List(ctx context.Context) ([]ProductItem, error)
}

type ProductItem struct {
	ProductID string `json:"productID"`
	Name      string `json:"name"`
	Price     int64  `json:"price"`
}
