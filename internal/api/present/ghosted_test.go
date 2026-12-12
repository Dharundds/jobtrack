package present

import (
	"testing"
	"time"
)

func TestIsGhosted(t *testing.T) {
	soon := time.Now().Add(48 * time.Hour)
	quiet := ApplicationJSON{Status: "applied", DaysSinceLastActivity: GhostedAfterDays}

	cases := []struct {
		name string
		edit func(*ApplicationJSON)
		want bool
	}{
		{"quiet for two weeks", func(*ApplicationJSON) {}, true},
		{"still recent", func(a *ApplicationJSON) { a.DaysSinceLastActivity = GhostedAfterDays - 1 }, false},
		{"reply owed by me", func(a *ApplicationJSON) { a.AwaitingMyReply = true }, false},
		{"interview coming up", func(a *ApplicationJSON) { a.NextInterviewAt = &soon }, false},
		{"rejected", func(a *ApplicationJSON) { a.Status = "rejected" }, false},
		{"interviewing", func(a *ApplicationJSON) { a.Status = "interview" }, false},
	}
	for _, c := range cases {
		a := quiet
		c.edit(&a)
		if got := isGhosted(a); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
