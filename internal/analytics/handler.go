package analytics

import (
	"context"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Overview(ctx context.Context, _ map[string]any) (map[string]any, error) {
	return h.svc.Overview(ctx)
}
