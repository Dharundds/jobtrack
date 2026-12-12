package classify

import (
	"context"
	"strings"
	"testing"
)

func TestExtractCompany_greenhouseSharedSender(t *testing.T) {
	from := "no-reply@us.greenhouse-mail.io"
	rubrik := ExtractCompany(from, "Thank you for applying to Rubrik", "Thanks for applying to Rubrik")
	if rubrik != "Rubrik" {
		t.Fatalf("Rubrik company = %q", rubrik)
	}
	prodigal := ExtractCompany(from, "Thank you for applying to Prodigal", "Thanks for applying to Prodigal")
	if prodigal != "Prodigal" {
		t.Fatalf("Prodigal company = %q", prodigal)
	}
	if SimilarCompanyRole(rubrik, "", prodigal, "") {
		t.Fatal("Rubrik and Prodigal should not match")
	}
}

func TestSimilarCompanyRole_ATSBrand(t *testing.T) {
	if SimilarCompanyRole("Greenhouse", "", "Greenhouse", "") {
		t.Fatal("should not merge on ATS brand alone")
	}
}

func TestExtractCompany_rejectsGarbage(t *testing.T) {
	body := "If your application isn't selected we will notify you. With the next steps in our process."
	c := ExtractCompany("noreply@workday.com", "Application update", body)
	if c == "the next steps" || strings.Contains(c, "isn't selected") {
		t.Fatalf("unexpected company = %q", c)
	}
}

func TestExtractCompany_workdayDisplayNames(t *testing.T) {
	tests := []struct {
		from, want string
	}{
		{"Motorola Solutions - Workday <noreply@myworkday.com>", "Motorola Solutions"},
		{"MyWorkday@Proofpoint <notifications@proofpoint.com>", "Proofpoint"},
		{"FOX Workday Notification <noreply@myworkday.com>", "FOX"},
	}
	for _, tt := range tests {
		c := ExtractCompany(tt.from, "Candidate Task", "Please sign in to Workday.")
		if c != tt.want {
			t.Fatalf("from %q: company = %q, want %q", tt.from, c, tt.want)
		}
	}
}

func TestExtractCompany_abnormalAck(t *testing.T) {
	subject := "Thank you for applying to Abnormal"
	body := "Thanks for applying to Abnormal AI. We've received your application."
	c := ExtractCompany("jobs@abnormal.ai", subject, body)
	if c != "Abnormal" && c != "Abnormal AI" {
		t.Fatalf("company = %q", c)
	}
}

func TestExtractCompany_thales(t *testing.T) {
	from := "Thales Group <recruiting@jobalerts.thalesgroup.com>"
	subject := "Thales - Invites you to participate in our screening process"
	body := "Thanks for your interest in joining us as a Golang Developer. In order to get to know you better"
	c := ExtractCompany(from, subject, body)
	if c != "Thales" && c != "Thales Group" {
		t.Fatalf("company = %q", c)
	}
	r := ExtractRole(subject, body)
	if r != "Golang Developer" {
		t.Fatalf("role = %q", r)
	}
}

func TestExtractCompany_thalesSubmitted(t *testing.T) {
	from := "Thales Group <recruiting@jobalerts.thalesgroup.com>"
	subject := "Your Screening for Golang Developer has been successfully submitted"
	c := ExtractCompany(from, subject, "")
	if c != "Thales Group" && c != "Thales" {
		t.Fatalf("company = %q", c)
	}
	r := ExtractRole(subject, "")
	if r != "Golang Developer" {
		t.Fatalf("role = %q", r)
	}
}

func TestRuleClassifier_thalesScreeningInvite(t *testing.T) {
	rules := testRules()
	rules = append(rules, Rule{
		Field: "subject", Pattern: `(?i)screening process|invites you to participate`, EventType: EventInterviewInvite, Priority: 100, Enabled: true,
	})
	c := NewRuleClassifier(rules)
	in := EmailInput{
		From:    "Thales Group <recruiting@jobalerts.thalesgroup.com>",
		Subject: "Thales - Invites you to participate in our screening process",
		Body:    "joining us as a Golang Developer",
	}
	res := RefineResult(in, c.Classify(context.Background(), in))
	if res.EventType != EventInterviewInvite {
		t.Fatalf("event = %q", res.EventType)
	}
}

