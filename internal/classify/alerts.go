package classify

import (
	"regexp"
	"strings"
)

var linkedInSuggestionRe = regexp.MustCompile(`(?i)(apply now to|\bapply to .+ and more\b|jobs similar to)`)

// IsJobAlert reports mail that advertises jobs rather than concerning one you
// applied to. It looks only at sender and subject, because alert bodies are full
// of words like "interview" and "application". Such mail is never linked to an
// application, even when the company matches.
func IsJobAlert(from, subject string) bool {
	addr := strings.ToLower(emailAddress(from))
	// Naukri mass invites are relayed under the recruiter's name.
	if strings.HasSuffix(addr, "@naukri.com") && strings.HasPrefix(strings.TrimSpace(subject), "✉️ Job |") {
		return true
	}
	// Instahyre's invitations to apply; its other mail can concern a real application.
	if addr == "noreply@instahyre.com" && strings.HasPrefix(strings.TrimSpace(subject), "Job |") {
		return true
	}
	if strings.Contains(addr, "jobs2web.com") && strings.HasPrefix(strings.ToLower(subject), "new jobs posted") {
		return true
	}
	// Job-search tools email about themselves, not about your applications.
	if _, domain, _ := strings.Cut(addr, "@"); domain == "simplify.jobs" || strings.HasSuffix(domain, ".simplify.jobs") {
		return true
	}
	switch addr {
	case "jobalerts-noreply@linkedin.com", "newsletters-noreply@linkedin.com", "info@naukri.com":
		return true
	case "jobs-noreply@linkedin.com":
		// Also sends application receipts, so only the suggestion subjects count.
		return linkedInSuggestionRe.MatchString(subject)
	}
	return strings.HasSuffix(addr, "@jobalert.indeed.com") || strings.HasSuffix(addr, "@match.indeed.com")
}
