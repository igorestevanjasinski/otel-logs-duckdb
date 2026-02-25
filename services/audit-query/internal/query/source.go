package query

import (
	"fmt"
	"time"
)

// MaxGlobs limits how many partition prefixes we generate (avoids huge lists for huge date ranges).
const MaxGlobs = 48 // e.g. 4 years by month

// BuildS3Globs returns S3 glob pattern(s) to reduce listing and reads.
// Uses Hive layout: service=X/year=Y/month=M/day=D/uuid.parquet.
// When service is set we can narrow by path; with from/to we add year/month prefixes per month.
func BuildS3Globs(bucket, service string, from, to time.Time) []string {
	base := "s3://" + bucket
	if service == "" {
		// Partition starts with service=; without --service we cannot narrow by path.
		return []string{base + "/**/*.parquet"}
	}
	base += "/service=" + service

	hasRange := !from.IsZero() && !to.IsZero()
	if !hasRange {
		return []string{base + "/**/*.parquet"}
	}

	// One glob per month in range so DuckDB only lists/reads those partitions.
	start := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := to
	var globs []string
	for d := start; !d.After(end) && len(globs) < MaxGlobs; d = addMonth(d) {
		y, m := d.Year(), d.Month()
		globs = append(globs, fmt.Sprintf("%s/year=%04d/month=%02d/**/*.parquet", base, y, int(m)))
	}
	if len(globs) == 0 {
		return []string{base + "/**/*.parquet"}
	}
	return globs
}

func addMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
}
