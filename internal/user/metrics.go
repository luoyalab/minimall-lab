package user

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	usersTotal *prometheus.CounterVec
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	labels := prometheus.Labels{"service": service}
	m := &Metrics{
		usersTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_user_operations_total",
			Help:        "User operations.",
			ConstLabels: labels,
		}, []string{"operation", "result"}),
	}
	reg.MustRegister(m.usersTotal)
	return m
}

func (m *Metrics) Record(operation, result string) {
	if m == nil {
		return
	}
	m.usersTotal.WithLabelValues(operation, result).Inc()
}
