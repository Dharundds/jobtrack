package classify_test

import (
	"testing"

	"github.com/dharundds/jobtrack/internal/classify"
)

func TestIsJobAlert(t *testing.T) {
	const jobs = "LinkedIn <jobs-noreply@linkedin.com>"
	alerts := [][2]string{
		{jobs, "Sam, apply now to 'Backend Engineer at Globex'"},
		{jobs, "Sam, apply to Platform Engineer at Globex and more"},
		{jobs, "New jobs similar to Software Engineer at Globex"},
		{"LinkedIn Job Alerts <jobalerts-noreply@linkedin.com>", "Engineer at Globex"},
		{"LinkedIn <newsletters-noreply@linkedin.com>", "How to use agents"},
		{"Indeed <donotreply@jobalert.indeed.com>", "Engineer at Globex. 18 more jobs"},
		{"Indeed <donotreply@match.indeed.com>", "Engineer @ Globex"},
		{"Naukri <info@naukri.com>", "Discover Pro"},
		{"Globex <noreply@instahyre.com>", "Job | Backend Engineer at Globex"},
	}
	keep := [][2]string{
		{jobs, "Sam, your application was sent to Globex"},
		{jobs, "Your application to Backend Engineer at Globex"},
		{jobs, "Software Engineer - 2 at Globex"},
		{"Globex <noreply@instahyre.com>", "Your interview with Globex"},
		{"Indeed Apply <indeedapply@indeed.com>", "Indeed Application: Engineer"},
		{"Globex <no-reply@us.greenhouse-mail.io>", "Thank you for applying"},
		{"Sam Lee <inmail-hit-reply@linkedin.com>", "Opportunity at Globex"},
	}
	for _, c := range alerts {
		if !classify.IsJobAlert(c[0], c[1]) {
			t.Errorf("want alert: %q %q", c[0], c[1])
		}
	}
	for _, c := range keep {
		if classify.IsJobAlert(c[0], c[1]) {
			t.Errorf("want kept: %q %q", c[0], c[1])
		}
	}
}

func TestPlanRegroup_removesAlerts(t *testing.T) {
	apps := []classify.RegroupApp{
		{ID: 1, Company: "Globex", Status: "applied"},
		{ID: 2, Company: "Initech", Status: "applied"},
		{ID: 3, Company: "Umbrella", Status: "applied", Notes: "keep me"},
	}
	alert := "Indeed <donotreply@jobalert.indeed.com>"
	msgs := []classify.RegroupMsg{
		{ID: 10, AppID: 1, From: "hr@globex.example", Subject: "Thank you for applying", EventType: "applied"},
		{ID: 11, AppID: 1, From: alert, Subject: "Engineer at Globex", EventType: "other"},
		{ID: 12, AppID: 2, From: alert, Subject: "Engineer at Initech", EventType: "other"},
		{ID: 13, AppID: 3, From: alert, Subject: "Engineer at Umbrella", EventType: "other"},
	}
	plan := classify.PlanRegroup(apps, msgs)
	if len(plan.Ignore) != 3 {
		t.Fatalf("ignore = %v", plan.Ignore)
	}
	// Only the listing with nothing left and nothing of the user's goes.
	if len(plan.DeleteEmpty) != 1 || plan.DeleteEmpty[0] != 2 {
		t.Fatalf("delete = %v", plan.DeleteEmpty)
	}
}
