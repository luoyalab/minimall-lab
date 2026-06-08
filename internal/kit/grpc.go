package kit

import (
	"context"
	"log/slog"
	"net"
	"runtime/debug"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"golang.org/x/time/rate"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"minimall-lab/internal/kit/errors"
)

const (
	defaultClientRPCTimeout  = 2 * time.Second
	defaultClientRetryDelay  = 50 * time.Millisecond
	defaultClientMaxAttempts = 2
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
	breaker := NewCircuitBreaker()
	limit := rate.NewLimiter(200, 400)
	return chainClientInterceptors(
		errors.UnaryClientErrorInterceptor(),
		UnaryClientRateLimitInterceptor(limit),
		UnaryClientTimeoutInterceptor(defaultClientRPCTimeout),
		UnaryClientCircuitBreakerInterceptor(breaker),
		UnaryClientRetryInterceptor(defaultClientMaxAttempts, defaultClientRetryDelay),
	)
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

func chainClientInterceptors(interceptors ...grpc.UnaryClientInterceptor) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		build := func(i int, next grpc.UnaryInvoker) grpc.UnaryInvoker {
			return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
				return interceptors[i](ctx, method, req, reply, cc, next, opts...)
			}
		}
		chain := invoker
		for i := len(interceptors) - 1; i >= 0; i-- {
			chain = build(i, chain)
		}
		return chain(ctx, method, req, reply, cc, opts...)
	}
}

func UnaryClientTimeoutInterceptor(timeout time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if _, ok := ctx.Deadline(); ok || timeout <= 0 {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		callCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return invoker(callCtx, method, req, reply, cc, opts...)
	}
}

func UnaryClientRateLimitInterceptor(limiter *rate.Limiter) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if limiter != nil && !limiter.Allow() {
			return status.Error(codes.ResourceExhausted, "grpc client rate limit exceeded")
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func UnaryClientCircuitBreakerInterceptor(breaker *CircuitBreaker) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if breaker == nil {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		var callErr error
		_, breakerErr := breaker.Execute(method, func() (any, error) {
			callErr = invoker(ctx, method, req, reply, cc, opts...)
			if shouldCountClientBreakerFailure(callErr) {
				return nil, callErr
			}
			return nil, nil
		})
		if breakerErr != nil {
			if callErr != nil {
				return callErr
			}
			return status.Error(codes.Unavailable, breakerErr.Error())
		}
		return callErr
	}
}

func UnaryClientRetryInterceptor(maxAttempts int, delay time.Duration) grpc.UnaryClientInterceptor {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		var err error
		for attempt := 1; attempt <= maxAttempts; attempt++ {
			err = invoker(ctx, method, req, reply, cc, opts...)
			if err == nil || attempt == maxAttempts || !isSafeRetryMethod(method) || !isRetryableGRPCError(err) {
				return err
			}
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		return err
	}
}

func isSafeRetryMethod(method string) bool {
	idx := strings.LastIndex(method, "/")
	if idx >= 0 {
		method = method[idx+1:]
	}
	for _, prefix := range []string{"Get", "List", "Overview", "DailyStats", "ProductSales", "CDCStatus", "Validate"} {
		if strings.HasPrefix(method, prefix) {
			return true
		}
	}
	return false
}

func isRetryableGRPCError(err error) bool {
	code := status.Code(err)
	return code == codes.Unavailable || code == codes.DeadlineExceeded || code == codes.ResourceExhausted
}

func shouldCountClientBreakerFailure(err error) bool {
	return isRetryableGRPCError(err) || status.Code(err) == codes.Internal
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
