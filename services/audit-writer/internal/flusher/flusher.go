package flusher

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"audit-writer/internal/audit"
	"audit-writer/internal/parquet"
	"audit-writer/internal/storage"
)

// Flusher writes a batch of events to Parquet and uploads to storage with partition key.
type Flusher struct {
	store storage.Storage
}

// New creates a Flusher that writes to the given storage.
func New(store storage.Storage) *Flusher {
	return &Flusher{store: store}
}

// partitionKey returns the Hive-style partition path for service and date.
func partitionKey(service string, t time.Time) string {
	y, m, d := t.Date()
	return fmt.Sprintf("service=%s/year=%04d/month=%02d/day=%02d", service, y, int(m), d)
}

// Flush groups events by (service, date), writes one Parquet file per group, uploads to storage.
func (f *Flusher) Flush(ctx context.Context, events []*audit.Event) error {
	if len(events) == 0 {
		return nil
	}
	groups := make(map[string][]*audit.Event)
	for _, ev := range events {
		k := partitionKey(ev.Service, ev.Timestamp)
		groups[k] = append(groups[k], ev)
	}
	for partKey, batch := range groups {
		data, n, err := parquet.WriteEvents(batch)
		if err != nil {
			return fmt.Errorf("parquet write: %w", err)
		}
		if n == 0 {
			continue
		}
		key := partKey + "/" + uuid.New().String() + ".parquet"
		if err := f.store.Put(ctx, key, bytes.NewReader(data), nil); err != nil {
			return fmt.Errorf("storage put %s: %w", key, err)
		}
		sha := parquet.ComputeSHA256(data)
		metaJSON, _ := parquet.MetadataJSON(sha, int64(len(data)), n)
		_ = f.store.Put(ctx, key+".sha256", bytes.NewReader(metaJSON), nil)
	}
	return nil
}
