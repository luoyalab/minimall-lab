package inventory

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	operationsTotal *prometheus.CounterVec
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	labels := prometheus.Labels{"service": service}
	m := &Metrics{
		operationsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_inventory_operations_total",
			Help:        "Inventory operations.",
			ConstLabels: labels,
		}, []string{"operation", "result"}),
	}
	reg.MustRegister(m.operationsTotal)
	return m
}

func (m *Metrics) Record(operation, result string) {
	if m == nil {
		return
	}
	m.operationsTotal.WithLabelValues(operation, result).Inc()
}
