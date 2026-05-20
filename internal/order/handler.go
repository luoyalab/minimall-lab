package order

import (
	"context"

	"minimall-lab/internal/kit"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateOrder(ctx context.Context, in map[string]any) (map[string]any, error) {
	req := CreateOrderReq{
		UserID: kit.String(in["userID"]),
	}
	rawItems, _ := in["items"].([]any)
	for _, raw := range rawItems {
		item := raw.(map[string]any)
		req.Items = append(req.Items, OrderItemInput{
			ProductID: kit.String(item["productID"]),
			Quantity:  kit.Int(item["quantity"]),
		})
	}
	resp, err := h.svc.CreateOrder(ctx, req)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"orderID": resp.OrderID,
		"userID":  resp.UserID,
		"amount":  resp.Amount,
		"status":  resp.Status,
		"items":   resp.Items,
		"payment": resp.Payment,
	}, nil
}

func (h *Handler) GetOrder(ctx context.Context, in map[string]any) (map[string]any, error) {
	orderID := kit.String(in["orderID"])
	order, items, err := h.svc.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	var rawItems []any
	for _, item := range items {
		rawItems = append(rawItems, map[string]any{
			"productID": item.ProductID,
			"quantity":  item.Quantity,
			"price":     item.Price,
		})
	}
	return map[string]any{
		"orderID": order.OrderID,
		"userID":  order.UserID,
		"amount":  order.Amount,
		"status":  order.Status,
		"items":   rawItems,
	}, nil
}
