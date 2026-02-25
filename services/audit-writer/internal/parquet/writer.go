package parquet

import (
	"bytes"

	"github.com/parquet-go/parquet-go"

	"audit-writer/internal/audit"
)

// WriteEvents writes events to a Parquet buffer.
// Returns the Parquet bytes and number of rows.
func WriteEvents(events []*audit.Event) ([]byte, int, error) {
	if len(events) == 0 {
		return nil, 0, nil
	}
	rows := make([]audit.Event, len(events))
	for i := range events {
		rows[i] = *events[i]
	}
	buf := new(bytes.Buffer)
	w := parquet.NewGenericWriter[audit.Event](buf)
	n, err := w.Write(rows)
	if err != nil {
		return nil, 0, err
	}
	if err := w.Close(); err != nil {
		return nil, 0, err
	}
	return buf.Bytes(), n, nil
}
