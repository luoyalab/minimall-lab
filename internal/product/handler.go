package product

import (
	"context"

	"minimall-lab/internal/kit"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) CreateProduct(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.CreateProduct(ctx, kit.String(in["productID"]), kit.String(in["name"]), kit.Int64(in["price"]))
}

func (h *Handler) GetProduct(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.GetProduct(ctx, kit.String(in["productID"]))
}

func (h *Handler) ListProducts(ctx context.Context, _ map[string]any) (map[string]any, error) {
	return h.svc.ListProducts(ctx)
}
