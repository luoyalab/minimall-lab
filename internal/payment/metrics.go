package payment

import "github.com/prometheus/client_golang/prometheus"

// Metrics holds payment-domain Prometheus metrics (registered only by payment-service).
type Metrics struct {
	paymentsTotal *prometheus.CounterVec
	outboxTotal   prometheus.Counter
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	labels := prometheus.Labels{"service": service}
	m := &Metrics{
		paymentsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_payment_operations_total",
			Help:        "Payment operations.",
			ConstLabels: labels,
		}, []string{"operation", "result"}),
		outboxTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name:        "minimall_payment_outbox_published_total",
			Help:        "Payment outbox messages published to NATS.",
			ConstLabels: labels,
		}),
	}
	reg.MustRegister(m.paymentsTotal, m.outboxTotal)
	return m
}

func (m *Metrics) RecordPayment(operation, result string) {
	if m == nil {
		return
	}
	m.paymentsTotal.WithLabelValues(operation, result).Inc()
}

func (m *Metrics) RecordOutboxPublished() {
	if m == nil {
		return
	}
	m.outboxTotal.Inc()
}
