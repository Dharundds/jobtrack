// Package demo seeds a throwaway database with fictional applications so the UI
// can be tried (or screenshotted) without connecting a Gmail account.
package demo

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dharundds/jobtrack/internal/store"
)

// Email is the placeholder account shown in demo mode.
const Email = "demo@example.com"

type step struct {
	daysAgo   float64
	event     string // classify.Event* value
	out       bool   // true when the message was sent by the user
	from      string
	subject   string
	body      string
	interview int // days from now for an interview_at detail; 0 = none
}

type app struct {
	company string
	role    string
	steps   []step
}

// Seed fills an empty database. It does nothing when applications already exist
// or a real (non-demo) account is connected, so it can never touch real data.
func Seed(ctx context.Context, st *store.Store) (bool, error) {
	if acc, err := st.GetAccount(ctx); err == nil && acc.Email != Email {
		return false, fmt.Errorf("demo mode refuses to seed a database with a real account (%s); use a separate DB_PATH", acc.Email)
	}
	apps, err := st.ListApplications(ctx)
	if err != nil {
		return false, err
	}
	if len(apps) > 0 {
		return false, nil
	}
	if _, err := st.UpsertAccount(ctx, Email, "demo"); err != nil {
		return false, err
	}

	now := time.Now().UTC()
	n := 0
	for i, a := range fixtures {
		first := now.Add(-time.Duration(a.steps[0].daysAgo*24) * time.Hour)
		appliedAt := first
		appID, err := st.CreateApplication(ctx, a.company, a.role, "applied", &appliedAt)
		if err != nil {
			return false, err
		}
		for j, s := range a.steps {
			at := now.Add(-time.Duration(s.daysAgo*24) * time.Hour)
			dir, from, to := "in", s.from, Email
			if s.out {
				dir, from, to = "out", Email, s.from
			}
			mid, err := st.InsertMessage(ctx, store.MessageInsert{
				GmailID:     fmt.Sprintf("demo-%d-%d", i, j),
				ThreadID:    fmt.Sprintf("demo-thread-%d", i),
				Direction:   dir,
				FromAddr:    from,
				ToAddr:      to,
				Subject:     s.subject,
				Snippet:     s.body,
				BodyExcerpt: s.body,
				ReceivedAt:  at,
			})
			if err != nil {
				return false, err
			}
			if err := st.UpdateMessageClassification(ctx, mid, appID, s.event, "rule"); err != nil {
				return false, err
			}
			details := map[string]any{}
			if s.interview != 0 {
				details["interview_at"] = now.Add(time.Duration(s.interview) * 24 * time.Hour).Format(time.RFC3339)
			}
			dj, _ := json.Marshal(details)
			if err := st.InsertEvent(ctx, appID, mid, s.event, at, string(dj)); err != nil {
				return false, err
			}
			n++
		}
	}
	if err := st.UpdateAccountSync(ctx, "", now.Add(-12*time.Minute).Format(time.RFC3339)); err != nil {
		return false, err
	}
	return n > 0, nil
}
