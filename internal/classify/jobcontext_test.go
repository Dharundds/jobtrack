package classify_test

import (
	"testing"

	"github.com/dharundds/jobtrack/internal/classify"
)

func TestHasJobContext(t *testing.T) {
	yes := [][3]string{
		{"Globex <no-reply@us.greenhouse-mail.io>", "Thank you, Sam", "Hi Sam"},
		{"globex@otp.workday.com", "Verify your candidate account", "Click to verify"},
		{"Calendar <calendar5@intervue.io>", "SDE-II | Globex @ Mon", "You are invited"},
		{"Sam Lee <sam@globex.example>", "Interview schedule", "See you then"},
		{"hr@globex.example", "Hello", "We reviewed your application for the Engineer role."},
	}
	no := [][3]string{
		{"ebill@telco.example", "Your Wi-Fi bill", "Pay now. Schedule a payment or call us."},
		{"alerts@bank.example", "Scheduled Maintenance activity", "Our systems will be unavailable."},
		{"no-reply@puzzles.example", "Weekly Digest", "Practise for your next interview!"},
		{"news@fund.example", "A big opportunity to start investing", "Offer closes today."},
	}
	for _, c := range yes {
		if !classify.HasJobContext(c[0], c[1], c[2]) {
			t.Errorf("want job mail: %v", c)
		}
	}
	for _, c := range no {
		if classify.HasJobContext(c[0], c[1], c[2]) {
			t.Errorf("want unrelated: %v", c)
		}
	}
}

func TestPlanRegroup_repairsJunkListings(t *testing.T) {
	bill := "ebill@telco.example"
	apps := []classify.RegroupApp{
		{ID: 1, Company: "Telco", Status: "interview"},
		{ID: 2, Company: "https", Role: "reaching out", Status: "applied"},
		{ID: 3, Company: "Media.net", Status: "applied"},
	}
	msgs := []classify.RegroupMsg{
		{ID: 10, AppID: 1, From: bill, Subject: "Your Wi-Fi bill", Body: "Schedule a call with us", Direction: "in", EventType: "interview_invite"},
		{ID: 11, AppID: 2, From: "Globex <globex@myworkday.com>", Subject: "Thank you for applying",
			Body: "We have decided to proceed with others.", Direction: "in", EventType: "applied"},
		{ID: 12, AppID: 2, From: bill, Subject: "Your statement", Body: "Find it attached", Direction: "in", EventType: "other"},
		{ID: 13, AppID: 3, From: "hr@media.example", Subject: "Your application", Body: "Thanks", Direction: "in", EventType: "applied"},
	}
	plan := classify.PlanRegroup(apps, msgs)
	if len(plan.Ignore) != 2 {
		t.Fatalf("ignore = %v", plan.Ignore)
	}
	if len(plan.DeleteEmpty) != 1 || plan.DeleteEmpty[0] != 1 {
		t.Fatalf("delete = %v", plan.DeleteEmpty)
	}
	if plan.Reclassify[11] != classify.EventRejected {
		t.Fatalf("reclassify = %v", plan.Reclassify)
	}
	if len(plan.Renames) != 1 || plan.Renames[0].ID != 2 || plan.Renames[0].Company != "Globex" || plan.Renames[0].Role != "" {
		t.Fatalf("renames = %+v", plan.Renames)
	}
}

func TestCleanRole(t *testing.T) {
	cases := map[string]string{
		"Software Engineer": "Software Engineer",
		"your interest in the\u00a0Software Engineer II":  "Software Engineer II",
		"applying to the Platform Engineer role":          "Platform Engineer",
		"the Backend Engineer, Infra role has been":       "Backend Engineer, Infra",
		"the position Data Analyst and while your skills": "Data Analyst",
		"Golang Developer Employment Type: Full-Time":     "Golang Developer",
		"your interest in the Globex Inc":                 "",
		"reaching out":                                    "",
		"this job":                                        "",
	}
	for in, want := range cases {
		if got := classify.CleanRole(in); got != want {
			t.Errorf("CleanRole(%q) = %q, want %q", in, got, want)
		}
	}
}
