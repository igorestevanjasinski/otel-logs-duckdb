package buffer

import (
	"context"
	"sync"
	"time"

	"audit-writer/internal/audit"
)

// Flusher is called with a batch of events when the buffer is flushed.
type Flusher func(ctx context.Context, events []*audit.Event) error

// Buffer holds audit events and flushes by size or interval.
type Buffer struct {
	mu       sync.Mutex
	events   []*audit.Event
	flush    Flusher
	maxBytes int
	interval time.Duration
	stopCh   chan struct{}
	doneCh   chan struct{}
}

// New creates a buffer that flushes to flusher when size >= maxBytes or every interval.
func New(maxBytes int, interval time.Duration, flusher Flusher) *Buffer {
	b := &Buffer{
		events:   make([]*audit.Event, 0, 1024),
		flush:    flusher,
		maxBytes: maxBytes,
		interval: interval,
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
	return b
}

// Add appends events and may trigger a flush.
func (b *Buffer) Add(ctx context.Context, events ...*audit.Event) error {
	if len(events) == 0 {
		return nil
	}
	b.mu.Lock()
	b.events = append(b.events, events...)
	size := b.estimateBytes()
	b.mu.Unlock()
	if size >= b.maxBytes {
		return b.Flush(ctx)
	}
	return nil
}

// Flush sends all buffered events to the flusher and clears the buffer.
func (b *Buffer) Flush(ctx context.Context) error {
	b.mu.Lock()
	if len(b.events) == 0 {
		b.mu.Unlock()
		return nil
	}
	batch := b.events
	b.events = make([]*audit.Event, 0, cap(b.events))
	b.mu.Unlock()
	return b.flush(ctx, batch)
}

// Start runs the periodic flush goroutine.
func (b *Buffer) Start() {
	go func() {
		ticker := time.NewTicker(b.interval)
		defer ticker.Stop()
		for {
			select {
			case <-b.stopCh:
				close(b.doneCh)
				return
			case <-ticker.C:
				_ = b.Flush(context.Background())
			}
		}
	}()
}

// Stop stops the ticker and flushes once.
func (b *Buffer) Stop(ctx context.Context) error {
	close(b.stopCh)
	<-b.doneCh
	return b.Flush(ctx)
}

// estimateBytes approximates current buffer size (events count * ~500 bytes).
func (b *Buffer) estimateBytes() int {
	const approxBytesPerEvent = 512
	return len(b.events) * approxBytesPerEvent
}
