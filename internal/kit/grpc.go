package kit

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"runtime/debug"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	"minimall-lab/internal/kit/errors"
	pb "minimall-protocol/gen/go/pb"
)

type StructHandler func(context.Context, map[string]any) (map[string]any, error)

func MapToStruct(m map[string]any) (*structpb.Struct, error) {
	if m == nil {
		m = map[string]any{}
	}
	return structpb.NewStruct(m)
}

func StructToMap(s *structpb.Struct) map[string]any {
	if s == nil {
		return map[string]any{}
	}
	return s.AsMap()
}

func RegisterStructService(server *grpc.Server, service string, methods map[string]StructHandler) {
	desc := grpc.ServiceDesc{
		ServiceName: "minimall." + service,
		HandlerType: (*any)(nil),
		Methods:     make([]grpc.MethodDesc, 0, len(methods)),
	}
	for name, handler := range methods {
		h := handler
		desc.Methods = append(desc.Methods, grpc.MethodDesc{
			MethodName: name,
			Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
				var in structpb.Struct
				if err := dec(&in); err != nil {
					return nil, err
				}
				run := func(ctx context.Context, req any) (any, error) {
					out, err := h(ctx, StructToMap(req.(*structpb.Struct)))
					if err != nil {
						return nil, err
					}
					return MapToStruct(out)
				}
				if interceptor == nil {
					return run(ctx, &in)
				}
				return interceptor(ctx, &in, &grpc.UnaryServerInfo{FullMethod: "/minimall." + service + "/" + name}, run)
			},
		})
	}
	server.RegisterService(&desc, nil)
}

// ServerInterceptors returns a chained unary interceptor for gRPC servers.
func ServerInterceptors(service string) grpc.UnaryServerInterceptor {
	trace := UnaryTraceServerInterceptor(service)
	errConv := errors.UnaryServerErrorInterceptor()
	logging := UnaryServerLoggingInterceptor(service)
	recovery := UnaryPanicRecoveryInterceptor()
	ratelimit := UnaryRateLimitInterceptor(100, 200)
	return chainInterceptors(recovery, ratelimit, trace, logging, errConv)
}

// ClientInterceptors returns a chained unary interceptor for gRPC clients.
func ClientInterceptors() grpc.UnaryClientInterceptor {
	return errors.UnaryClientErrorInterceptor()
}

func chainInterceptors(interceptors ...grpc.UnaryServerInterceptor) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		build := func(i int, next grpc.UnaryHandler) grpc.UnaryHandler {
			return func(ctx context.Context, req any) (any, error) {
				return interceptors[i](ctx, req, info, next)
			}
		}
		chain := handler
		for i := len(interceptors) - 1; i >= 0; i-- {
			chain = build(i, chain)
		}
		return chain(ctx, req)
	}
}

func UnaryTraceServerInterceptor(service string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		traceID := ""
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			vals := md.Get("x-trace-id")
			if len(vals) > 0 {
				traceID = vals[0]
			}
		}
		if traceID == "" {
			traceID = NewID("trace")
		}
		return handler(WithTraceID(ctx, traceID), req)
	}
}

func UnaryServerLoggingInterceptor(service string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)
		code := codes.OK
		if err != nil {
			if st, ok := status.FromError(err); ok {
				code = st.Code()
			} else {
				code = codes.Internal
			}
		}
		level := slog.LevelInfo
		if err != nil {
			level = slog.LevelError
		}
		slog.Default().LogAttrs(ctx, level, "grpc request",
			slog.String("method", info.FullMethod),
			slog.String("service", service),
			slog.Duration("duration", duration),
			slog.String("code", code.String()),
		)
		return resp, err
	}
}

func UnaryPanicRecoveryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.Default().Error("grpc panic recovered",
					"method", info.FullMethod,
					"panic", r,
					"stack", string(debug.Stack()),
				)
				err = status.Error(codes.Internal, "internal server error")
			}
		}()
		return handler(ctx, req)
	}
}

func ServeGRPC(ctx context.Context, service, addr string, register func(*grpc.Server)) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	server := grpc.NewServer(grpc.UnaryInterceptor(ServerInterceptors(service)))
	register(server)
	errc := make(chan error, 1)
	go func() {
		errc <- server.Serve(lis)
	}()
	select {
	case <-ctx.Done():
		server.GracefulStop()
		return ctx.Err()
	case err := <-errc:
		return err
	}
}

type GRPCClient struct {
	discovery *EtcdDiscovery
	breaker   *CircuitBreaker
}

func NewGRPCClient(discovery *EtcdDiscovery) *GRPCClient {
	return &GRPCClient{
		discovery: discovery,
		breaker:   NewCircuitBreaker(),
	}
}

func (c *GRPCClient) Call(ctx context.Context, service, method string, in map[string]any) (map[string]any, error) {
	type callResult struct {
		out map[string]any
		err error
	}
	result, err := c.breaker.Execute(service, func() (any, error) {
		addr, err := c.discovery.Resolve(ctx, service)
		if err != nil {
			return callResult{}, err
		}
		conn, err := grpc.DialContext(ctx, addr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithUnaryInterceptor(ClientInterceptors()),
		)
		if err != nil {
			return callResult{}, err
		}
		defer conn.Close()
		if tid := TraceID(ctx); tid != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "x-trace-id", tid)
		}
		out, err := callGenerated(ctx, conn, service, method, in)
		return callResult{out: out}, err
	})
	if err != nil {
		return nil, err
	}
	r := result.(callResult)
	return r.out, r.err
}

