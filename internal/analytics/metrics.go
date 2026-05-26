package analytics

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	eventsConsumed *prometheus.CounterVec
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	labels := prometheus.Labels{"service": service}
	m := &Metrics{
		eventsConsumed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_analytics_events_consumed_total",
			Help:        "Integration events consumed by analytics-service.",
			ConstLabels: labels,
		}, []string{"event_type", "result"}),
	}
	reg.MustRegister(m.eventsConsumed)
	return m
}

func (m *Metrics) RecordEventConsumed(eventType, result string) {
	if m == nil {
		return
	}
	m.eventsConsumed.WithLabelValues(eventType, result).Inc()
}
