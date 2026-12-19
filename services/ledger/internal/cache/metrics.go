package cache

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	requests, failures *prometheus.CounterVec
	registry           *prometheus.Registry
}

func NewMetrics() *Metrics {
	m := &Metrics{
		registry: prometheus.NewRegistry(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ledger_cache_requests_total",
			Help: "Successful cache lookups by result.",
		}, []string{"cache", "result"}),
		failures: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ledger_cache_errors_total",
			Help: "Cache errors by operation.",
		}, []string{"cache", "operation"}),
	}
	m.registry.MustRegister(m.requests, m.failures)
	for _, name := range []string{"reports", "budgets"} {
		for _, result := range []string{"hit", "miss"} {
			m.requests.WithLabelValues(name, result)
		}
		for _, op := range []string{"read", "write", "invalidate"} {
			m.failures.WithLabelValues(name, op)
		}
	}
	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}
