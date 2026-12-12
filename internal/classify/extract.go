package classify

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode"
)

var (
	reRoleForThePosition = regexp.MustCompile(`(?i)for the\s+(.+?)\s+(?:position|role)\b`)
	reRoleForPosition    = regexp.MustCompile(`(?i)(?:^|[^\w])for\s+(.+?)\s+(?:position|role)\b`)
	reRoleApplication    = regexp.MustCompile(`(?i)application:\s*(.+)`)
	reRoleTitle          = regexp.MustCompile(`(?i)(?:role|position|job title):\s*(.+)`)
	// Sign-off such as "Best,\nAcme Team"; case-sensitive so only proper names match.
	reTeamSignature       = regexp.MustCompile(`(?:Best|Best regards|Regards|Thanks|Thank you|Sincerely|Cheers),?[ \t]*\r?\n\s*(?:The )?([A-Z][A-Za-z0-9&.\-]*(?: [A-Z][A-Za-z0-9&.\-]*){0,2}?) (?:Recruiting |Recruitment |Talent |Hiring |People )?Team\b`)
	reAtCompanySubject    = regexp.MustCompile(`(?i)\bat\s+([A-Z][A-Za-z0-9 &.\-'/]{0,58}[A-Za-z0-9])\b`)
	reFromCompany         = regexp.MustCompile(`(?i)\bfrom\s+([A-Z][A-Za-z0-9 &.\-'/]{0,58}[A-Za-z0-9])\s`)
	reApplyingTo          = regexp.MustCompile(`(?i)(?:thank you for applying to|thanks for applying to|you applied to|your application was sent to)\s+([A-Za-z0-9][A-Za-z0-9 &.\-'/]{0,58})`)
	reApplyingForCompany  = regexp.MustCompile(`(?i)(?:application for|applied for|your application to)\s+([A-Za-z0-9][A-Za-z0-9 &.\-'/]{0,58})`)
	reReceivedAppAt       = regexp.MustCompile(`(?i)received your application(?: for)?(?: at| with)?\s+([A-Za-z0-9][A-Za-z0-9 &.\-'/]{0,58})`)
	reWorkdayDash         = regexp.MustCompile(`(?i)^(.+?)\s*[-–]\s*workday\b`)
	reWorkdayAt           = regexp.MustCompile(`(?i)^(?:my)?workday@(.+)$`)
	reWorkdayNotification = regexp.MustCompile(`(?i)^(.+?)\s+workday\s+notification\b`)
	reSubjectBrandPrefix  = regexp.MustCompile(`(?i)^([A-Za-z0-9][A-Za-z0-9 &.\-'/]{0,40}?)\s*[-–]\s*(?:invites you|your screening)`)
	reJoiningUsAs         = regexp.MustCompile(`(?i)(?:interest in )?joining us as (?:a|an)\s+([A-Za-z0-9][^.!?\n]{2,60})`)
	reScreeningForRole    = regexp.MustCompile(`(?i)your screening for\s+(.+?)\s+has been`)
	reApplicationForRole  = regexp.MustCompile(`(?i)application for\s+(.+?)\s+received`)
	reRoleForApplyingTo   = regexp.MustCompile(`(?i)for the role of\s+(.+?)(?:\s+through|\s+position|\.|,|$)`)
)

