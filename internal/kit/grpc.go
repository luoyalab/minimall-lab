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
		req, err := MapToStruct(in)
		if err != nil {
			return callResult{}, err
		}
		if tid := TraceID(ctx); tid != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "x-trace-id", tid)
		}
		var out structpb.Struct
		fullMethod := fmt.Sprintf("/minimall.%s/%s", service, method)
		if err := conn.Invoke(ctx, fullMethod, req, &out); err != nil {
			return callResult{}, err
		}
		return callResult{out: StructToMap(&out)}, nil
	})
	if err != nil {
		return nil, err
	}
	r := result.(callResult)
	return r.out, r.err
}
