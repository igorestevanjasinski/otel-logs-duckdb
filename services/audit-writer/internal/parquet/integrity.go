package parquet

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Metadata holds file integrity and stats for a written Parquet file.
type Metadata struct {
	SHA256  string `json:"sha256"`
	Size    int64  `json:"size"`
	Records int    `json:"records"`
}

// ComputeSHA256 returns the hex-encoded SHA256 hash of data.
func ComputeSHA256(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// MetadataJSON returns Metadata as JSON bytes.
func MetadataJSON(sha256Hex string, size int64, records int) ([]byte, error) {
	m := Metadata{SHA256: sha256Hex, Size: size, Records: records}
	return json.Marshal(m)
}
