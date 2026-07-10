package connsql

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const metricsNamespace = "conn_sql"

var (
	queryDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: metricsNamespace,
		Name:      "query_duration_seconds",
		Help:      "Duration of labeled SQL operations.",
		Buckets:   prometheus.DefBuckets,
	}, []string{"query", "op"})

	queryTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: metricsNamespace,
		Name:      "query_total",
		Help:      "Total labeled SQL operations.",
	}, []string{"query", "op", "status"})
)

func recordQuery(query, op string, err error, d time.Duration) {
	status := "ok"
	if err != nil {
		status = "error"
	}
	queryDuration.WithLabelValues(query, op).Observe(d.Seconds())
	queryTotal.WithLabelValues(query, op, status).Inc()
}
