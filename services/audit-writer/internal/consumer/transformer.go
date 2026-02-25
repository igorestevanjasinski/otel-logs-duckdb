package consumer

import (
	"encoding/json"
	"fmt"

	"audit-writer/internal/audit"
)

// ExtractAuditEventsFromOTLPJSON unmarshals OTLP ExportLogsServiceRequest JSON
// and returns all audit event bodies as parsed Event slice.
func ExtractAuditEventsFromOTLPJSON(data []byte) ([]*audit.Event, error) {
	var req ExportLogsServiceRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return nil, fmt.Errorf("otlp json unmarshal: %w", err)
	}
	var out []*audit.Event
	for _, rl := range req.ResourceLogs {
		for _, sl := range rl.ScopeLogs {
			for _, lr := range sl.LogRecords {
				ev, err := logRecordToEvent(&lr)
				if err != nil {
					continue // skip invalid records, or return err to fail the batch
				}
				if ev != nil {
					out = append(out, ev)
				}
			}
		}
	}
	return out, nil
}

func logRecordToEvent(lr *LogRecord) (*audit.Event, error) {
	if lr.Body == nil || lr.Body.StringValue == "" {
		return nil, nil
	}
	return audit.ParseEventFromJSON([]byte(lr.Body.StringValue))
}
