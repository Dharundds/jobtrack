package present

import (
	"sort"
	"strings"
	"time"
)

// Sort fields accepted by the applications list.
const (
	SortLastActivity = "last_activity"
	SortAppliedAt    = "applied_at"
	SortCompany      = "company"
	SortRole         = "role"
	SortStatus       = "status"
)

// Sort directions.
const (
	SortAsc  = "asc"
	SortDesc = "desc"
)

// ValidSortField reports whether f is a supported sort field.
func ValidSortField(f string) bool {
	switch f {
	case SortLastActivity, SortAppliedAt, SortCompany, SortRole, SortStatus:
		return true
	}
	return false
}

// DefaultSortDir is the natural direction for a field: dates newest first, text A–Z.
func DefaultSortDir(field string) string {
	switch field {
	case SortCompany, SortRole, SortStatus:
		return SortAsc
	}
	return SortDesc
}

// LastActivityAt is the latest mail timestamp (inbound/outbound), then applied, then updated.
func LastActivityAt(app ApplicationJSON) time.Time {
	var latest time.Time
	if app.LastInboundAt != nil && app.LastInboundAt.After(latest) {
		latest = *app.LastInboundAt
	}
	if app.LastOutboundAt != nil && app.LastOutboundAt.After(latest) {
		latest = *app.LastOutboundAt
	}
	if !latest.IsZero() {
		return latest
	}
	if app.AppliedAt != nil {
		return *app.AppliedAt
	}
	return app.UpdatedAt
}

// SortApplications sorts in place by field and dir. Unknown values fall back to
// last activity, newest first. Missing applied dates always sort last, and ties
// break on id descending so the order is stable.
func SortApplications(apps []ApplicationJSON, field, dir string) {
	if !ValidSortField(field) {
		field = SortLastActivity
	}
	if dir != SortAsc && dir != SortDesc {
		dir = DefaultSortDir(field)
	}
	asc := dir == SortAsc

	cmpTime := func(a, b time.Time) int {
		switch {
		case a.Before(b):
			return -1
		case a.After(b):
			return 1
		}
		return 0
	}
	cmpText := func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	}

	sort.SliceStable(apps, func(i, j int) bool {
		a, b := apps[i], apps[j]
		var c int
		switch field {
		case SortAppliedAt:
			switch {
			case a.AppliedAt == nil && b.AppliedAt == nil:
			case a.AppliedAt == nil:
				return false // missing dates last, regardless of direction
			case b.AppliedAt == nil:
				return true
			default:
				c = cmpTime(*a.AppliedAt, *b.AppliedAt)
			}
		case SortCompany:
			c = cmpText(a.Company, b.Company)
		case SortRole:
			c = cmpText(a.Role, b.Role)
		case SortStatus:
			c = cmpText(a.Status, b.Status)
		default:
			c = cmpTime(LastActivityAt(a), LastActivityAt(b))
		}
		if c != 0 {
			if asc {
				return c < 0
			}
			return c > 0
		}
		return a.ID > b.ID
	})
}
