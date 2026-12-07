package classify

import (
	"testing"
	"time"
)

func TestPickApplication_byThread(t *testing.T) {
	byThread := map[string]int64{"thread-1": 42}
	id, ok := PickApplication("thread-1", "Acme", "Engineer", byThread, nil)
	if !ok || id != 42 {
		t.Fatalf("got id=%d ok=%v", id, ok)
	}
}

func TestPickApplication_byCompanyRole(t *testing.T) {
	apps := []ApplicationCandidate{
		{ID: 7, Company: "Stripe", Role: "Backend Engineer"},
	}
	id, ok := PickApplication("thread-new", "stripe", "backend engineer", map[string]int64{}, apps)
	if !ok || id != 7 {
		t.Fatalf("got id=%d ok=%v", id, ok)
	}
}

func TestSimilarCompanyRole(t *testing.T) {
	if !SimilarCompanyRole("Google", "Backend Engineer", "google", "backend engineer") {
		t.Fatal("expected similar")
	}
	if SimilarCompanyRole("Google", "PM", "Amazon", "PM") {
		t.Fatal("expected different companies")
	}
}

func TestDeriveActivity_awaitingReply(t *testing.T) {
	in := mustTime("2026-01-10")
	out := mustTime("2026-01-08")
	msgs := []MessageActivity{
		{Direction: "in", ReceivedAt: in},
		{Direction: "out", ReceivedAt: out},
	}
	act := DeriveActivity(msgs, nil)
	if !act.AwaitingMyReply {
		t.Fatal("expected awaiting reply")
	}
}

func TestExtractEventDetails_ics(t *testing.T) {
	body := "BEGIN:VCALENDAR\nDTSTART:20261115T140000Z\nEND:VCALENDAR"
	d := ExtractEventDetails(body)
	if d.InterviewAt == nil {
		t.Fatal("expected interview_at")
	}
}

func TestPickApplicationForEvent_followUpJoinsSingleActiveApp(t *testing.T) {
	apps := []ApplicationCandidate{
		{ID: 1, Company: "Acme Corp", Role: "Software Engineer - 1 (Backend)", Status: "interview"},
	}
	// Round 2 arrives on a new thread, names the role differently.
	id, ok := PickApplicationForEvent(EventInterviewInvite, "t-new", "Acme Corp", "SDE - 1", map[string]int64{}, apps)
	if !ok || id != 1 {
		t.Fatalf("got id=%d ok=%v", id, ok)
	}
	// Role missing entirely also joins.
	id, ok = PickApplicationForEvent(EventInterviewInvite, "t-new2", "Acme Corp", "", map[string]int64{}, apps)
	if !ok || id != 1 {
		t.Fatalf("empty role: got id=%d ok=%v", id, ok)
	}
}

func TestPickApplicationForEvent_staysStrictWhenAmbiguousOrNotFollowUp(t *testing.T) {
	two := []ApplicationCandidate{
		{ID: 1, Company: "Acme Corp", Role: "Backend Engineer", Status: "interview"},
		{ID: 2, Company: "Acme Corp", Role: "Data Engineer", Status: "applied"},
	}
	if _, ok := PickApplicationForEvent(EventInterviewInvite, "t", "Acme Corp", "Platform Lead", map[string]int64{}, two); ok {
		t.Fatal("two active apps with different roles must not merge")
	}
	one := two[:1]
	if _, ok := PickApplicationForEvent(EventApplied, "t", "Acme Corp", "Platform Lead", map[string]int64{}, one); ok {
		t.Fatal("a new 'applied' confirmation must not join an existing app with a different role")
	}
	rejected := []ApplicationCandidate{{ID: 1, Company: "Acme Corp", Role: "Backend Engineer", Status: "rejected"}}
	if _, ok := PickApplicationForEvent(EventInterviewInvite, "t", "Acme Corp", "Platform Lead", map[string]int64{}, rejected); ok {
		t.Fatal("should not revive a rejected application")
	}
	if _, ok := PickApplicationForEvent(EventInterviewInvite, "t", "Greenhouse", "x", map[string]int64{}, []ApplicationCandidate{{ID: 3, Company: "Greenhouse", Status: "applied"}}); ok {
		t.Fatal("ATS brand names must never be merge keys")
	}
}

func TestDeriveActivity_noReplyAndRejected(t *testing.T) {
	now := time.Now().UTC()
	auto := []MessageActivity{{Direction: "in", ReceivedAt: now, EventType: EventAcknowledged, NoReply: true}}
	if DeriveActivity(auto, nil).AwaitingMyReply {
		t.Fatal("an automated no-reply mail must not be awaiting a reply")
	}
	human := []MessageActivity{{Direction: "in", ReceivedAt: now, EventType: EventInterviewInvite}}
	if !DeriveActivity(human, nil).AwaitingMyReply {
		t.Fatal("a human message should await a reply")
	}
}

func TestIsNoReplySender(t *testing.T) {
	yes := []string{"Acme Hiring <no-reply@ashbyhq.example>", "noreply@acme.example", "Jobs <jobs-noreply@board.example>", "Notifications <notifications@acme.example>"}
	for _, s := range yes {
		if !IsNoReplySender(s) {
			t.Errorf("%q should be no-reply", s)
		}
	}
	for _, s := range []string{"Pat Lee <pat@acme.example>", "recruiter@acme.example"} {
		if IsNoReplySender(s) {
			t.Errorf("%q should not be no-reply", s)
		}
	}
}

func TestStatusFromEvent_acknowledgementIsStillApplied(t *testing.T) {
	if got := StatusFromEvent(EventAcknowledged); got != "applied" {
		t.Fatalf("got %q", got)
	}
}
