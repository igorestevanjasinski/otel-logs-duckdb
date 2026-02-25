package metrics

import (
	"net/http"
	"strconv"
	"sync/atomic"
)

// Metrics holds simple counters for observability.
type Metrics struct {
	EventsConsumed atomic.Int64
	EventsWritten  atomic.Int64
	FlushCount     atomic.Int64
	ErrorCount     atomic.Int64
}

// New returns a new Metrics.
func New() *Metrics {
	return &Metrics{}
}

// Handler returns an HTTP handler that exposes metrics (Prometheus-style text).
func (m *Metrics) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		writeMetric(w, "audit_writer_events_consumed", "Total audit events consumed from Kafka", m.EventsConsumed.Load())
		writeMetric(w, "audit_writer_events_written", "Total audit events written to storage", m.EventsWritten.Load())
		writeMetric(w, "audit_writer_flush_count", "Total flush operations", m.FlushCount.Load())
		writeMetric(w, "audit_writer_error_count", "Total errors", m.ErrorCount.Load())
	}
}

func writeMetric(w http.ResponseWriter, name, help string, value int64) {
	_, _ = w.Write([]byte("# HELP " + name + " " + help + "\n"))
	_, _ = w.Write([]byte("# TYPE " + name + " counter\n"))
	_, _ = w.Write([]byte(name + " " + strconv.FormatInt(value, 10) + "\n"))
}
