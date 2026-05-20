package user

import (
	"context"

	"minimall-lab/internal/kit"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) CreateUser(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.CreateUser(ctx, kit.String(in["userID"]), kit.String(in["nickname"]))
}

func (h *Handler) GetUser(ctx context.Context, in map[string]any) (map[string]any, error) {
	return h.svc.GetUser(ctx, kit.String(in["userID"]))
}
