package product

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	productsTotal *prometheus.CounterVec
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	labels := prometheus.Labels{"service": service}
	m := &Metrics{
		productsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_product_operations_total",
			Help:        "Product operations.",
			ConstLabels: labels,
		}, []string{"operation", "result"}),
	}
	reg.MustRegister(m.productsTotal)
	return m
}

func (m *Metrics) Record(operation, result string) {
	if m == nil {
		return
	}
	m.productsTotal.WithLabelValues(operation, result).Inc()
}
