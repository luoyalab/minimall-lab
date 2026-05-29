package order

import (
	"github.com/prometheus/client_golang/prometheus"
)

// Metrics holds order-domain Prometheus metrics (registered only by order-service).
type Metrics struct {
	ordersTotal               *prometheus.CounterVec
	orderAmount               prometheus.Histogram
	outboxTotal               prometheus.Counter
	compensatorRunsTotal      *prometheus.CounterVec
	compensatorCancelledTotal prometheus.Counter
	compensatorRetriedTotal   prometheus.Counter
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	labels := prometheus.Labels{"service": service}
	m := &Metrics{
		ordersTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_order_orders_total",
			Help:        "Orders created by order-service.",
			ConstLabels: labels,
		}, []string{"result"}),
		orderAmount: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:        "minimall_order_amount_cents",
			Help:        "Successful order amounts in minor currency units (cents).",
			Buckets:     []float64{100, 500, 1000, 5000, 10000, 50000, 100000, 500000},
			ConstLabels: labels,
		}),
		outboxTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name:        "minimall_order_outbox_published_total",
			Help:        "Order outbox messages published to NATS.",
			ConstLabels: labels,
		}),
		compensatorRunsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_order_compensator_runs_total",
			Help:        "Payment-timeout compensator runs by result.",
			ConstLabels: labels,
		}, []string{"result"}),
		compensatorCancelledTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name:        "minimall_order_compensator_cancelled_total",
			Help:        "Orders cancelled by payment-timeout compensator.",
			ConstLabels: labels,
		}),
		compensatorRetriedTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name:        "minimall_order_compensator_retried_total",
			Help:        "Compensation tasks retried by compensator.",
			ConstLabels: labels,
		}),
	}
	reg.MustRegister(
		m.ordersTotal,
		m.orderAmount,
		m.outboxTotal,
		m.compensatorRunsTotal,
		m.compensatorCancelledTotal,
		m.compensatorRetriedTotal,
	)
	return m
}

func (m *Metrics) RecordOrder(result string, amountCents int64) {
	if m == nil {
		return
	}
	m.ordersTotal.WithLabelValues(result).Inc()
	if result == "success" && amountCents > 0 {
		m.orderAmount.Observe(float64(amountCents))
	}
}

func (m *Metrics) RecordOutboxPublished() {
	if m == nil {
		return
	}
	m.outboxTotal.Inc()
}

func (m *Metrics) RecordCompensatorRun(result string, cancelled, retried int) {
	if m == nil {
		return
	}
	m.compensatorRunsTotal.WithLabelValues(result).Inc()
	if cancelled > 0 {
		m.compensatorCancelledTotal.Add(float64(cancelled))
	}
	if retried > 0 {
		m.compensatorRetriedTotal.Add(float64(retried))
	}
}