var (
	reSubjectPrefix = regexp.MustCompile(`(?i)^\s*(?:re|fwd?|fw)\s*:\s*|^\s*invitation from an unknown sender\s*:\s*|^\s*(?:updated invitation|invitation|reminder|accepted|declined|canceled(?: event)?|rescheduled)(?: with note)?\s*:\s*`)
	// Calendar titles look like "<title> @ Mon 16 Nov 2026 8:30pm - 9:30pm (IST) (you@example.com)".
	reCalendarTitle     = regexp.MustCompile(`(?i)^(.+?)\s+@\s+(?:mon|tue|wed|thu|fri|sat|sun)\b`)
	reCalInterviewWith  = regexp.MustCompile(`(?i)\binterview with\s+(.+)$`)
	reCalInterviewDash  = regexp.MustCompile(`(?i)\binterview(?:\s+(?:r|round)\s*\d+)?\s*[-–]\s*(.+)$`)
	reCalPipe           = regexp.MustCompile(`^(.+?)\s*\|\s*(.+)$`)
	reCalRoleUnderscore = regexp.MustCompile(`^(.+?)\s+_\s+`)
	reCompanyForRole    = regexp.MustCompile(`(?i)\s+for\s+.+$`)
	reCompanyAndMore    = regexp.MustCompile(`(?i)\s+and more$`)
	reTeamSuffix        = regexp.MustCompile(`(?i)\s+(?:people team|hiring team|recruiting team|talent team|careers|team)$`)
)

// stripSubjectPrefixes removes reply/forward and calendar prefixes (repeatedly).
func stripSubjectPrefixes(subject string) string {
	subject = strings.TrimSpace(subject)
	for i := 0; i < 5; i++ {
		next := strings.TrimSpace(reSubjectPrefix.ReplaceAllString(subject, ""))
		if next == subject {
			break
		}
		subject = next
	}
	return subject
}

