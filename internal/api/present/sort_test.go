package present

import (
	"testing"
	"time"
)

func ts(s string) *time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return &t
}

func ids(apps []ApplicationJSON) []int64 {
	out := make([]int64, len(apps))
	for i, a := range apps {
		out[i] = a.ID
	}
	return out
}

func equal(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sample() []ApplicationJSON {
	return []ApplicationJSON{
		{ID: 1, Company: "beta", Status: "applied", AppliedAt: ts("2026-01-10T00:00:00Z"), LastInboundAt: ts("2026-03-01T00:00:00Z")},
		{ID: 2, Company: "Alpha", Status: "rejected", AppliedAt: ts("2026-02-10T00:00:00Z"), LastOutboundAt: ts("2026-04-01T00:00:00Z")},
		{ID: 3, Company: "gamma", Status: "applied", UpdatedAt: ts("2026-02-01T00:00:00Z").UTC()},
	}
}

func TestSortLastActivityDefaultNewestFirst(t *testing.T) {
	apps := sample()
	SortApplications(apps, "", "")
	if got := ids(apps); !equal(got, []int64{2, 1, 3}) {
		t.Fatalf("got %v", got)
	}
}

func TestSortAppliedAtMissingLastBothDirections(t *testing.T) {
	apps := sample()
	SortApplications(apps, SortAppliedAt, SortDesc)
	if got := ids(apps); !equal(got, []int64{2, 1, 3}) {
		t.Fatalf("desc got %v", got)
	}
	SortApplications(apps, SortAppliedAt, SortAsc)
	if got := ids(apps); !equal(got, []int64{1, 2, 3}) {
		t.Fatalf("asc got %v", got)
	}
}

func TestSortCompanyCaseInsensitive(t *testing.T) {
	apps := sample()
	SortApplications(apps, SortCompany, SortAsc)
	if got := ids(apps); !equal(got, []int64{2, 1, 3}) {
		t.Fatalf("got %v", got)
	}
}

func TestSortTieBreaksOnIDDescending(t *testing.T) {
	apps := []ApplicationJSON{{ID: 1, Status: "applied"}, {ID: 5, Status: "applied"}, {ID: 3, Status: "applied"}}
	SortApplications(apps, SortStatus, SortAsc)
	if got := ids(apps); !equal(got, []int64{5, 3, 1}) {
		t.Fatalf("got %v", got)
	}
}

func TestDefaultSortDir(t *testing.T) {
	if DefaultSortDir(SortAppliedAt) != SortDesc || DefaultSortDir(SortCompany) != SortAsc {
		t.Fatal("unexpected default directions")
	}
}
