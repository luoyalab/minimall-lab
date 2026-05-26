package kit

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
)

// RegisterMapService adapts the domain handlers to generated protobuf services.
// The transport is strongly typed protobuf; the map boundary is kept only as a
// local adapter while domain services keep their repository and use-case layers.
func RegisterMapService(server *grpc.Server, service string, methods map[string]StructHandler) {
	switch service {
	case ServiceUser:
		pb.RegisterUserServiceServer(server, userPBServer{methods: methods})
	case ServiceProduct:
		pb.RegisterProductServiceServer(server, productPBServer{methods: methods})
	case ServiceInventory:
		pb.RegisterInventoryServiceServer(server, inventoryPBServer{methods: methods})
	case ServiceOrder:
		pb.RegisterOrderServiceServer(server, orderPBServer{methods: methods})
	case ServicePayment:
		pb.RegisterPaymentServiceServer(server, paymentPBServer{methods: methods})
	case ServiceAnalytics:
		pb.RegisterAnalyticsServiceServer(server, analyticsPBServer{methods: methods})
	default:
		panic(fmt.Errorf("unsupported generated service %s", service))
	}
}

type userPBServer struct {
	pb.UnimplementedUserServiceServer
	methods map[string]StructHandler
}

func (s userPBServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	out, err := s.methods["CreateUser"](ctx, map[string]any{"userID": req.UserId, "nickname": req.Nickname})
	return userFromMap(out), err
}
func (s userPBServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	out, err := s.methods["GetUser"](ctx, map[string]any{"userID": req.UserId})
	return userFromMap(out), err
}

type productPBServer struct {
	pb.UnimplementedProductServiceServer
	methods map[string]StructHandler
}

func (s productPBServer) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.Product, error) {
	out, err := s.methods["CreateProduct"](ctx, map[string]any{"productID": req.ProductId, "name": req.Name, "price": req.Price})
	return productFromMap(out), err
}
func (s productPBServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	out, err := s.methods["GetProduct"](ctx, map[string]any{"productID": req.ProductId})
	return productFromMap(out), err
}
func (s productPBServer) ListProducts(ctx context.Context, req *pb.Empty) (*pb.ListProductsResponse, error) {
	out, err := s.methods["ListProducts"](ctx, nil)
	if err != nil {
		return nil, err
	}
	var resp pb.ListProductsResponse
	for _, raw := range sliceAny(out["products"]) {
		resp.Products = append(resp.Products, productFromMap(raw.(map[string]any)))
	}
	return &resp, nil
}

type inventoryPBServer struct {
	pb.UnimplementedInventoryServiceServer
	methods map[string]StructHandler
}

func (s inventoryPBServer) SetStock(ctx context.Context, req *pb.SetStockRequest) (*pb.StockResponse, error) {
	out, err := s.methods["SetStock"](ctx, map[string]any{"productID": req.ProductId, "quantity": req.Quantity})
	return stockFromMap(out), err
}
func (s inventoryPBServer) GetStock(ctx context.Context, req *pb.GetStockRequest) (*pb.StockResponse, error) {
	out, err := s.methods["GetStock"](ctx, map[string]any{"productID": req.ProductId})
	return stockFromMap(out), err
}
func (s inventoryPBServer) DeductStock(ctx context.Context, req *pb.StockMutationRequest) (*pb.StockResponse, error) {
	out, err := s.methods["DeductStock"](ctx, map[string]any{"productID": req.ProductId, "quantity": req.Quantity})
	return stockFromMap(out), err
}
func (s inventoryPBServer) RollbackStock(ctx context.Context, req *pb.StockMutationRequest) (*pb.StockResponse, error) {
	out, err := s.methods["RollbackStock"](ctx, map[string]any{"productID": req.ProductId, "quantity": req.Quantity})
	return stockFromMap(out), err
}

type orderPBServer struct {
	pb.UnimplementedOrderServiceServer
	methods map[string]StructHandler
}

