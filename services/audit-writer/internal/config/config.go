package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds audit-writer configuration from env (or defaults).
type Config struct {
	// Kafka
	KafkaBrokers []string
	KafkaGroupID string
	KafkaTopic   string

	// Buffer / flush
	FlushSizeBytes int
	FlushInterval  time.Duration

	// Storage (S3/MinIO)
	StorageKind     string // "s3" or "local"
	S3Endpoint      string
	S3Region        string
	S3Bucket        string
	S3AccessKey     string
	S3SecretKey     string
	S3PathStyle     bool
	LocalBasePath   string

	// HTTP server (health, metrics)
	HTTPAddr string
}

// Load reads config from environment.
func Load() *Config {
	c := &Config{}
	c.KafkaBrokers = splitEnv("KAFKA_BROKERS", "localhost:9092")
	c.KafkaGroupID = getEnv("KAFKA_GROUP_ID", "audit-writer")
	c.KafkaTopic = getEnv("KAFKA_TOPIC", "logs")
	c.FlushSizeBytes = getEnvInt("FLUSH_SIZE_BYTES", 32*1024)         // 32KB default (dev); use 128*1024*1024 for prod
	c.FlushInterval = getEnvDuration("FLUSH_INTERVAL", 30*time.Second) // 30s default (dev); use 5m for prod
	c.StorageKind = getEnv("STORAGE_KIND", "s3")
	c.S3Endpoint = getEnv("S3_ENDPOINT", "http://localhost:9000")
	c.S3Region = getEnv("S3_REGION", "us-east-1")
	c.S3Bucket = getEnv("S3_BUCKET", "audit-logs")
	c.S3AccessKey = getEnv("S3_ACCESS_KEY", "minioadmin")
	c.S3SecretKey = getEnv("S3_SECRET_KEY", "minioadmin")
	c.S3PathStyle = getEnvBool("S3_PATH_STYLE", true)
	c.LocalBasePath = getEnv("LOCAL_BASE_PATH", "./data/audit-logs")
	c.HTTPAddr = getEnv("HTTP_ADDR", ":8080")
	return c
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func getEnvBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		return v == "1" || v == "true" || v == "yes"
	}
	return def
}

func getEnvDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func splitEnv(key, def string) []string {
	v := getEnv(key, def)
	if v == "" {
		return nil
	}
	var out []string
	for _, s := range strings.Split(v, ",") {
		if t := strings.TrimSpace(s); t != "" {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return []string{def}
	}
	return out
}
