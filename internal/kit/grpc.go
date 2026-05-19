package kit

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/structpb"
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

func ServeGRPC(ctx context.Context, service, addr string, metrics *Metrics, register func(*grpc.Server)) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	server := grpc.NewServer(grpc.UnaryInterceptor(UnaryTraceServerInterceptor(service)))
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
}

func NewGRPCClient(discovery *EtcdDiscovery) *GRPCClient {
	return &GRPCClient{discovery: discovery}
}

func (c *GRPCClient) Call(ctx context.Context, service, method string, in map[string]any) (map[string]any, error) {
	addr, err := c.discovery.Resolve(ctx, service)
	if err != nil {
		return nil, err
	}
	conn, err := grpc.DialContext(ctx, addr, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	req, err := MapToStruct(in)
	if err != nil {
		return nil, err
	}
	if tid := TraceID(ctx); tid != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "x-trace-id", tid)
	}
	var out structpb.Struct
	fullMethod := fmt.Sprintf("/minimall.%s/%s", service, method)
	if err := conn.Invoke(ctx, fullMethod, req, &out); err != nil {
		return nil, err
	}
	return StructToMap(&out), nil
}
