package classify

import (
	"regexp"
	"strings"
)

var (
	jobSubjectRe = regexp.MustCompile(`(?i)\b(application|applied|applying|interview|assessment|offer letter|job (invite|application|offer|description|requirement|opening)s?|position|role|hiring|opening|(job|career) opportunity|opportunity (at|with|for)|resume|candidature|screening|recruit\w*|requirements?)\b`)
	jobBodyRe    = regexp.MustCompile(`(?i)(your application (for|to|has|was|is)|(thank you|thanks) for applying|you(r| have)? applied|we (have )?received your application|application (for|to) (the|our|this)|applying (for|to)|candidacy|candidature|your (resume|cv)\b|shortlisted|(position|role) of\b|for the [^.\n]{0,80}(position|role)\b|interview (for|with) (the|our|a|an)\b|job (description|requisition|opening|offer)|notice period|current ctc|talent acquisition|recruiter)`)
)

var atsSenders = []string{
	"greenhouse", "lever.co", "ashbyhq", "myworkday.com", "workday.com", "intervue.io", "smartrecruiters", "icims",
	"kekamail.com", "successfactors", "jobs-noreply@linkedin.com", "inmail-hit-reply@linkedin.com",
}

// HasJobContext reports whether mail gives positive evidence of being about an
// application. Bills, bank notices and digests use words like "interview" or
// "offer", so a single bare word in the body is not enough.
func HasJobContext(from, subject, body string) bool {
	addr := strings.ToLower(emailAddress(from))
	for _, s := range atsSenders {
		if strings.Contains(addr, s) {
			return true
		}
	}
	if ExtractCalendarCompany(subject) != "" {
		return true // interview invitation
	}
	return jobSubjectRe.MatchString(subject) || jobBodyRe.MatchString(body)
}
