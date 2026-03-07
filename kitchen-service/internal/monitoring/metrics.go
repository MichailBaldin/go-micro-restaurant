package monitoring

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	registry *prometheus.Registry

	cookTasksReceived   prometheus.Counter
	cookTasksProcessing prometheus.Gauge
	cookTasksDone       prometheus.Counter
	cookTasksFailed     prometheus.Counter
	cookTaskDuration    prometheus.Histogram
}

func New() *Metrics {
	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	m := &Metrics{
		registry: registry,
		cookTasksReceived: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "restaurant",
			Subsystem: "kitchen",
			Name:      "cook_tasks_received_total",
			Help:      "Total number of cook tasks received.",
		}),
		cookTasksProcessing: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "restaurant",
			Subsystem: "kitchen",
			Name:      "cook_tasks_processing",
			Help:      "Current number of cook tasks in progress.",
		}),
		cookTasksDone: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "restaurant",
			Subsystem: "kitchen",
			Name:      "cook_tasks_done_total",
			Help:      "Total number of cook tasks completed successfully.",
		}),
		cookTasksFailed: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "restaurant",
			Subsystem: "kitchen",
			Name:      "cook_tasks_failed_total",
			Help:      "Total number of cook tasks failed.",
		}),
		cookTaskDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "restaurant",
			Subsystem: "kitchen",
			Name:      "cook_task_duration_seconds",
			Help:      "Cook task processing duration in seconds.",
			Buckets:   prometheus.DefBuckets,
		}),
	}

	registry.MustRegister(
		m.cookTasksReceived,
		m.cookTasksProcessing,
		m.cookTasksDone,
		m.cookTasksFailed,
		m.cookTaskDuration,
	)

	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) ObserveCookTask(startedAt time.Time, success bool) {
	m.cookTaskDuration.Observe(time.Since(startedAt).Seconds())
	if success {
		m.cookTasksDone.Inc()
		return
	}
	m.cookTasksFailed.Inc()
}

func (m *Metrics) IncCookTasksReceived() {
	m.cookTasksReceived.Inc()
}

func (m *Metrics) IncCookTasksProcessing() {
	m.cookTasksProcessing.Inc()
}

func (m *Metrics) DecCookTasksProcessing() {
	m.cookTasksProcessing.Dec()
}
