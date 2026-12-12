package classify_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/dharundds/jobtrack/internal/classify"
	"github.com/dharundds/jobtrack/internal/store"
	"github.com/rs/zerolog"
)

func TestIsClearRejection(t *testing.T) {
	yes := []string{
		"Unfortunately, we have decided not to move forward with your application.",
		"We have decided to pursue other candidates.",
		"We will not be proceeding.",
		"After review we are moving forward with other applicants.",
		"We regret to inform you the role is closed.",
		"At this moment, we have identified another candidate for the role.",
		"You’ve not been selected.",
	}
	no := []string{
		"Thank you for applying. Unfortunately we cannot reply to everyone.",
		"If you are not selected to move forward, we will keep your profile on file.",
		"Your application will be taken into careful consideration.",
		"We will move forward with next steps soon.",
	}
	for _, s := range yes {
		if !classify.IsClearRejection(s) {
			t.Errorf("want rejection: %q", s)
		}
	}
	for _, s := range no {
		if classify.IsClearRejection(s) {
			t.Errorf("false positive: %q", s)
		}
	}
}

func TestBackfillBodies_findsHiddenRejection(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := store.RunMigrations(st.DB, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatal(err)
	}
	appID, _ := st.CreateApplication(ctx, "Globex", "Engineer", "applied", nil)
	add := func(gmailID, event string, at time.Time) {
		mid, err := st.InsertMessage(ctx, store.MessageInsert{
			GmailID: gmailID, ThreadID: "t1", Direction: "in", FromAddr: "Globex <globex@myworkday.com>",
			Subject: "Globex - Application Update", Snippet: "Thank you for your interest", ReceivedAt: at,
		})
		if err != nil {
			t.Fatal(err)
		}
		_ = st.UpdateMessageClassification(ctx, mid, appID, event, "llm")
		_ = st.InsertEvent(ctx, appID, mid, event, at, "{}")
	}
	now := time.Now()
	add("a", classify.EventApplied, now.Add(-48*time.Hour))
	add("b", classify.EventAcknowledged, now.Add(-24*time.Hour))

	bodies := map[string]string{
		"a": "We received your application.",
		"b": "Thank you for your interest in this position. Unfortunately, we have decided not to move forward with your application.",
	}
	fetch := func(_ context.Context, id string) (string, error) { return bodies[id], nil }

	filled, rejected, failed, err := classify.BackfillBodies(ctx, st, fetch, "me@example.com", zerolog.Nop())
	if err != nil || filled != 2 || rejected != 1 || failed != 0 {
		t.Fatalf("filled=%d rejected=%d failed=%d err=%v", filled, rejected, failed, err)
	}
	app, _ := st.GetApplication(ctx, appID)
	if app.Status != "rejected" {
		t.Fatalf("status = %q", app.Status)
	}
}

func TestLatestStatus_acknowledgementDoesNotDemote(t *testing.T) {
	got := classify.LatestStatusFromEvents([]classify.EventRecord{
		{Type: classify.EventInterviewInvite}, {Type: classify.EventAcknowledged},
	})
	if got != "interview" {
		t.Fatalf("status = %q", got)
	}
}
