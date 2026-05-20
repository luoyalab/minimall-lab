package inventory

import (
	"context"

	"minimall-lab/internal/kit"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) SetStock(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.SetStock(ctx, kit.String(in["productID"]), kit.Int(in["quantity"]))
}

func (h *Handler) GetStock(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.GetStock(ctx, kit.String(in["productID"]))
}

func (h *Handler) DeductStock(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.DeductStock(ctx, kit.String(in["productID"]), kit.Int(in["quantity"]))
}

func (h *Handler) RollbackStock(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.RollbackStock(ctx, kit.String(in["productID"]), kit.Int(in["quantity"]))
}
