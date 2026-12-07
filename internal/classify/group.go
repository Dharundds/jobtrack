package classify

// GroupKey identifies messages in the same application bucket before DB ids exist.
type GroupKey struct {
	ThreadID string
	Company  string
	Role     string
}

// PickApplication chooses an existing application id by thread, then company+role.
func PickApplication(
	threadID string,
	company, role string,
	byThread map[string]int64,
	apps []ApplicationCandidate,
) (int64, bool) {
	if id, ok := byThread[threadID]; ok && threadID != "" {
		return id, true
	}
	for _, a := range apps {
		if SimilarCompanyRole(company, role, a.Company, a.Role) {
			return a.ID, true
		}
	}
	return 0, false
}

type ApplicationCandidate struct {
	ID      int64
	Company string
	Role    string
	Status  string
}

// isFollowUpEvent is true for pipeline events that continue an existing application
// (a new interview round, assessment, offer or rejection), not ones that start one.
func isFollowUpEvent(eventType string) bool {
	switch eventType {
	case EventInterviewInvite, EventAssessment, EventOffer, EventRejected:
		return true
	}
	return false
}

// PickApplicationForEvent is PickApplication plus one narrow rule: a follow-up event
// (e.g. interview round 2, which arrives on a new Gmail thread and often names a role
// differently) joins the company's single active application even when roles differ.
// With several active applications at the company it stays strict, since they may be
// genuinely different roles.
func PickApplicationForEvent(
	eventType, threadID, company, role string,
	byThread map[string]int64,
	apps []ApplicationCandidate,
) (int64, bool) {
	if id, ok := PickApplication(threadID, company, role, byThread, apps); ok {
		return id, true
	}
	co := normalizeKey(company)
	if co == "" || isATSBrandName(co) || !isFollowUpEvent(eventType) {
		return 0, false
	}
	var matches []int64
	for _, a := range apps {
		ac := normalizeKey(a.Company)
		if ac == "" || isATSBrandName(ac) || a.Status == "rejected" {
			continue
		}
		if stringsMatch(co, ac) {
			matches = append(matches, a.ID)
		}
	}
	if len(matches) == 1 {
		return matches[0], true
	}
	return 0, false
}