// calendarTitle returns the event title of a calendar invitation subject, if it is one.
func calendarTitle(subject string) string {
	if m := reCalendarTitle.FindStringSubmatch(subject); len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// companyFromCalendarTitle handles "Interview with X", "... Interview R1 - X" and "Role | X".
func companyFromCalendarTitle(title string) string {
	for _, re := range []*regexp.Regexp{reCalInterviewWith, reCalInterviewDash} {
		if m := re.FindStringSubmatch(title); len(m) > 1 {
			if c := sanitizeCompany(m[1]); c != "" {
				return c
			}
		}
	}
	if m := reCalPipe.FindStringSubmatch(title); len(m) > 2 {
		if c := sanitizeCompany(m[2]); c != "" {
			return c
		}
	}
	return ""
}

// roleFromCalendarTitle handles "Role _ Interview R1 - X" and "Role | X".
func roleFromCalendarTitle(title string) string {
	if m := reCalRoleUnderscore.FindStringSubmatch(title); len(m) > 1 {
		return sanitizeRole(m[1])
	}
	if m := reCalPipe.FindStringSubmatch(title); len(m) > 2 {
		return sanitizeRole(m[1])
	}
	return ""
}

var atsDomains = map[string]string{
	"greenhouse.io":       "Greenhouse",
	"lever.co":            "Lever",
	"ashbyhq.com":         "Ashby",
	"myworkday.com":       "Workday",
	"smartrecruiters.com": "SmartRecruiters",
	"icims.com":           "iCIMS",
	"linkedin.com":        "LinkedIn",
	"naukri.com":          "Naukri",
	"indeed.com":          "Indeed",
	"wellfound.com":       "Wellfound",
	// Interview and staffing platforms: mail comes from them, not from the employer.
	"intervue.io":       "Intervue",
	"mail-intervue.com": "Intervue",
	"uplers.com":        "Uplers",
}

var companyBlocklist = []string{
	"the next steps",
	"the position",
	"your application",
	"our team",
	"this role",
	"this position",
	"the role",
	"the company",
	"if your",
	"isn't selected",
	"is not selected",
	"we have received",
	"we've received",
	"thank you",
	"an unknown",
	"unknown sender",
	"unknown",
}

// ExtractCompany best-effort from From header, subject, and body.
func ExtractCompany(from, subject, body string) string {
	subject = stripSubjectPrefixes(subject)
	if title := calendarTitle(subject); title != "" {
		if c := companyFromCalendarTitle(title); c != "" {
			return c
		}
	}
	if c := extractCompanyFromText(subject); c != "" {
		return c
	}
	if c := companyFromDisplayName(from); c != "" {
		return c
	}
	// A person's name is not a company: prefer the sender's employer domain over
	// guessing from free-form body text.
	if looksLikePersonName(displayName(from), emailAddress(from)) {
		if c := companyFromEmployerDomain(emailAddress(from)); c != "" {
			return c
		}
	}
	if c := companyFromWorkday(from); c != "" {
		return c
	}
	if c := extractCompanyFromText(body); c != "" && startsProper(c) {
		return c
	}
	if m := reTeamSignature.FindStringSubmatch(body); len(m) > 1 {
		if c := sanitizeCompany(m[1]); c != "" && !genericTeams[strings.ToLower(c)] {
			return c
		}
	}
	if addr := emailAddress(from); addr != "" {
		if c := companyFromEmployerDomain(addr); c != "" {
			return c
		}
	}
	return ""
}

// ExtractCalendarCompany extracts a company only from a calendar-invitation title
// ("Interview with X @ <date>", "Role _ Interview R1 - X @ <date>", "Role | X @ <date>").
// Unlike the general extractor it never guesses from free text, so it is safe to use
// for moving mail between applications.
func ExtractCalendarCompany(subject string) string {
	subject = stripSubjectPrefixes(subject)
	if title := calendarTitle(subject); title != "" {
		return companyFromCalendarTitle(title)
	}
	return ""
}

// CleanCompanyName strips " for <role>" and " and more" suffixes left by subject
// extraction ("Acme for Team Lead", "Acme and more"). Everything else is kept as is.
func CleanCompanyName(name string) string {
	n := strings.TrimSpace(name)
	n = reCompanyForRole.ReplaceAllString(n, "")
	n = reCompanyAndMore.ReplaceAllString(n, "")
	return strings.TrimSpace(n)
}

func extractCompanyFromText(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	for _, re := range []*regexp.Regexp{
		reSubjectBrandPrefix,
		reApplyingTo,
		reApplyingForCompany,
		reReceivedAppAt,
		reAtCompanySubject,
	} {
		if m := re.FindStringSubmatch(text); len(m) > 1 {
			if c := sanitizeCompany(m[1]); c != "" {
				return c
			}
		}
	}
	if m := reFromCompany.FindStringSubmatch(text + " "); len(m) > 1 {
		if c := sanitizeCompany(m[1]); c != "" {
			return c
		}
	}
	return ""
}

func companyFromDisplayName(from string) string {
	name := displayName(from)
	if name == "" {
		return ""
	}
	if looksLikePersonName(name, emailAddress(from)) {
		return ""
	}
	name = strings.TrimSpace(reTeamSuffix.ReplaceAllString(name, ""))
	for _, re := range []*regexp.Regexp{reWorkdayAt, reWorkdayDash, reWorkdayNotification} {
		if m := re.FindStringSubmatch(name); len(m) > 1 {
			if c := sanitizeCompany(m[1]); c != "" {
				return c
			}
		}
	}
	if strings.Contains(strings.ToLower(name), "workday") {
		name = regexp.MustCompile(`(?i)\s*workday\s*notification\s*`).ReplaceAllString(name, "")
		name = regexp.MustCompile(`(?i)\s*[-–@]\s*workday\s*`).ReplaceAllString(name, "")
		name = strings.TrimSpace(name)
	}
	if strings.Contains(strings.ToLower(name), "noreply") ||
		strings.Contains(strings.ToLower(name), "no-reply") ||
		strings.Contains(strings.ToLower(name), "do not reply") {
		return ""
	}
	return sanitizeCompany(name)
}

// nonNameWords are words that mark a display name as an organisation or mailbox, not a person.
var nonNameWords = map[string]bool{
	"team": true, "careers": true, "career": true, "support": true, "alerts": true, "alert": true,
	"jobs": true, "job": true, "premium": true, "navigator": true, "notifications": true,
	"hiring": true, "recruiting": true, "recruitment": true, "talent": true, "people": true,
	"hr": true, "customer": true, "service": true, "services": true, "business": true,
	"developer": true, "program": true, "studio": true, "music": true, "profile": true,
	"electronics": true, "inc": true, "ltd": true, "corp": true, "labs": true,
	"technologies": true, "india": true, "workday": true, "bank": true, "sales": true, "news": true,
}

// looksLikePersonName is true for "Jane Doe <jane@corp.example>": exactly two or three
// alphabetic words, none of them organisation words, where the address local part
// carries the first or last name.
func looksLikePersonName(name, addr string) bool {
	words := strings.Fields(name)
	if len(words) < 2 || len(words) > 3 {
		return false
	}
	for _, w := range words {
		if nonNameWords[strings.ToLower(w)] {
			return false
		}
		if len(w) >= 2 && strings.ToUpper(w) == w && strings.ToLower(w) != w {
			return false // acronym such as "NCR": an organisation, not a person
		}
		for _, r := range w {
			if !unicode.IsLetter(r) && r != '\'' && r != '-' && r != '.' {
				return false
			}
		}
	}
	at := strings.Index(addr, "@")
	if at <= 0 {
		return false
	}
	local := strings.ToLower(addr[:at])
	first := strings.ToLower(strings.Trim(words[0], ".'-"))
	last := strings.ToLower(strings.Trim(words[len(words)-1], ".'-"))
	tokens := strings.FieldsFunc(local, func(r rune) bool { return !unicode.IsLetter(r) })
	for _, tok := range tokens {
		if tok == first || tok == last {
			return true
		}
	}
	// "jdoe", "janedoe": first initial + last name, or first name + last name run together.
	return local == first[:1]+last || local == first+last
}

// genericTeams are sign-offs that name a department rather than an employer.
var genericTeams = map[string]bool{
	"recruiting": true, "recruitment": true, "talent": true, "talent acquisition": true,
	"hiring": true, "people": true, "hr": true, "careers": true, "human resources": true,
}

func sanitizeCompany(raw string) string {
	c := trimCompany(raw)
	if c == "" || !isPlausibleCompanyName(c) {
		return ""
	}
	if isATSBrandName(c) {
		return ""
	}
	return c
}

func isPlausibleCompanyName(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 2 || len(s) > 60 {
		return false
	}
	lower := strings.ToLower(s)
	for _, bad := range companyBlocklist {
		if lower == bad || strings.HasPrefix(lower, bad+" ") {
			return false
		}
	}
	// "at this moment", "at any time": phrases, not employers.
	for _, lead := range []string{"this ", "that ", "any ", "present ", "a ", "an ", "our ", "your "} {
		if strings.HasPrefix(lower, lead) {
			return false
		}
	}
	for _, junk := range []string{"http", "://", "careers page", " position", " account"} {
		if strings.Contains(lower, junk) {
			return false
		}
	}
	if strings.HasPrefix(lower, "in ") {
		return false
	}
	if strings.ContainsAny(s, ".?!;") {
		return false
	}
	if strings.EqualFold(s, "the") || strings.HasPrefix(lower, "the ") {
		return false
	}
	words := strings.Fields(s)
	if len(words) > 7 {
		return false
	}
	// Reject sentence-like fragments (many small grammar words).
	stop := 0
	for _, w := range words {
		switch strings.ToLower(w) {
		case "if", "your", "isn't", "isnt", "selected", "application", "are", "and", "or", "but", "we", "you", "our", "this", "that", "with", "for", "from", "next", "steps":
			stop++
		}
	}
	if stop >= 2 && len(words) >= 3 {
		return false
	}
	// Require at least one letter and mostly printable name characters.
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	return letters >= 2
}

func isATSBrandName(name string) bool {
	n := strings.TrimSpace(strings.ToLower(name))
	for _, brand := range atsDomains {
		if n == strings.ToLower(brand) {
			return true
		}
	}
	return n == "greenhouse" || n == "lever" || strings.HasPrefix(n, "recruitee") || n == "ashby" || n == "workday" ||
		strings.Contains(n, "workday notification") || strings.HasPrefix(n, "myworkday")
}

func extractRoleRaw(subject, body string) string {
	subject = stripSubjectPrefixes(subject)
	if title := calendarTitle(subject); title != "" {
		if r := roleFromCalendarTitle(title); r != "" {
			return r
		}
	}
	for _, text := range []string{subject, body} {
		if r := extractRoleFromText(text); r != "" {
			return r
		}
	}
	return ""
}

func extractRoleFromText(text string) string {
	for _, re := range []*regexp.Regexp{
		reApplicationForRole,
		reRoleForApplyingTo,
		reScreeningForRole,
		reJoiningUsAs,
		reRoleTitle,
		reRoleApplication,
		reRoleForThePosition,
		reRoleForPosition,
	} {
		if m := re.FindStringSubmatch(text); len(m) > 1 {
			if r := sanitizeRole(m[1]); r != "" {
				return r
			}
		}
	}
	return ""
}

func sanitizeRole(raw string) string {
	r := trimRole(raw)
	if len(r) < 2 {
		return ""
	}
	if strings.EqualFold(r, "the") || strings.EqualFold(r, "a") || strings.EqualFold(r, "an") {
		return ""
	}
	if strings.ContainsAny(r, ".?!;") && len(r) > 40 {
		return ""
	}
	return r
}

func displayName(from string) string {
	addr, err := mail.ParseAddress(from)
	if err != nil {
		if i := strings.Index(from, "<"); i > 0 {
			return strings.TrimSpace(from[:i])
		}
		return strings.TrimSpace(from)
	}
	return strings.TrimSpace(addr.Name)
}

func emailAddress(from string) string {
	addr, err := mail.ParseAddress(from)
	if err != nil {
		if i := strings.Index(from, "<"); i >= 0 {
			if j := strings.Index(from, ">"); j > i {
				return strings.ToLower(strings.TrimSpace(from[i+1 : j]))
			}
		}
		return strings.ToLower(strings.TrimSpace(from))
	}
	return strings.ToLower(addr.Address)
}

// companyFromEmployerDomain uses the domain label only when it is not a known ATS host.
func companyFromEmployerDomain(email string) string {
	at := strings.LastIndex(email, "@")
	if at < 0 {
		return ""
	}
	domain := strings.ToLower(email[at+1:])
	for suffix := range atsDomains {
		if domain == suffix || strings.HasSuffix(domain, "."+suffix) {
			return ""
		}
	}
	if strings.Contains(domain, "workday") || strings.Contains(domain, "greenhouse") {
		return ""
	}
	parts := strings.Split(domain, ".")
	if len(parts) >= 3 && (parts[0] == "jobalerts" || parts[0] == "mail" || parts[0] == "email") {
		base := parts[1]
		if base != "" && base != "co" && base != "com" {
			name := strings.ToUpper(base[:1]) + base[1:]
			if sanitized := sanitizeCompany(name); sanitized != "" {
				return sanitized
			}
		}
	}
	if len(parts) < 2 {
		return ""
	}
	base := parts[len(parts)-2]
	if base == "co" || base == "com" || base == "org" || base == "mail" || base == "email" {
		return ""
	}
	c := strings.ToUpper(base[:1]) + base[1:]
	return sanitizeCompany(c)
}

func trimCompany(s string) string {
	s = strings.TrimSpace(s)
	// Cut at sentence boundaries or parenthetical ATS junk.
	if i := strings.IndexAny(s, ".?!\n("); i > 0 {
		s = strings.TrimSpace(s[:i])
	}
	s = reCompanyForRole.ReplaceAllString(s, "")
	s = reCompanyAndMore.ReplaceAllString(s, "")
	s = strings.Trim(s, `"'.,;:`)
	if len(s) > 80 {
		s = s[:80]
	}
	return strings.TrimSpace(s)
}

func trimRole(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, ".?!\n"); i > 0 {
		s = strings.TrimSpace(s[:i])
	}
	s = strings.Trim(s, `"'.,;:`)
	if len(s) > 120 {
		s = s[:120]
	}
	return strings.TrimSpace(s)
}

