package kit

import (
	"context"
	"log/slog"
	"net"
	"runtime/debug"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"minimall-lab/internal/kit/errors"
)

// ServerInterceptors returns a chained unary interceptor for gRPC servers.
func ServerInterceptors(service string, metrics *Metrics) grpc.UnaryServerInterceptor {
	trace := UnaryTraceServerInterceptor(service)
	errConv := errors.UnaryServerErrorInterceptor()
	logging := UnaryServerLoggingInterceptor(service)
	recovery := UnaryPanicRecoveryInterceptor()
	ratelimit := UnaryRateLimitInterceptor(100, 200)
	chain := []grpc.UnaryServerInterceptor{recovery, ratelimit, trace, logging, errConv}
	if metrics != nil {
		chain = append(chain, metrics.UnaryServerInterceptor())
	}
	return chainInterceptors(chain...)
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
		traceID := TraceID(ctx)
		if traceID == "" {
			traceID = TraceIDFromIncoming(ctx)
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

func ServeGRPC(ctx context.Context, service, addr string, metrics *Metrics, register func(*grpc.Server)) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	server := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.UnaryInterceptor(ServerInterceptors(service, metrics)),
	)
	register(server)
	errc := make(chan error, 1)
	go func() {
		errc <- server.Serve(lis)
	}()
	select {
	case <-ctx.Done():
		slog.Info("shutting down grpc server gracefully", "service", service)
		// 1. 开启一个独立的通道，用来同步优雅关闭的结果
		stopped := make(chan struct{})
		go func() {
			server.GracefulStop() // 尝试温柔善后
			close(stopped)
		}()

		// 2. 开启双保险限时赛跑
		select {
		case <-stopped:
			slog.Info("grpc server stopped gracefully", "service", service) // 10秒内温柔善后成功
		case <-time.After(10 * time.Second):
			slog.Warn("graceful shutdown timed out, forcing stop", "service", service)
			server.Stop() //  超过10秒还没搞定，说明有任务卡死，无情执行强拆（强行断开所有长连接）
		}
		return ctx.Err()
	case err := <-errc:
		return err
	}
}
