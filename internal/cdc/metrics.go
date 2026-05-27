package cdc

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	rowsApplied *prometheus.CounterVec
	checkpoint  *prometheus.GaugeVec
}

func NewMetrics(reg prometheus.Registerer, service string) *Metrics {
	labels := prometheus.Labels{"service": service}
	m := &Metrics{
		rowsApplied: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "minimall_cdc_rows_applied_total",
			Help:        "CDC binlog rows applied to read models.",
			ConstLabels: labels,
		}, []string{"table", "action"}),
		checkpoint: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name:        "minimall_cdc_binlog_pos",
			Help:        "Last persisted binlog position (pos component).",
			ConstLabels: labels,
		}, []string{"stream"}),
	}
	reg.MustRegister(m.rowsApplied)
	reg.MustRegister(m.checkpoint)
	return m
}

func (m *Metrics) RecordRow(table, action string) {
	if m == nil {
		return
	}
	m.rowsApplied.WithLabelValues(table, action).Inc()
}

func (m *Metrics) SetPosition(stream string, pos uint32) {
	if m == nil {
		return
	}
	m.checkpoint.WithLabelValues(stream).Set(float64(pos))
}