func callGenerated(ctx context.Context, conn *grpc.ClientConn, service, method string, in map[string]any) (map[string]any, error) {
	switch service {
	case ServiceUser:
		cli := pb.NewUserServiceClient(conn)
		switch method {
		case "CreateUser":
			resp, err := cli.CreateUser(ctx, &pb.CreateUserRequest{UserId: String(in["userID"]), Nickname: String(in["nickname"])})
			return mapFromUser(resp), err
		case "GetUser":
			resp, err := cli.GetUser(ctx, &pb.GetUserRequest{UserId: String(in["userID"])})
			return mapFromUser(resp), err
		}
	case ServiceProduct:
		cli := pb.NewProductServiceClient(conn)
		switch method {
		case "CreateProduct":
			resp, err := cli.CreateProduct(ctx, &pb.CreateProductRequest{ProductId: String(in["productID"]), Name: String(in["name"]), Price: Int64(in["price"])})
			return mapFromProduct(resp), err
		case "GetProduct":
			resp, err := cli.GetProduct(ctx, &pb.GetProductRequest{ProductId: String(in["productID"])})
			return mapFromProduct(resp), err
		case "ListProducts":
			resp, err := cli.ListProducts(ctx, &pb.Empty{})
			if err != nil {
				return nil, err
			}
			var products []any
			for _, p := range resp.Products {
				products = append(products, mapFromProduct(p))
			}
			return map[string]any{"products": products}, nil
		}
	case ServiceInventory:
		cli := pb.NewInventoryServiceClient(conn)
		switch method {
		case "SetStock":
			resp, err := cli.SetStock(ctx, &pb.SetStockRequest{ProductId: String(in["productID"]), Quantity: int32(Int(in["quantity"]))})
			return mapFromStock(resp), err
		case "GetStock":
			resp, err := cli.GetStock(ctx, &pb.GetStockRequest{ProductId: String(in["productID"])})
			return mapFromStock(resp), err
		case "DeductStock":
			resp, err := cli.DeductStock(ctx, &pb.StockMutationRequest{ProductId: String(in["productID"]), Quantity: int32(Int(in["quantity"]))})
			return mapFromStock(resp), err
		case "RollbackStock":
			resp, err := cli.RollbackStock(ctx, &pb.StockMutationRequest{ProductId: String(in["productID"]), Quantity: int32(Int(in["quantity"]))})
			return mapFromStock(resp), err
		}
	case ServiceOrder:
		cli := pb.NewOrderServiceClient(conn)
		switch method {
		case "CreateOrder":
			var items []*pb.OrderItem
			for _, raw := range sliceAny(in["items"]) {
				item := raw.(map[string]any)
				items = append(items, &pb.OrderItem{ProductId: String(item["productID"]), Quantity: int32(Int(item["quantity"])), Price: Int64(item["price"])})
			}
			resp, err := cli.CreateOrder(ctx, &pb.CreateOrderRequest{UserId: String(in["userID"]), Items: items})
			return mapFromOrder(resp), err
		case "GetOrder":
			resp, err := cli.GetOrder(ctx, &pb.GetOrderRequest{OrderId: String(in["orderID"])})
			return mapFromOrder(resp), err
		}
	case ServicePayment:
		cli := pb.NewPaymentServiceClient(conn)
		switch method {
		case "CreatePayment":
			resp, err := cli.CreatePayment(ctx, &pb.CreatePaymentRequest{OrderId: String(in["orderID"]), Amount: Int64(in["amount"])})
			return mapFromPayment(resp), err
		case "PayOrder":
			resp, err := cli.PayOrder(ctx, &pb.PayOrderRequest{OrderId: String(in["orderID"])})
			return mapFromPayment(resp), err
		case "GetPayment":
			resp, err := cli.GetPayment(ctx, &pb.GetPaymentRequest{PaymentId: String(in["paymentID"])})
			return mapFromPayment(resp), err
		}
	case ServiceAnalytics:
		resp, err := pb.NewAnalyticsServiceClient(conn).Overview(ctx, &pb.Empty{})
		if err != nil {
			return nil, err
		}
		return map[string]any{"totalOrders": resp.TotalOrders, "paidOrders": resp.PaidOrders, "revenue": resp.Revenue}, nil
	}
	return nil, fmt.Errorf("unsupported rpc %s.%s", service, method)
}

func mapFromUser(u *pb.User) map[string]any {
	return map[string]any{"userID": u.UserId, "nickname": u.Nickname}
}

func mapFromProduct(p *pb.Product) map[string]any {
	return map[string]any{"productID": p.ProductId, "name": p.Name, "price": p.Price}
}

func mapFromStock(s *pb.StockResponse) map[string]any {
	return map[string]any{"productID": s.ProductId, "quantity": s.Quantity}
}

func mapFromPayment(p *pb.Payment) map[string]any {
	if p == nil {
		return nil
	}
	return map[string]any{"paymentID": p.PaymentId, "orderID": p.OrderId, "amount": p.Amount, "status": p.Status}
}

func mapFromOrder(o *pb.Order) map[string]any {
	var items []any
	for _, item := range o.Items {
		items = append(items, map[string]any{"productID": item.ProductId, "quantity": item.Quantity, "price": item.Price})
	}
	out := map[string]any{"orderID": o.OrderId, "userID": o.UserId, "amount": o.Amount, "status": o.Status, "items": items}
	if o.Payment != nil {
		out["payment"] = mapFromPayment(o.Payment)
	}
	return out
}
