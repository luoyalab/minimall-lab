package payment

import (
	"context"

	"minimall-lab/internal/kit"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) CreatePayment(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.CreatePayment(ctx, kit.String(in["orderID"]), kit.Int64(in["amount"]))
}

func (h *Handler) PayOrder(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.PayOrder(ctx, kit.String(in["orderID"]))
}

func (h *Handler) GetPayment(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.GetPayment(ctx, kit.String(in["paymentID"]))
}
