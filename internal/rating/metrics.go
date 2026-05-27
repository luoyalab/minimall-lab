package rating

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	opsTotal *prometheus.CounterVec
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	m := &Metrics{
		opsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_rating_operations_total",
			Help:        "Rating system operations.",
			ConstLabels: prometheus.Labels{"service": service},
		}, []string{"operation", "result"}),
	}
	reg.MustRegister(m.opsTotal)
	return m
}

func (m *Metrics) Record(operation, result string) {
	if m == nil {
		return
	}
	m.opsTotal.WithLabelValues(operation, result).Inc()
}

