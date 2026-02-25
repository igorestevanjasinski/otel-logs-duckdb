package audit

import "time"

// Event represents a single audit log record for storage and validation.
// Field names and types align with Parquet schema and log generator JSON.
type Event struct {
	Timestamp  time.Time `parquet:"timestamp" json:"timestamp"`
	TenantID   string    `parquet:"tenant_id" json:"tenant_id"`
	Service    string    `parquet:"service" json:"service"`
	Action     string    `parquet:"action" json:"action"`
	ActorID    string    `parquet:"actor_id" json:"actor_id"`
	Resource   string    `parquet:"resource" json:"resource"`
	Outcome    string    `parquet:"outcome" json:"outcome"`
	Message    string    `parquet:"message" json:"message"`
	TraceID    string    `parquet:"trace_id" json:"trace_id"`
	SpanID     string    `parquet:"span_id" json:"span_id"`
	Method     string    `parquet:"method,optional" json:"method,omitempty"`
	Status     int64     `parquet:"status,optional" json:"status,omitempty"`
	DurationMs int64     `parquet:"duration_ms,optional" json:"duration_ms,omitempty"`
}

// ValidOutcomes are the allowed values for Outcome.
var ValidOutcomes = []string{"success", "failure", "unknown"}
