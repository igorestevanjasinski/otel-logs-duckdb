package audit

import "fmt"

const (
	MaxStringLen = 4096
)

// Validate checks required fields and value constraints.
// Returns nil if valid, or an error describing the first violation.
func (e *Event) Validate() error {
	if e.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}
	if e.TenantID == "" {
		return fmt.Errorf("tenant_id is required")
	}
	if e.Service == "" {
		return fmt.Errorf("service is required")
	}
	if e.Action == "" {
		return fmt.Errorf("action is required")
	}
	if len(e.TenantID) > MaxStringLen || len(e.Service) > MaxStringLen || len(e.Action) > MaxStringLen {
		return fmt.Errorf("string field exceeds max length %d", MaxStringLen)
	}
	valid := false
	for _, o := range ValidOutcomes {
		if e.Outcome == o {
			valid = true
			break
		}
	}
	if e.Outcome != "" && !valid {
		return fmt.Errorf("outcome must be one of %v", ValidOutcomes)
	}
	return nil
}

// Normalize sets defaults (e.g. outcome unknown) before validation.
func (e *Event) Normalize() {
	if e.Outcome == "" {
		e.Outcome = "unknown"
	}
}
