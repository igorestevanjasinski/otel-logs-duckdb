package filters

import "time"

// Filters holds CLI filter values for the audit query.
type Filters struct {
	Tenant  string
	Service string
	Action  string
	From    time.Time
	To      time.Time
	Search  string
	Limit   int
}

// HasTimeRange returns true if From or To were set (non-zero).
func (f *Filters) HasTimeRange() bool {
	return !f.From.IsZero() || !f.To.IsZero()
}

// HasSearch returns true if a search string was provided.
func (f *Filters) HasSearch() bool {
	return f.Search != ""
}

// HasPartitionFilters returns true if tenant, service, or action are set.
func (f *Filters) HasPartitionFilters() bool {
	return f.Tenant != "" || f.Service != "" || f.Action != ""
}
