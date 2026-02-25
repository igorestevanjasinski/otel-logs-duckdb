package query

import (
	"context"
	"database/sql"
	"strings"

	_ "github.com/duckdb/duckdb-go/v2"
)

// Executor runs DuckDB queries against Parquet (S3 or local).
// Uses a single connection so S3 SET options apply to the query.
type Executor struct {
	db   *sql.DB
	conn *sql.Conn
}

// NewExecutor opens an in-memory DuckDB and configures httpfs + S3 if endpoint is set.
func NewExecutor(ctx context.Context, s3Endpoint, s3Region, s3AccessKey, s3SecretKey string) (*Executor, error) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		return nil, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		_ = db.Close()
		return nil, err
	}

	// Load httpfs for S3
	if _, err = conn.ExecContext(ctx, "INSTALL httpfs; LOAD httpfs;"); err != nil {
		_ = conn.Close()
		_ = db.Close()
		return nil, err
	}
	// Single thread: avoid concurrent HTTP GETs that often cause MinIO to drop connections ("Failed to read connection").
	if _, err = conn.ExecContext(ctx, "SET threads=1"); err != nil {
		_ = conn.Close()
		_ = db.Close()
		return nil, err
	}

	// Always set credentials when provided (required for S3/MinIO).
	if s3AccessKey != "" && s3SecretKey != "" {
		for _, stmt := range []string{
			"SET s3_access_key_id='" + escapeSingleQuotes(s3AccessKey) + "'",
			"SET s3_secret_access_key='" + escapeSingleQuotes(s3SecretKey) + "'",
		} {
			if _, err = conn.ExecContext(ctx, stmt); err != nil {
				_ = conn.Close()
				_ = db.Close()
				return nil, err
			}
		}
	}
	// Custom endpoint = MinIO; use path-style and no SSL.
	if s3Endpoint != "" {
		endpoint := stripScheme(s3Endpoint)
		for _, stmt := range []string{
			"SET s3_endpoint='" + escapeSingleQuotes(endpoint) + "'",
			"SET s3_use_ssl=false",
			"SET s3_url_style='path'",
		} {
			if _, err = conn.ExecContext(ctx, stmt); err != nil {
				_ = conn.Close()
				_ = db.Close()
				return nil, err
			}
		}
	}

	return &Executor{db: db, conn: conn}, nil
}

func escapeSingleQuotes(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func stripScheme(endpoint string) string {
	endpoint = strings.TrimPrefix(endpoint, "https://")
	endpoint = strings.TrimPrefix(endpoint, "http://")
	return strings.TrimSuffix(endpoint, "/")
}

// Query runs the given SQL with args and returns *sql.Rows. Caller must Close rows.
func (e *Executor) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return e.conn.QueryContext(ctx, query, args...)
}

// Close closes the DuckDB connection and DB.
func (e *Executor) Close() error {
	if e.conn != nil {
		_ = e.conn.Close()
	}
	return e.db.Close()
}