// DetectDirection returns in|out using SENT label or From matching account email.
func DetectDirection(from, accountEmail string, labelIDs []string) string {
	for _, l := range labelIDs {
		if l == "SENT" {
			return "out"
		}
	}
	acc := strings.ToLower(strings.TrimSpace(accountEmail))
	fromLower := strings.ToLower(from)
	if acc != "" && strings.Contains(fromLower, acc) {
		return "out"
	}
	return "in"
}

// startsProper is true for names taken from prose that look like names.
func startsProper(s string) bool {
	for _, r := range s {
		return unicode.IsUpper(r) || unicode.IsDigit(r)
	}
	return false
}

// companyFromWorkday reads the employer from a Workday tenant address.
func companyFromWorkday(from string) string {
	addr := strings.ToLower(emailAddress(from))
	local, ok := strings.CutSuffix(addr, "@myworkday.com")
	if !ok || local == "" || strings.ContainsAny(local, ".-_+") || strings.Contains(local, "workday") || strings.Contains(local, "noreply") {
		return ""
	}
	// "workday-no-reply f5" names the company better than the tenant "ffive".
	name := displayName(from)
	if rest, found := strings.CutPrefix(strings.ToLower(name), "workday-no-reply "); found && rest != "" {
		return strings.ToUpper(rest[:1]) + rest[1:]
	}
	return strings.ToUpper(local[:1]) + local[1:]
}

