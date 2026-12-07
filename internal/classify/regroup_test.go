package classify

import (
	"testing"
	"time"
)

func msg(id, app int64, from, subject, ev string) RegroupMsg {
	return RegroupMsg{ID: id, AppID: app, From: from, Subject: subject, EventType: ev, ReceivedAt: time.Unix(1_700_000_000+id, 0)}
}

func finalApp(p RegroupPlan, m RegroupMsg) int64 {
	if to, ok := p.Assign[m.ID]; ok {
		return to
	}
	return m.AppID
}

func TestPlanRegroup_interviewRoundsAndPersonNameCompany(t *testing.T) {
	apps := []RegroupApp{
		{ID: 1, Company: "Initech", Role: "Software Engineer - 1 (Backend)", Status: "interview"},
		{ID: 2, Company: "Pat Lee", Role: "", Status: "interview"},
		{ID: 3, Company: "Initech", Role: "", Status: "interview"},
		{ID: 4, Company: "Initech", Role: "SDE - 1", Status: "interview"},
	}
	msgs := []RegroupMsg{
		msg(10, 1, "Jobs <jobs@board.example>", "Software Engineer at Initech", "other"),
		msg(11, 1, "Hiring <h@initech.example>", "Interview with Initech @ Mon 30 Nov 2026 5pm - 6pm (IST) (me@example.com)", "interview_invite"),
		msg(20, 2, "Pat Lee <pat@initech.example>", "Invitation: Interview with Initech @ Wed 2 Dec 2026 4pm - 5pm (IST) (me@example.com)", "interview_invite"),
		msg(30, 3, "Pat Lee <pat@initech.example>", "Invitation: Interview with Initech @ Mon 30 Nov 2026 5pm - 6pm (IST) (me@example.com)", "interview_invite"),
		msg(40, 4, "Sam <sam@initech.example>", "Invitation from an unknown sender: Interview with Initech @ Fri 11 Dec 2026 4pm - 5pm (IST) (me@example.com)", "interview_invite"),
	}
	p := PlanRegroup(apps, msgs)

	// Every Initech message ends up in one application.
	final := map[int64]bool{}
	for _, m := range msgs {
		final[finalApp(p, m)] = true
	}
	if len(final) != 1 {
		t.Fatalf("expected one surviving application, got %v (plan %+v)", final, p)
	}
	// The person-named application is emptied and removed.
	del := map[int64]bool{}
	for _, id := range p.DeleteEmpty {
		del[id] = true
	}
	if !del[2] {
		t.Errorf("app 2 (person name) should be deleted when empty: %+v", p.DeleteEmpty)
	}
}

func TestPlanRegroup_movesForeignCompanyMailAndRepairsRole(t *testing.T) {
	apps := []RegroupApp{
		{ID: 5, Company: "Example Labs", Role: "Team Lead", Status: "replied"},
		{ID: 6, Company: "Globex", Role: "Team Lead", Status: "interview"},
		{ID: 7, Company: "Globex for Team Lead", Role: "Team Lead", Status: "applied"},
		{ID: 8, Company: "Example Labs", Role: "SDE-II", Status: "applied"},
	}
	msgs := []RegroupMsg{
		msg(1, 5, "Cal <cal@platform.example>", "Invitation from an unknown sender: SDE-II | Example Labs @ Mon 16 Nov 2026 8:30pm - 9:30pm (IST) (me@example.com)", "interview_invite"),
		msg(2, 5, "Jane Doe <jane.doe@staffing.example>", "Invitation from an unknown sender: Team Lead _ Interview R1 - Globex @ Thu 3 Dec 2026 12pm - 12:30pm (IST) (me@example.com)", "interview_invite"),
		msg(3, 5, "Me <me@example.com>", "Re: Invitation from an unknown sender: Team Lead _ Interview R1 - Globex @ Thu 3 Dec 2026 12pm - 12:30pm (IST) (me@example.com)", "acknowledged"),
		msg(4, 6, "Jane Doe <jane.doe@staffing.example>", "Updated invitation: Team Lead _ Interview R2 - Globex @ Fri 4 Dec 2026 12pm - 12:45pm (IST) (me@example.com)", "interview_invite"),
		msg(5, 7, "Agency <a@agency.example>", "A quick update on your Application at Globex for Team Lead", "applied"),
		msg(6, 8, "Cal <cal@platform.example>", "Your interview with Example Labs", "interview_invite"),
	}
	p := PlanRegroup(apps, msgs)

	g1, g2, g3, g4 := finalApp(p, msgs[1]), finalApp(p, msgs[2]), finalApp(p, msgs[3]), finalApp(p, msgs[4])
	if g1 != g2 || g2 != g3 || g3 != g4 {
		t.Fatalf("all Globex mail should share one application: %d %d %d %d", g1, g2, g3, g4)
	}
	if g1 == 5 {
		t.Fatal("Globex mail must leave the Example Labs application")
	}
	// The Example Labs messages end up together (apps 5 and 8 merge once the role is repaired).
	if finalApp(p, msgs[0]) != finalApp(p, msgs[5]) {
		t.Fatalf("Example Labs mail should merge: %d vs %d", finalApp(p, msgs[0]), finalApp(p, msgs[5]))
	}
	// Surviving Globex app has its name cleaned.
	for _, r := range p.Renames {
		if r.Company == "Globex for Team Lead" {
			t.Errorf("company not cleaned: %+v", r)
		}
	}
}

