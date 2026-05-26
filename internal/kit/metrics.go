package kit

import (
	"net/http"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	service       string
	requestsTotal prometheus.Counter
	registry      *prometheus.Registry
	mu            sync.Mutex
	counters      map[string]prometheus.Counter
}

func NewMetrics(service string) *Metrics {
	reg := prometheus.NewRegistry()
	requestsTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name:        "minimall_requests_total",
		Help:        "Total number of HTTP requests.",
		ConstLabels: prometheus.Labels{"service": service},
	})
	reg.MustRegister(requestsTotal)
	return &Metrics{
		service:       service,
		requestsTotal: requestsTotal,
		registry:      reg,
		counters:      make(map[string]prometheus.Counter),
	}
}

func (m *Metrics) Inc(name string) {
	m.Add(name, 1)
}

func (m *Metrics) Add(name string, delta float64) {
	if name == "minimall_requests_total" {
		m.requestsTotal.Add(delta)
		return
	}

	m.mu.Lock()
	counter, ok := m.counters[name]
	if !ok {
		counter = prometheus.NewCounter(prometheus.CounterOpts{
			Name:        name,
			Help:        "Auto-registered counter for " + name,
			ConstLabels: prometheus.Labels{"service": m.service},
		})
		m.registry.MustRegister(counter)
		m.counters[name] = counter
	}
	m.mu.Unlock()
	counter.Add(delta)
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/metrics" && r.URL.Path != "/healthz" && r.URL.Path != "/readyz" {
			m.requestsTotal.Inc()
		}
		next.ServeHTTP(w, r)
	})
}

func (m *Metrics) Handler() http.HandlerFunc {
	h := promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
	return func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
	}
}