var (
	roleLabelRe = regexp.MustCompile(`(?i)\s*(employment type|job location|interview mode|experience|location)\s*:.*$`)
	roleTailRe  = regexp.MustCompile(`(?i)\s+(and while|and we|and after)\b.*$`)
	roleLeadRe  = regexp.MustCompile(`(?i)^(the )?(position|role)( of)?\s+`)
	// "your interest in the X", "applying to our X": the title follows the lead-in.
	roleProseRe  = regexp.MustCompile(`(?i)^.*?\b(interest (in|regarding)|apply(ing)? (to|for)|application (to|for)|speak with us about)(\s+|$)`)
	roleArticle  = regexp.MustCompile(`(?i)^(the|a|an|our)\s+`)
	roleSuffixRe = regexp.MustCompile(`(?i)\s+(role|position)\b.*$`)
	roleAtRe     = regexp.MustCompile(`\s+at [A-Z][\w.&-]*$`)
	roleWordRe   = regexp.MustCompile(`(?i)(engineer|developer|analyst|manager|lead|architect|designer|scientist|intern|consultant|specialist|\bsde\b)`)
	roleNoiseRe  = regexp.MustCompile(`(?i)(subject:|r-\d{5,}|\bthis job\b)`)
)

// CleanRole trims prose around a job title and returns "" when what is left is
// not a title.
func CleanRole(role string) string {
	r := strings.TrimSpace(role)
	r = roleLabelRe.ReplaceAllString(r, "")
	r = roleTailRe.ReplaceAllString(r, "")
	r = strings.ReplaceAll(r, "\u00a0", " ")
	r = roleLeadRe.ReplaceAllString(r, "")
	if roleProseRe.MatchString(r) {
		for roleProseRe.MatchString(r) {
			r = roleArticle.ReplaceAllString(roleProseRe.ReplaceAllString(r, ""), "")
		}
		r = roleAtRe.ReplaceAllString(r, "")
		// What is left must still look like a title, not "HP Inc".
		if !roleWordRe.MatchString(r) {
			return ""
		}
	}
	r = roleArticle.ReplaceAllString(r, "")
	r = strings.TrimSpace(roleSuffixRe.ReplaceAllString(r, ""))
	if r == "" || roleNoiseRe.MatchString(r) || len(r) > 90 || len(strings.Fields(r)) > 12 {
		return ""
	}
	// "reaching out", "taking the time…": titles do not open with a lowercase word.
	if first := []rune(r)[0]; unicode.IsLower(first) && !strings.HasPrefix(r, "iOS") {
		return ""
	}
	return r
}

// ExtractRole finds a job title in the subject or body.
func ExtractRole(subject, body string) string {
	return CleanRole(extractRoleRaw(subject, body))
}
