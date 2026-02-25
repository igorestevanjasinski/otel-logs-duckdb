package audit

import (
	"encoding/json"
	"fmt"
	"time"
)

// RawEvent is the JSON shape from the log generator (and OTLP body).
// Timestamp is ISO8601 string; we convert to Event.
type RawEvent struct {
	Timestamp  string `json:"timestamp"`
	TenantID   string `json:"tenant_id"`
	Service    string `json:"service"`
	Action     string `json:"action"`
	ActorID    string `json:"actor_id"`
	Resource   string `json:"resource"`
	Outcome    string `json:"outcome"`
	Message    string `json:"message"`
	TraceID    string `json:"trace_id"`
	SpanID     string `json:"span_id"`
	Method     string `json:"method"`
	Status     int64  `json:"status"`
	DurationMs int64  `json:"duration_ms"`
}

// ParseEventFromJSON unmarshals a single audit JSON line into Event.
func ParseEventFromJSON(data []byte) (*Event, error) {
	var raw RawEvent
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("json unmarshal: %w", err)
	}
	ev := raw.ToEvent()
	if err := ev.Validate(); err != nil {
		return nil, err
	}
	return ev, nil
}

// ToEvent converts RawEvent to Event, parsing timestamp.
func (r *RawEvent) ToEvent() *Event {
	t, _ := time.Parse(time.RFC3339Nano, r.Timestamp)
	if t.IsZero() {
		t, _ = time.Parse(time.RFC3339, r.Timestamp)
	}
	ev := &Event{
		Timestamp:  t,
		TenantID:   r.TenantID,
		Service:    r.Service,
		Action:     r.Action,
		ActorID:    r.ActorID,
		Resource:   r.Resource,
		Outcome:    r.Outcome,
		Message:    r.Message,
		TraceID:    r.TraceID,
		SpanID:     r.SpanID,
		Method:     r.Method,
		Status:     r.Status,
		DurationMs: r.DurationMs,
	}
	ev.Normalize()
	return ev
}
