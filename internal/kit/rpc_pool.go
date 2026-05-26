package kit

import (
	"context"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

const rpcDialDeadline = 3 * time.Second

// RPCPool dials backend gRPC services discovered via etcd.
type RPCPool struct {
	discovery *EtcdDiscovery
	breaker   *CircuitBreaker
	mu        sync.Mutex
	conns     map[string]*grpc.ClientConn
}

func NewRPCPool(discovery *EtcdDiscovery) *RPCPool {
	return &RPCPool{
		discovery: discovery,
		breaker:   NewCircuitBreaker(),
		conns:     make(map[string]*grpc.ClientConn),
	}
}

func (p *RPCPool) Conn(ctx context.Context, service string) (*grpc.ClientConn, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
	}

	var conn *grpc.ClientConn
	_, err := p.breaker.Execute(service, func() (any, error) {
		addr, err := p.discovery.Resolve(ctx, service)
		if err != nil {
			return nil, err
		}
		c, err := p.dial(ctx, service, addr)
		if err != nil {
			return nil, err
		}
		conn = c
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func (p *RPCPool) dial(ctx context.Context, service, addr string) (*grpc.ClientConn, error) {
	key := service + "@" + addr

	p.mu.Lock()
	if existing, ok := p.conns[key]; ok {
		p.mu.Unlock()
		return existing, nil
	}
	p.mu.Unlock()

	dialCtx := ctx
	if tid := TraceID(ctx); tid != "" {
		dialCtx = metadata.AppendToOutgoingContext(ctx, "x-trace-id", tid)
	}

	timeoutCtx, cancel := context.WithTimeout(dialCtx, rpcDialDeadline)
	defer cancel()
	conn, err := grpc.DialContext(timeoutCtx, addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithUnaryInterceptor(ClientInterceptors()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if existing, ok := p.conns[key]; ok {
		_ = conn.Close()
		return existing, nil
	}
	p.conns[key] = conn
	return conn, nil
}

func (p *RPCPool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	var firstErr error
	for key, conn := range p.conns {
		if err := conn.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		delete(p.conns, key)
	}
	return firstErr
}
