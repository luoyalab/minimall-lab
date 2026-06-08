// Package orchestration hosts cross-domain workflows that do not belong in api-gateway HTTP handlers.
package orchestration

import (
	"context"
	"fmt"
	"time"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

// CatalogPort creates sellable products.
type CatalogPort interface {
	CreateProduct(ctx context.Context, productID, name string, price int64) error
}

// StockPort sets initial inventory for a product.
type StockPort interface {
	SetStock(ctx context.Context, productID string, quantity int32) error
}

// FlashSalePort manages promotional activities.
type FlashSalePort interface {
	CreateActivity(ctx context.Context, in FlashActivityInput) (activityID string, err error)
	PublishActivity(ctx context.Context, activityID string) (status string, err error)
}

// FlashActivityInput is the domain input for flash sale creation.
type FlashActivityInput struct {
	Title           string
	ProductID       string
	FlashPriceCents int64
	TotalQuota      int32
	LimitPerUser    int32
	StartUnix       int64
	EndUnix         int64
}

// PublishProductRequest is the admin publish workflow input.
type PublishProductRequest struct {
	ProductID       string
	Name            string
	Price           int64
	Quantity        int32
	EnableFlash     bool
	FlashTitle      string
	FlashPriceCents int64
	TotalQuota      int32
	LimitPerUser    int32
	StartUnix       int64 // 0 = start immediately
	DurationSec     int64
}

// PublishProductResult is returned to the HTTP layer.
type PublishProductResult struct {
	ProductID    string
	Name         string
	Price        int64
	Quantity     int32
	FlashEnabled bool
	ActivityID   string
	FlashTitle   string
	FlashStatus  string
	FlashStartUnix int64
	FlashEndUnix   int64
}

// PublishProduct orchestrates product + inventory (+ optional flash sale) creation.
type PublishProduct struct {
	catalog   CatalogPort
	stock     StockPort
	flashSale FlashSalePort
}

func NewPublishProduct(catalog CatalogPort, stock StockPort, flash FlashSalePort) *PublishProduct {
	return &PublishProduct{catalog: catalog, stock: stock, flashSale: flash}
}

func (p *PublishProduct) Run(ctx context.Context, req PublishProductRequest) (*PublishProductResult, error) {
	if req.Name == "" {
		return nil, errors.ErrBadRequestErr.Wrap("name is required")
	}
	if req.ProductID == "" {
		req.ProductID = kit.NewID("prd")
	}
	if req.Price <= 0 || req.Quantity <= 0 {
		return nil, errors.ErrBadRequestErr.Wrap("price and quantity must be positive")
	}
	if err := p.catalog.CreateProduct(ctx, req.ProductID, req.Name, req.Price); err != nil {
		return nil, err
	}
	if err := p.stock.SetStock(ctx, req.ProductID, req.Quantity); err != nil {
		return nil, err
	}
	out := &PublishProductResult{
		ProductID: req.ProductID, Name: req.Name, Price: req.Price, Quantity: req.Quantity,
		FlashEnabled: req.EnableFlash,
	}
	if !req.EnableFlash {
		return out, nil
	}
	if p.flashSale == nil {
		return nil, errors.ErrBadRequestErr.Wrap("flash sale is not configured")
	}
	if req.FlashPriceCents <= 0 {
		req.FlashPriceCents = req.Price
	}
	if req.TotalQuota <= 0 {
		req.TotalQuota = req.Quantity
	}
	if req.FlashPriceCents <= 0 || req.TotalQuota <= 0 {
		return nil, errors.ErrBadRequestErr.Wrap("flashPriceCents and totalQuota must be positive when enableFlash=true")
	}
	if req.LimitPerUser <= 0 {
		req.LimitPerUser = 1
	}
	if req.FlashTitle == "" {
		req.FlashTitle = "限时秒杀"
	}
	duration := req.DurationSec
	if duration <= 0 {
		duration = 3600
	}
	start := req.StartUnix
	if start <= 0 {
		start = time.Now().Unix()
	}
	end := start + duration
	activityID, err := p.flashSale.CreateActivity(ctx, FlashActivityInput{
		Title: req.FlashTitle, ProductID: req.ProductID,
		FlashPriceCents: req.FlashPriceCents, TotalQuota: req.TotalQuota, LimitPerUser: req.LimitPerUser,
		StartUnix: start, EndUnix: end,
	})
	if err != nil {
		return nil, err
	}
	if activityID == "" {
		return nil, fmt.Errorf("flash sale activity created without activity id")
	}
	status, err := p.flashSale.PublishActivity(ctx, activityID)
	if err != nil {
		return nil, err
	}
	out.ActivityID = activityID
	out.FlashTitle = req.FlashTitle
	out.FlashStatus = status
	out.FlashStartUnix = start
	out.FlashEndUnix = end
	return out, nil
}
