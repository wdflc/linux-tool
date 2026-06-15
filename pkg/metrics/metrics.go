package metrics

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics holds all Prometheus metrics for the c4p daemon.
type Metrics struct {
	// Sampling metrics
	CyclesTotal  *prometheus.CounterVec
	DurationHist prometheus.Histogram
	LastSample   prometheus.Gauge

	// Storage metrics
	DiskUsageBytes    prometheus.Gauge
	DiskAvailableBytes prometheus.Gauge
	DataFilesTotal    prometheus.Gauge

	// Circuit breaker metrics
	ThrottleActive prometheus.Gauge
	ErrorsTotal    *prometheus.CounterVec

	// Daemon info
	StartTime prometheus.Gauge
	Uptime    prometheus.GaugeFunc

	registry *prometheus.Registry
	server   *http.Server

	mu       sync.Mutex
	listen   string
	started  time.Time
	degraded bool
	degradeReason string
}

// New creates a new Metrics registry and registers all metrics.
func New(listen string) *Metrics {
	registry := prometheus.NewRegistry()

	m := &Metrics{
		registry: registry,
		listen:   listen,
		started:  time.Now(),

		CyclesTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "c4p_sampling_cycles_total",
				Help: "Total number of completed sampling cycles.",
			},
			[]string{"status"},
		),
		DurationHist: prometheus.NewHistogram(
			prometheus.HistogramOpts{
				Name:    "c4p_sampling_duration_seconds",
				Help:    "Duration of sampling cycles.",
				Buckets: []float64{1, 2, 5, 10, 15, 20, 30, 60, 90, 120},
			},
		),
		LastSample: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "c4p_last_sample_timestamp_seconds",
				Help: "Unix timestamp of the most recent completed sample.",
			},
		),

		DiskUsageBytes: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "c4p_disk_usage_bytes",
				Help: "Total bytes used by the data directory.",
			},
		),
		DiskAvailableBytes: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "c4p_disk_available_bytes",
				Help: "Bytes available on the filesystem.",
			},
		),
		DataFilesTotal: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "c4p_data_files_total",
				Help: "Total number of perf.data files stored.",
			},
		),

		ThrottleActive: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "c4p_throttle_active",
				Help: "1 if the daemon is throttled, 0 otherwise.",
			},
		),
		ErrorsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "c4p_errors_total",
				Help: "Total error count by reason.",
			},
			[]string{"reason"},
		),

		StartTime: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "c4p_start_time_seconds",
				Help: "Unix timestamp of daemon start time.",
			},
		),
	}

	m.StartTime.Set(float64(m.started.Unix()))
	m.Uptime = prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "c4p_uptime_seconds",
			Help: "Uptime of the daemon in seconds.",
		},
		func() float64 { return time.Since(m.started).Seconds() },
	)

	registry.MustRegister(
		m.CyclesTotal, m.DurationHist, m.LastSample,
		m.DiskUsageBytes, m.DiskAvailableBytes, m.DataFilesTotal,
		m.ThrottleActive, m.ErrorsTotal,
		m.StartTime, m.Uptime,
	)

	return m
}

// RecordCycle records a completed sampling cycle.
func (m *Metrics) RecordCycle(duration time.Duration, success bool) {
	status := "success"
	if !success {
		status = "failed"
	}
	m.CyclesTotal.WithLabelValues(status).Inc()
	m.DurationHist.Observe(duration.Seconds())
	m.LastSample.Set(float64(time.Now().Unix()))
}

// RecordStorage updates storage metrics.
func (m *Metrics) RecordStorage(usageBytes, availBytes int64, filesTotal int) {
	m.DiskUsageBytes.Set(float64(usageBytes))
	m.DiskAvailableBytes.Set(float64(availBytes))
	m.DataFilesTotal.Set(float64(filesTotal))
}

// SetThrottled sets the throttle state.
func (m *Metrics) SetThrottled(throttled bool) {
	if throttled {
		m.ThrottleActive.Set(1)
	} else {
		m.ThrottleActive.Set(0)
	}
}

// IncError increments the error counter for a given reason.
func (m *Metrics) IncError(reason string) {
	m.ErrorsTotal.WithLabelValues(reason).Inc()
}

// SetDegraded sets the degraded state for the health endpoint.
func (m *Metrics) SetDegraded(reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.degraded = true
	m.degradeReason = reason
}

// SetHealthy clears the degraded state.
func (m *Metrics) SetHealthy() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.degraded = false
	m.degradeReason = ""
}

// HealthHandler returns the health check HTTP handler.
func (m *Metrics) HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		degraded := m.degraded
		reason := m.degradeReason
		m.mu.Unlock()

		if degraded {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, `{"status":"degraded","reason":"%s"}`, reason)
		} else {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			uptime := time.Since(m.started).Seconds()
			fmt.Fprintf(w, `{"status":"ok","uptime_seconds":%.0f}`, uptime)
		}
	}
}

// ListenAndServe starts the HTTP server.
func (m *Metrics) ListenAndServe() error {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{}))
	mux.HandleFunc("/health", m.HealthHandler())
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"service":"c4p","version":"1.0.0"}`)
	})

	m.server = &http.Server{
		Addr:    m.listen,
		Handler: mux,
	}
	return m.server.ListenAndServe()
}

// Shutdown gracefully stops the HTTP server.
func (m *Metrics) Shutdown() error {
	if m.server != nil {
		return m.server.Close()
	}
	return nil
}
