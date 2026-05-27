package kit

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type Metrics struct {
	service       string
	requestsTotal prometheus.Counter
	httpDuration  *prometheus.HistogramVec
	grpcDuration  *prometheus.HistogramVec
	grpcTotal     *prometheus.CounterVec
	registry      *prometheus.Registry
}

// Registerer exposes the per-service Prometheus registry for domain-owned metrics.
func (m *Metrics) Registerer() prometheus.Registerer {
	return m.registry
}

func NewMetrics(service string) *Metrics {
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	requestsTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name:        "minimall_requests_total",
		Help:        "Total number of HTTP requests.",
		ConstLabels: prometheus.Labels{"service": service},
	})
	httpDuration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:        "minimall_http_request_duration_seconds",
		Help:        "HTTP request latency in seconds.",
		Buckets:     prometheus.DefBuckets,
		ConstLabels: prometheus.Labels{"service": service},
	}, []string{"method", "path", "status"})
	grpcDuration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:        "minimall_grpc_server_handling_seconds",
		Help:        "gRPC unary request latency in seconds.",
		Buckets:     prometheus.DefBuckets,
		ConstLabels: prometheus.Labels{"service": service},
	}, []string{"method", "code"})
	grpcTotal := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name:        "minimall_grpc_requests_total",
		Help:        "Total gRPC unary requests.",
		ConstLabels: prometheus.Labels{"service": service},
	}, []string{"method", "code"})
	reg.MustRegister(requestsTotal, httpDuration, grpcDuration, grpcTotal)

	return &Metrics{
		service:       service,
		requestsTotal: requestsTotal,
		httpDuration:  httpDuration,
		grpcDuration:  grpcDuration,
		grpcTotal:     grpcTotal,
		registry:      reg,
	}
}

// Inc increments the HTTP request counter (legacy helper).
func (m *Metrics) Inc(name string) {
	if m == nil || name != "minimall_requests_total" {
		return
	}
	m.requestsTotal.Inc()
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (m *Metrics) ObserveHTTP(method, path string, status int, elapsed time.Duration) {
	m.requestsTotal.Inc()
	m.httpDuration.WithLabelValues(method, path, strconv.Itoa(status)).Observe(elapsed.Seconds())
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" || r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		m.ObserveHTTP(r.Method, r.URL.Path, sw.status, time.Since(start))
	})
}

func (m *Metrics) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		code := "OK"
		if err != nil {
			code = status.Code(err).String()
		}
		elapsed := time.Since(start).Seconds()
		m.grpcDuration.WithLabelValues(info.FullMethod, code).Observe(elapsed)
		m.grpcTotal.WithLabelValues(info.FullMethod, code).Inc()
		return resp, err
	}
}

func (m *Metrics) Handler() http.HandlerFunc {
	h := promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
	return func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
	}
}
