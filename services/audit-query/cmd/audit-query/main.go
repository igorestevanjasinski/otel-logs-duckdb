package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"time"

	"audit-query/internal/filters"
	"audit-query/internal/output"
	"audit-query/internal/query"
)

func main() {
	tenant := flag.String("tenant", "", "Filter by tenant_id")
	service := flag.String("service", "", "Filter by service")
	action := flag.String("action", "", "Filter by action")
	from := flag.String("from", "", "Filter from timestamp (RFC3339)")
	to := flag.String("to", "", "Filter to timestamp (RFC3339)")
	search := flag.String("search", "", "Search string in message, action, resource, actor_id")
	limit := flag.Int("limit", 1000, "Max rows to return")

	bucket := flag.String("bucket", "audit-logs", "S3 bucket name")
	path := flag.String("path", "", "Local path or file:// for Parquet files (overrides S3)")
	endpoint := flag.String("endpoint", "http://localhost:9000", "S3 endpoint (default: MinIO local)")
	region := flag.String("region", "us-east-1", "S3 region")
	accessKey := flag.String("access-key", "", "S3 access key (or S3_ACCESS_KEY)")
	secretKey := flag.String("secret-key", "", "S3 secret key (or S3_SECRET_KEY)")
	format := flag.String("format", "table", "Output format: json or table")

	flag.Parse()

	if *accessKey == "" {
		*accessKey = os.Getenv("S3_ACCESS_KEY")
	}
	if *secretKey == "" {
		*secretKey = os.Getenv("S3_SECRET_KEY")
	}
	if *accessKey == "" {
		*accessKey = "minioadmin"
	}
	if *secretKey == "" {
		*secretKey = "minioadmin"
	}

	f := &filters.Filters{
		Tenant:  *tenant,
		Service: *service,
		Action:  *action,
		Search:  *search,
		Limit:   *limit,
	}
	if *from != "" {
		t, err := time.Parse(time.RFC3339, *from)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid -from: %v\n", err)
			os.Exit(1)
		}
		f.From = t
	}
	if *to != "" {
		t, err := time.Parse(time.RFC3339, *to)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid -to: %v\n", err)
			os.Exit(1)
		}
		f.To = t
	}

	ctx := context.Background()
	exec, err := query.NewExecutor(ctx, *endpoint, *region, *accessKey, *secretKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "DuckDB init: %v\n", err)
		os.Exit(1)
	}
	defer exec.Close()

	var sqlStr string
	var args []interface{}
	if *path != "" {
		parquetSource := *path
		if len(parquetSource) > 0 && parquetSource[0] != '/' && parquetSource[0] != '.' && len(parquetSource) < 7 {
			parquetSource = "./" + parquetSource
		}
		if len(parquetSource) == 0 || parquetSource[len(parquetSource)-1] != '*' {
			parquetSource = parquetSource + "/*.parquet"
		}
		sqlStr, args = query.BuildSQL(parquetSource, f)
	} else {
		// Restrict S3 listing by partition (service + year/month) to avoid timeouts on large buckets.
		globs := query.BuildS3Globs(*bucket, f.Service, f.From, f.To)
		sqlStr, args = query.BuildSQLFromGlobs(globs, f)
	}
	start := time.Now()
	rows, err := exec.Query(ctx, sqlStr, args...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "query: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		fmt.Fprintf(os.Stderr, "columns: %v\n", err)
		os.Exit(1)
	}

	var result [][]interface{}
	for rows.Next() {
		dest := make([]interface{}, len(columns))
		ptrs := make([]interface{}, len(columns))
		for i := range dest {
			ptrs[i] = &dest[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			fmt.Fprintf(os.Stderr, "scan: %v\n", err)
			os.Exit(1)
		}
		// Dereference for output (e.g. *sql.NullString -> string)
		row := make([]interface{}, len(columns))
		for i := range columns {
			row[i] = deref(dest[i])
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "rows: %v\n", err)
		os.Exit(1)
	}

	switch *format {
	case "json":
		if err := output.WriteJSON(os.Stdout, columns, result); err != nil {
			fmt.Fprintf(os.Stderr, "json: %v\n", err)
			os.Exit(1)
		}
	case "table":
		output.WriteTable(os.Stdout, columns, result)
	default:
		fmt.Fprintf(os.Stderr, "unknown format %q\n", *format)
		os.Exit(1)
	}
	elapsed := time.Since(start)
	fmt.Fprintf(os.Stderr, "Query time: %s (%d rows)\n", elapsed.Round(time.Millisecond), len(result))
}

func deref(v interface{}) interface{} {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case *sql.NullString:
		if x.Valid {
			return x.String
		}
		return nil
	case *sql.NullInt64:
		if x.Valid {
			return x.Int64
		}
		return nil
	case *sql.NullFloat64:
		if x.Valid {
			return x.Float64
		}
		return nil
	case *sql.NullBool:
		if x.Valid {
			return x.Bool
		}
		return nil
	case *sql.NullTime:
		if x.Valid {
			return x.Time
		}
		return nil
	default:
		return v
	}
}
