package query

import (
	"fmt"
	"strings"

	"audit-query/internal/filters"
)

// BuildSQL returns a SQL query and args for DuckDB read_parquet.
// parquetSource is either a single path/glob or, for S3, multiple globs from BuildS3Globs.
// Hive partitioning is assumed: service, year, month, day.
// Uses ? placeholders for database/sql compatibility.
func BuildSQL(parquetSource string, f *filters.Filters) (string, []interface{}) {
	sourceExpr := quoteLiteral(parquetSource)
	base := fmt.Sprintf("SELECT * FROM read_parquet(%s, hive_partitioning=1)", sourceExpr)
	return buildSQLWithSource(base, f)
}

// BuildSQLFromGlobs builds SQL when using multiple S3 globs (narrower listing).
func BuildSQLFromGlobs(globs []string, f *filters.Filters) (string, []interface{}) {
	var sourceExpr string
	if len(globs) == 1 {
		sourceExpr = quoteLiteral(globs[0])
	} else {
		parts := make([]string, len(globs))
		for i, g := range globs {
			parts[i] = quoteLiteral(g)
		}
		sourceExpr = "[" + strings.Join(parts, ", ") + "]"
	}
	base := fmt.Sprintf("SELECT * FROM read_parquet(%s, hive_partitioning=1)", sourceExpr)
	return buildSQLWithSource(base, f)
}

func buildSQLWithSource(base string, f *filters.Filters) (string, []interface{}) {

	var conditions []string
	var args []interface{}

	if f.Tenant != "" {
		conditions = append(conditions, "tenant_id = ?")
		args = append(args, f.Tenant)
	}
	if f.Service != "" {
		conditions = append(conditions, "service = ?")
		args = append(args, f.Service)
	}
	if f.Action != "" {
		conditions = append(conditions, "action = ?")
		args = append(args, f.Action)
	}
	if !f.From.IsZero() {
		conditions = append(conditions, "timestamp >= ?")
		args = append(args, f.From)
	}
	if !f.To.IsZero() {
		conditions = append(conditions, "timestamp <= ?")
		args = append(args, f.To)
	}
	if f.Search != "" {
		likePattern := escapeLikePattern(f.Search)
		conditions = append(conditions, "(message LIKE ? OR action LIKE ? OR resource LIKE ? OR actor_id LIKE ?)")
		pattern := "%" + likePattern + "%"
		args = append(args, pattern, pattern, pattern, pattern)
	}

	if len(conditions) > 0 {
		base += " WHERE " + strings.Join(conditions, " AND ")
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 1000
	}
	base += " LIMIT ?"
	args = append(args, limit)

	return base, args
}

// quoteLiteral escapes a string for use as a single-quoted SQL string literal.
func quoteLiteral(s string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(s, "\\", "\\\\"), "'", "''") + "'"
}

// escapeLikePattern escapes % and _ so they are treated as literal in LIKE.
func escapeLikePattern(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}
