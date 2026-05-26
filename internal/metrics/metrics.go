package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	registry *prometheus.Registry

	eventsTotal           prometheus.Counter
	eventsProcessedTotal  prometheus.Counter
	eventsInvalidTotal    prometheus.Counter
	eventsStopWordTotal   prometheus.Counter
	eventsAbuseTotal      prometheus.Counter
	uniqueQueries         prometheus.Gauge
	snapshotDuration      prometheus.Histogram
	httpRequestsTotal     *prometheus.CounterVec
	httpRequestDuration   *prometheus.HistogramVec
	rabbitAckedTotal      prometheus.Counter
	rabbitNackedTotal     prometheus.Counter
	rabbitReconnectsTotal prometheus.Counter
}

func New() *Metrics {
	m := &Metrics{
		registry: prometheus.NewRegistry(),
		eventsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trends_events_total",
			Help: "Total search events received from RabbitMQ.",
		}),
		eventsProcessedTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trends_events_processed_total",
			Help: "Total search events accepted into the aggregator.",
		}),
		eventsInvalidTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trends_events_invalid_total",
			Help: "Total invalid search events.",
		}),
		eventsStopWordTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trends_events_filtered_stopword_total",
			Help: "Total valid search events filtered by stop-list.",
		}),
		eventsAbuseTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trends_events_filtered_abuse_total",
			Help: "Total valid search events filtered by anti-abuse rules.",
		}),
		uniqueQueries: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "trends_unique_queries",
			Help: "Current number of unique queries in the active window.",
		}),
		snapshotDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "trends_snapshot_rebuild_duration_seconds",
			Help:    "Top snapshot rebuild duration.",
			Buckets: prometheus.DefBuckets,
		}),
		httpRequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trends_http_requests_total",
			Help: "Total HTTP requests.",
		}, []string{"method", "path", "status"}),
		httpRequestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trends_http_request_duration_seconds",
			Help:    "HTTP request duration.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path", "status"}),
		rabbitAckedTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trends_rabbitmq_messages_acked_total",
			Help: "Total RabbitMQ messages acked.",
		}),
		rabbitNackedTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trends_rabbitmq_messages_nacked_total",
			Help: "Total RabbitMQ messages nacked.",
		}),
		rabbitReconnectsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trends_rabbitmq_reconnects_total",
			Help: "Total RabbitMQ reconnects after an established connection was lost.",
		}),
	}

	m.registry.MustRegister(
		m.eventsTotal,
		m.eventsProcessedTotal,
		m.eventsInvalidTotal,
		m.eventsStopWordTotal,
		m.eventsAbuseTotal,
		m.uniqueQueries,
		m.snapshotDuration,
		m.httpRequestsTotal,
		m.httpRequestDuration,
		m.rabbitAckedTotal,
		m.rabbitNackedTotal,
		m.rabbitReconnectsTotal,
	)

	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()

		next.ServeHTTP(recorder, r)

		status := strconv.Itoa(recorder.status)
		path := r.URL.Path
		m.httpRequestsTotal.WithLabelValues(r.Method, path, status).Inc()
		m.httpRequestDuration.WithLabelValues(r.Method, path, status).Observe(time.Since(start).Seconds())
	})
}

func (m *Metrics) IncEvents() {
	m.eventsTotal.Inc()
}

func (m *Metrics) IncProcessed() {
	m.eventsProcessedTotal.Inc()
}

func (m *Metrics) IncInvalid() {
	m.eventsInvalidTotal.Inc()
}

func (m *Metrics) IncStopWordFiltered() {
	m.eventsStopWordTotal.Inc()
}

func (m *Metrics) IncAbuseFiltered() {
	m.eventsAbuseTotal.Inc()
}

func (m *Metrics) SetUniqueQueries(count int) {
	m.uniqueQueries.Set(float64(count))
}

func (m *Metrics) ObserveSnapshotDuration(duration time.Duration) {
	m.snapshotDuration.Observe(duration.Seconds())
}

func (m *Metrics) IncRabbitAcked() {
	m.rabbitAckedTotal.Inc()
}

func (m *Metrics) IncRabbitNacked() {
	m.rabbitNackedTotal.Inc()
}

func (m *Metrics) IncRabbitReconnects() {
	m.rabbitReconnectsTotal.Inc()
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
