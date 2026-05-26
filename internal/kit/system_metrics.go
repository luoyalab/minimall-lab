package kit

import (
	"context"
	"database/sql"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

// RegisterDB exposes sql.DB pool stats as minimall_db_pool_* gauges.
func (m *Metrics) RegisterDB(db *sql.DB) {
	if m == nil || db == nil {
		return
	}
	m.registry.MustRegister(&dbPoolCollector{service: m.service, db: db})
}

// RegisterRedis exposes minimall_redis_up from periodic PING.
func (m *Metrics) RegisterRedis(rdb *redis.Client) {
	if m == nil || rdb == nil {
		return
	}
	m.registry.MustRegister(&redisCollector{service: m.service, rdb: rdb})
}

type dbPoolCollector struct {
	service string
	db      *sql.DB
}

func (c *dbPoolCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- prometheus.NewDesc("minimall_db_pool_connections", "MySQL connection pool stats.", []string{"service", "state"}, nil)
	ch <- prometheus.NewDesc("minimall_db_pool_wait_total", "Total waits for a free DB connection.", []string{"service"}, nil)
}

func (c *dbPoolCollector) Collect(ch chan<- prometheus.Metric) {
	stats := c.db.Stats()
	states := map[string]float64{
		"open":     float64(stats.OpenConnections),
		"in_use":   float64(stats.InUse),
		"idle":     float64(stats.Idle),
		"max_open": float64(stats.MaxOpenConnections),
	}
	desc := prometheus.NewDesc("minimall_db_pool_connections", "MySQL connection pool stats.", []string{"service", "state"}, nil)
	for state, v := range states {
		ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, v, c.service, state)
	}
	waitDesc := prometheus.NewDesc("minimall_db_pool_wait_total", "Total waits for a free DB connection.", []string{"service"}, nil)
	ch <- prometheus.MustNewConstMetric(waitDesc, prometheus.CounterValue, float64(stats.WaitCount), c.service)
}

type redisCollector struct {
	service string
	rdb     *redis.Client
}

func (c *redisCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- prometheus.NewDesc("minimall_redis_up", "Redis reachability (1=up).", []string{"service"}, nil)
}

func (c *redisCollector) Collect(ch chan<- prometheus.Metric) {
	up := 0.0
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := c.rdb.Ping(ctx).Err(); err == nil {
		up = 1
	}
	desc := prometheus.NewDesc("minimall_redis_up", "Redis reachability (1=up).", []string{"service"}, nil)
	ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, up, c.service)
}
