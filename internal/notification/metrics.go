package notification

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	eventsConsumed  *prometheus.CounterVec
	notificationsTotal *prometheus.CounterVec
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	labels := prometheus.Labels{"service": service}
	m := &Metrics{
		eventsConsumed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_notification_events_consumed_total",
			Help:        "Integration events consumed by notification-service.",
			ConstLabels: labels,
		}, []string{"event_type", "result"}),
		notificationsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_notification_sent_total",
			Help:        "User notifications emitted.",
			ConstLabels: labels,
		}, []string{"event_type"}),
	}
	reg.MustRegister(m.eventsConsumed, m.notificationsTotal)
	return m
}

func (m *Metrics) RecordEventConsumed(eventType, result string) {
	if m == nil {
		return
	}
	m.eventsConsumed.WithLabelValues(eventType, result).Inc()
}

func (m *Metrics) RecordNotification(eventType string) {
	if m == nil {
		return
	}
	m.notificationsTotal.WithLabelValues(eventType).Inc()
}
