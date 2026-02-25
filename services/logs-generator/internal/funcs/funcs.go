package funcs

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/P1llus/genlog"
)

// CustomFunctions returns template functions for audit-like log generation.
// TraceID: 32 hex chars (OTLP/W3C trace ID format)
// SpanID: 16 hex chars (OTLP span ID format)
// UUID: RFC 4122 UUID v4
func CustomFunctions() map[string]genlog.TemplateFunc {
	return map[string]genlog.TemplateFunc{
		"TraceID": traceID,
		"SpanID":  spanID,
		"UUID":    uuid,
	}
}

func traceID(_ ...string) string {
	return randomHex(32)
}

func spanID(_ ...string) string {
	return randomHex(16)
}

func uuid(_ ...string) string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "00000000-0000-0000-0000-000000000000"
	}
	// UUID v4: set version (4) and variant bits
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%12x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func randomHex(n int) string {
	bytesNeeded := (n + 1) / 2
	b := make([]byte, bytesNeeded)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString(make([]byte, bytesNeeded))[:n]
	}
	h := hex.EncodeToString(b)
	if len(h) > n {
		return h[:n]
	}
	return h
}
