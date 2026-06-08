package kit

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUnaryClientTimeoutInterceptorAddsDeadline(t *testing.T) {
	interceptor := UnaryClientTimeoutInterceptor(time.Second)
	err := interceptor(context.Background(), "/pb.ProductService/GetProduct", nil, nil, nil,
		func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			if _, ok := ctx.Deadline(); !ok {
				t.Fatal("expected deadline")
			}
			return nil
		})
	if err != nil {
		t.Fatalf("interceptor error = %v", err)
	}
}

func TestUnaryClientRetryInterceptorRetriesSafeMethods(t *testing.T) {
	interceptor := UnaryClientRetryInterceptor(2, time.Millisecond)
	calls := 0
	err := interceptor(context.Background(), "/pb.ProductService/GetProduct", nil, nil, nil,
		func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			calls++
			if calls == 1 {
				return status.Error(codes.Unavailable, "backend unavailable")
			}
			return nil
		})
	if err != nil {
		t.Fatalf("interceptor error = %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
}

func TestUnaryClientRetryInterceptorDoesNotRetryMutations(t *testing.T) {
	interceptor := UnaryClientRetryInterceptor(2, time.Millisecond)
	calls := 0
	err := interceptor(context.Background(), "/pb.OrderService/CreateOrder", nil, nil, nil,
		func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			calls++
			return status.Error(codes.Unavailable, "backend unavailable")
		})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %s, want %s", status.Code(err), codes.Unavailable)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}
