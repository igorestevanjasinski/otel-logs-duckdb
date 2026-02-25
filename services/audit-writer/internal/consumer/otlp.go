package consumer

// OTLP JSON wire format (camelCase) as sent by the collector to Kafka.
// We only need to reach log record body; resource/scope are optional.

// ExportLogsServiceRequest is the top-level OTLP logs export message.
type ExportLogsServiceRequest struct {
	ResourceLogs []ResourceLogs `json:"resourceLogs"`
}

// ResourceLogs contains scope logs from one resource.
type ResourceLogs struct {
	ScopeLogs []ScopeLogs `json:"scopeLogs"`
}

// ScopeLogs contains log records from one scope.
type ScopeLogs struct {
	LogRecords []LogRecord `json:"logRecords"`
}

// LogRecord is a single log entry; Body holds the audit JSON string.
type LogRecord struct {
	TimeUnixNano         string        `json:"timeUnixNano,omitempty"`
	ObservedTimeUnixNano string        `json:"observedTimeUnixNano,omitempty"`
	Body                 *AnyValue     `json:"body,omitempty"`
	Attributes           []KeyValue    `json:"attributes,omitempty"`
	TraceId              string        `json:"traceId,omitempty"`
	SpanId               string        `json:"spanId,omitempty"`
}

// AnyValue represents OTLP AnyValue; we care about stringValue (our JSON line).
type AnyValue struct {
	StringValue string `json:"stringValue,omitempty"`
}

// KeyValue is an attribute key-value pair.
type KeyValue struct {
	Key   string    `json:"key"`
	Value *AnyValue `json:"value,omitempty"`
}
