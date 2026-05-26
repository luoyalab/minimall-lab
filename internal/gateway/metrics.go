package gateway

import "github.com/prometheus/client_golang/prometheus"

// Metrics holds api-gateway business metrics (auth, rate limit).
type Metrics struct {
	authTotal    *prometheus.CounterVec
	rateLimited  prometheus.Counter
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	labels := prometheus.Labels{"service": service}
	m := &Metrics{
		authTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_gateway_auth_total",
			Help:        "Gateway JWT authentication attempts.",
			ConstLabels: labels,
		}, []string{"result"}),
		rateLimited: prometheus.NewCounter(prometheus.CounterOpts{
			Name:        "minimall_gateway_rate_limited_total",
			Help:        "Requests rejected by gateway rate limiter.",
			ConstLabels: labels,
		}),
	}
	reg.MustRegister(m.authTotal, m.rateLimited)
	return m
}

func (m *Metrics) RecordAuth(result string) {
	if m == nil {
		return
	}
	m.authTotal.WithLabelValues(result).Inc()
}

func (m *Metrics) RecordRateLimited() {
	if m == nil {
		return
	}
	m.rateLimited.Inc()
}
