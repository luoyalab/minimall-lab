package product

import "context"

type Repository interface {
	Upsert(ctx context.Context, productID, name string, price int64) error
	SetImageKey(ctx context.Context, productID, objectKey string) error
	Get(ctx context.Context, productID string) (ProductItem, error)
	List(ctx context.Context) ([]ProductItem, error)
}

type ProductItem struct {
	ProductID      string `json:"productID"`
	Name           string `json:"name"`
	Price          int64  `json:"price"`
	ImageObjectKey string `json:"imageObjectKey,omitempty"`
	ImageURL       string `json:"imageURL,omitempty"`
}