func (s orderPBServer) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error) {
	var items []any
	for _, item := range req.Items {
		items = append(items, map[string]any{"productID": item.ProductId, "quantity": item.Quantity, "price": item.Price})
	}
	out, err := s.methods["CreateOrder"](ctx, map[string]any{"userID": req.UserId, "items": items})
	return orderFromMap(out), err
}
func (s orderPBServer) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.Order, error) {
	out, err := s.methods["GetOrder"](ctx, map[string]any{"orderID": req.OrderId})
	return orderFromMap(out), err
}

type paymentPBServer struct {
	pb.UnimplementedPaymentServiceServer
	methods map[string]StructHandler
}

func (s paymentPBServer) CreatePayment(ctx context.Context, req *pb.CreatePaymentRequest) (*pb.Payment, error) {
	out, err := s.methods["CreatePayment"](ctx, map[string]any{"orderID": req.OrderId, "amount": req.Amount})
	return paymentFromMap(out), err
}
func (s paymentPBServer) PayOrder(ctx context.Context, req *pb.PayOrderRequest) (*pb.Payment, error) {
	out, err := s.methods["PayOrder"](ctx, map[string]any{"orderID": req.OrderId})
	return paymentFromMap(out), err
}
func (s paymentPBServer) GetPayment(ctx context.Context, req *pb.GetPaymentRequest) (*pb.Payment, error) {
	out, err := s.methods["GetPayment"](ctx, map[string]any{"paymentID": req.PaymentId})
	return paymentFromMap(out), err
}

type analyticsPBServer struct {
	pb.UnimplementedAnalyticsServiceServer
	methods map[string]StructHandler
}

func (s analyticsPBServer) Overview(ctx context.Context, req *pb.Empty) (*pb.OverviewResponse, error) {
	out, err := s.methods["Overview"](ctx, nil)
	if err != nil {
		return nil, err
	}
	return &pb.OverviewResponse{
		TotalOrders: Int64(out["totalOrders"]),
		PaidOrders:  Int64(out["paidOrders"]),
		Revenue:     Int64(out["revenue"]),
	}, nil
}

func userFromMap(m map[string]any) *pb.User {
	return &pb.User{UserId: String(m["userID"]), Nickname: String(m["nickname"])}
}

func productFromMap(m map[string]any) *pb.Product {
	return &pb.Product{ProductId: String(m["productID"]), Name: String(m["name"]), Price: Int64(m["price"])}
}

func stockFromMap(m map[string]any) *pb.StockResponse {
	return &pb.StockResponse{ProductId: String(m["productID"]), Quantity: int32(Int(m["quantity"]))}
}

func paymentFromMap(m map[string]any) *pb.Payment {
	return &pb.Payment{PaymentId: String(m["paymentID"]), OrderId: String(m["orderID"]), Amount: Int64(m["amount"]), Status: String(m["status"])}
}

func orderFromMap(m map[string]any) *pb.Order {
	order := &pb.Order{OrderId: String(m["orderID"]), UserId: String(m["userID"]), Amount: Int64(m["amount"]), Status: String(m["status"])}
	for _, raw := range sliceAny(m["items"]) {
		if item, ok := raw.(OrderItem); ok {
			order.Items = append(order.Items, &pb.OrderItem{ProductId: item.ProductID, Quantity: int32(item.Quantity), Price: item.Price})
			continue
		}
		if item, ok := raw.(map[string]any); ok {
			order.Items = append(order.Items, &pb.OrderItem{ProductId: String(item["productID"]), Quantity: int32(Int(item["quantity"])), Price: Int64(item["price"])})
		}
	}
	if p, ok := m["payment"].(map[string]any); ok {
		order.Payment = paymentFromMap(p)
	}
	return order
}

func sliceAny(v any) []any {
	switch x := v.(type) {
	case []any:
		return x
	case []OrderItem:
		out := make([]any, 0, len(x))
		for _, item := range x {
			out = append(out, item)
		}
		return out
	default:
		return nil
	}
}