func TestPlanRegroup_keepsDifferentRolesApart(t *testing.T) {
	apps := []RegroupApp{
		{ID: 1, Company: "Acme", Role: "Backend Engineer", Status: "applied"},
		{ID: 2, Company: "Acme", Role: "Marketing Manager", Status: "applied"},
	}
	msgs := []RegroupMsg{
		msg(1, 1, "a@acme.example", "Thank you for applying to Acme", "applied"),
		msg(2, 2, "a@acme.example", "Thank you for applying to Acme", "applied"),
	}
	p := PlanRegroup(apps, msgs)
	if len(p.Merges) != 0 || len(p.Assign) != 0 {
		t.Fatalf("unrelated roles must not merge: %+v", p)
	}
}

func TestPlanRegroup_neverDeletesAppsWithNotes(t *testing.T) {
	apps := []RegroupApp{
		{ID: 1, Company: "Pat Lee", Notes: "call back on Monday", Status: "interview"},
		{ID: 2, Company: "Initech", Status: "interview"},
	}
	msgs := []RegroupMsg{
		msg(1, 1, "Pat Lee <pat@initech.example>", "Invitation: Interview with Initech @ Wed 2 Dec 2026 4pm - 5pm (IST) (me@example.com)", "interview_invite"),
		msg(2, 2, "x@initech.example", "Interview with Initech @ Mon 30 Nov 2026 5pm - 6pm (IST)", "interview_invite"),
	}
	p := PlanRegroup(apps, msgs)
	for _, id := range p.DeleteEmpty {
		if id == 1 {
			t.Fatal("application with notes must not be deleted")
		}
	}
}

func TestPlanRegroup_idempotentWhenAlreadyClean(t *testing.T) {
	apps := []RegroupApp{{ID: 1, Company: "Acme", Role: "Backend Engineer", Status: "applied"}}
	msgs := []RegroupMsg{msg(1, 1, "a@acme.example", "Thank you for applying to Acme", "applied")}
	if p := PlanRegroup(apps, msgs); !p.Empty() {
		t.Fatalf("expected empty plan: %+v", p)
	}
}

func TestRolesCompatible(t *testing.T) {
	yes := [][2]string{{"SDE - 1", "Software Engineer - 1 (Backend)"}, {"", "Anything"}, {"Backend Developer", "Backend Engineer"}}
	for _, c := range yes {
		if !rolesCompatible(c[0], c[1]) {
			t.Errorf("%q ~ %q should be compatible", c[0], c[1])
		}
	}
	no := [][2]string{{"Backend Engineer", "Marketing Manager"}, {"SDE-II", "Technical Team Lead"}}
	for _, c := range no {
		if rolesCompatible(c[0], c[1]) {
			t.Errorf("%q ~ %q should differ", c[0], c[1])
		}
	}
}

func TestPlanRegroup_offerThreadJoinsInterviewedApplication(t *testing.T) {
	apps := []RegroupApp{
		{ID: 1, Company: "Acme Corp", Role: "Backend developer (Golang)", Status: "interview"},
		{ID: 2, Company: "Acme Corp", Role: "Software Engineer - Backend", Status: "offer"},
	}
	msgs := []RegroupMsg{
		msg(1, 1, "hr@acme.example", "Interview Invite : Acme Corp", "interview_invite"),
		msg(2, 1, "hr@acme.example", "Re: Interview Invite : Acme Corp", "interview_invite"),
		msg(9, 2, "hr@acme.example", "Congratulations from Acme Corp! | Document Request for Offer Rollout", "offer"),
	}
	p := PlanRegroup(apps, msgs)
	if finalApp(p, msgs[2]) != finalApp(p, msgs[0]) {
		t.Fatalf("offer should join the interviewed application: %+v", p)
	}
}

func TestPlanRegroup_progressionNeedsRightShape(t *testing.T) {
	// Both have an application confirmation: two real applications, keep apart.
	apps := []RegroupApp{
		{ID: 1, Company: "Acme Corp", Role: "Backend developer", Status: "interview"},
		{ID: 2, Company: "Acme Corp", Role: "Marketing Manager", Status: "offer"},
	}
	msgs := []RegroupMsg{
		msg(1, 1, "hr@acme.example", "Thank you for applying to Acme Corp", "applied"),
		msg(2, 1, "hr@acme.example", "Interview with Acme Corp", "interview_invite"),
		msg(3, 2, "hr@acme.example", "Thank you for applying to Acme Corp", "applied"),
		msg(4, 2, "hr@acme.example", "Offer from Acme Corp", "offer"),
	}
	if p := PlanRegroup(apps, msgs); len(p.Merges) != 0 {
		t.Fatalf("applications with their own confirmations must stay separate: %+v", p)
	}
	// Offer thread older than the interview thread is not a progression.
	apps2 := []RegroupApp{
		{ID: 1, Company: "Acme Corp", Role: "Backend developer", Status: "offer"},
		{ID: 2, Company: "Acme Corp", Role: "Data Scientist", Status: "interview"},
	}
	msgs2 := []RegroupMsg{
		msg(1, 1, "hr@acme.example", "Offer from Acme Corp", "offer"),
		msg(9, 2, "hr@acme.example", "Interview Invite : Acme Corp", "interview_invite"),
	}
	if p := PlanRegroup(apps2, msgs2); len(p.Merges) != 0 {
		t.Fatalf("an older offer must not absorb a later interview: %+v", p)
	}
}
