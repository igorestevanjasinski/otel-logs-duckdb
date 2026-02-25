package storage

import (
	"context"
	"io"
)

// Storage abstracts writing objects (Parquet files, metadata) to a backend.
type Storage interface {
	// Put uploads the reader content to the given key.
	// metadata can be used for content-type or custom headers.
	Put(ctx context.Context, key string, r io.Reader, metadata map[string]string) error
}