func TestExtractRole_rejectsThe(t *testing.T) {
	body := "Thank you for your interest for the role of Software Engineer."
	r := ExtractRole("", body)
	if r == "the" {
		t.Fatalf("role = %q", r)
	}
}

func TestExtractCompanyRole_calendarInvites(t *testing.T) {
	cases := []struct {
		name, from, subject, company, role string
	}{
		{"unknown-sender prefix with pipe title", "Calendar Bot <cal@interview-platform.example>",
			"Invitation from an unknown sender: SDE-II | Example Labs @ Mon 16 Nov 2026 8:30pm - 9:30pm (IST) (me@example.com)",
			"Example Labs", "SDE-II"},
		{"round dash company", "Jane Doe <jane.doe@staffing.example>",
			"Invitation from an unknown sender: Team Lead _ Interview R1 - Globex @ Thu 3 Dec 2026 12pm - 12:30pm (IST) (me@example.com)",
			"Globex", "Team Lead"},
		{"updated invitation", "Jane Doe <jane.doe@staffing.example>",
			"Updated invitation: Team Lead _ Interview R2 - Globex @ Fri 4 Dec 2026 12pm - 12:45pm (IST) (me@example.com)",
			"Globex", "Team Lead"},
		{"interview with, person display name", "Pat Lee <pat@initech.example>",
			"Invitation: Interview with Initech @ Wed 2 Dec 2026 4pm - 5pm (IST) (me@example.com)",
			"Initech", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ExtractCompany(c.from, c.subject, ""); got != c.company {
				t.Errorf("company = %q, want %q", got, c.company)
			}
			if got := ExtractRole(c.subject, ""); got != c.role {
				t.Errorf("role = %q, want %q", got, c.role)
			}
		})
	}
}

func TestExtractCompany_personDisplayNameFallsBackToDomain(t *testing.T) {
	got := ExtractCompany("Pat Lee <pat.lee@initech.example>", "Quick question about your profile", "")
	if got != "Initech" {
		t.Fatalf("got %q, want Initech", got)
	}
}

func TestExtractCompany_trimsRoleAndFiller(t *testing.T) {
	if got := ExtractCompany("Sam from Agency <sam@agency.example>", "A quick update on your Application at Globex for Team Lead", ""); got != "Globex" {
		t.Errorf("got %q, want Globex", got)
	}
	if got := ExtractCompany("Jobs <jobs-noreply@linkedin.com>", "Dharun, apply to Software Engineer II at Initech and more", ""); got != "Initech" {
		t.Errorf("got %q, want Initech", got)
	}
}

func TestExtractCompany_teamSuffixAndPlatforms(t *testing.T) {
	if got := ExtractCompany("Initech Talent Team <talent@initech.example>", "Hello", ""); got != "Initech" {
		t.Errorf("got %q, want Initech", got)
	}
	if got := ExtractCompany("Intervue Team <notifications@mail-intervue.com>", "Hello", ""); got != "" {
		t.Errorf("interview platform leaked as company: %q", got)
	}
}

func TestExtractCompany_teamSignatureNotTimePhrase(t *testing.T) {
	body := "Hi Sam\n\nAt this moment, we have identified another candidate for the role.\n\nBest,\nGlobex Team"
	if got := ExtractCompany("no-reply@us.greenhouse-mail.io", "Thank you, Sam", body); got != "Globex" {
		t.Fatalf("company = %q, want Globex", got)
	}
	generic := "At this moment we cannot proceed.\n\nRegards,\nTalent Acquisition Team"
	if got := ExtractCompany("no-reply@us.greenhouse-mail.io", "Thank you, Sam", generic); got != "" {
		t.Fatalf("company = %q, want empty", got)
	}
}
