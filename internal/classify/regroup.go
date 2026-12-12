package classify

import (
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

// RegroupApp is an application as seen by the regroup planner.
type RegroupApp struct {
	ID         int64
	Company    string
	Role       string
	Status     string
	Overridden bool
	Notes      string
}

// RegroupMsg is a linked, non-ignored message.
type RegroupMsg struct {
	ID         int64
	AppID      int64
	From       string
	Subject    string
	EventType  string
	ReceivedAt time.Time
	Body       string // empty when unknown; such mail is never judged unrelated
	Direction  string
	ThreadID   string
}

// PlannedApp is a new application the plan creates. TempID is negative and only
// meaningful inside one plan.
type PlannedApp struct {
	TempID  int64
	Company string
	Role    string
}

// AppRename updates company and/or role on an existing application.
type AppRename struct {
	ID      int64
	Company string
	Role    string
}

// AppMerge folds Sources into Target (messages are moved by Assign; this drives notes/status merging).
type AppMerge struct {
	Target  int64
	Sources []int64
}

// RegroupPlan is the full set of changes. Messages not listed in Assign stay where they are.
type RegroupPlan struct {
	NewApps     []PlannedApp
	Assign      map[int64]int64 // message id -> application id (negative = PlannedApp.TempID)
	Merges      []AppMerge
	Renames     []AppRename
	DeleteEmpty []int64
	Ignore      []int64          // alerts and unrelated mail to detach for good
	Reclassify  map[int64]string // message id -> corrected event type
}

// Empty reports whether the plan changes nothing.
func (p RegroupPlan) Empty() bool {
	return len(p.NewApps) == 0 && len(p.Assign) == 0 && len(p.Merges) == 0 &&
		len(p.Renames) == 0 && len(p.DeleteEmpty) == 0 && len(p.Ignore) == 0 && len(p.Reclassify) == 0
}

type wApp struct {
	id         int64
	company    string
	role       string
	status     string
	overridden bool
	notes      string
	real       bool
	origCo     string
	origRole   string
	msgs       []int // indexes into msgs
	lostMsgs   bool  // had messages moved away
	mergedInto int64 // 0 = survivor
}

// PlanRegroup computes how to repair application grouping using the current extraction rules.
// It is conservative: a message only moves when its subject names a different company than
// its application, and applications only merge when company matches and roles are compatible.
// Notes and manual status are never discarded: apps carrying either are not deleted, and
// merges carry them over.
func PlanRegroup(apps []RegroupApp, msgs []RegroupMsg) RegroupPlan {
	byID := map[int64]*wApp{}
	var order []*wApp
	for _, a := range apps {
		w := &wApp{id: a.ID, company: a.Company, role: a.Role, status: a.Status,
			overridden: a.Overridden, notes: a.Notes, real: true, origCo: a.Company, origRole: a.Role}
		byID[a.ID] = w
		order = append(order, w)
	}
	cur := make([]int64, len(msgs)) // current working app per message
	var ignore []int64
	for i, m := range msgs {
		if IsJobAlert(m.From, m.Subject) {
			ignore = append(ignore, m.ID)
			continue
		}
		if w, ok := byID[m.AppID]; ok {
			w.msgs = append(w.msgs, i)
			cur[i] = m.AppID
		}
	}

	// Listings built from mail that was never about an application, and stray
	// mail inside real ones. Anything the user touched is left alone.
	for _, a := range order {
		if a.overridden || strings.TrimSpace(a.notes) != "" {
			continue
		}
		threads, domains := map[string]bool{}, map[string]bool{}
		var strays []int
		for _, i := range a.msgs {
			if isJobMail(msgs[i]) {
				threads[msgs[i].ThreadID] = true
				domains[senderDomain(msgs[i].From)] = true
			} else {
				strays = append(strays, i)
			}
		}
		for _, i := range strays {
			m := msgs[i]
			if len(strays) < len(a.msgs) && ((m.ThreadID != "" && threads[m.ThreadID]) || domains[senderDomain(m.From)]) {
				continue
			}
			ignore = append(ignore, m.ID)
			a.msgs = removeIdx(a.msgs, i)
			cur[i] = 0
		}
	}

	// Rejections stored as something else. msgs is copied so callers keep theirs.
	msgs = append([]RegroupMsg(nil), msgs...)
	reclassify := map[int64]string{}
	for _, a := range order {
		if a.overridden {
			continue
		}
		for _, i := range a.msgs {
			m := msgs[i]
			if m.Direction == "in" && m.EventType != EventRejected && m.Body != "" && IsClearRejection(m.Subject+"\n"+m.Body) {
				msgs[i].EventType = EventRejected
				reclassify[m.ID] = EventRejected
			}
		}
	}

	// Company and role that are plainly fragments of a sentence are read again.
	for _, a := range order {
		if len(a.msgs) == 0 {
			continue
		}
		if a.company == "" || isFragmentCompany(a.company) {
			a.company = ""
			for _, i := range a.msgs {
				if c := ExtractCompany(msgs[i].From, msgs[i].Subject, msgs[i].Body); c != "" {
					a.company = c
					break
				}
			}
		}
		if a.role != "" && CleanRole(a.role) != a.role {
			a.role = CleanRole(a.role)
		}
	}

	var nextTemp int64 = -1
	temps := map[string]*wApp{} // compact company -> temp app
	var newApps []*wApp

	// A: move messages whose subject clearly names another company.
	for i, m := range msgs {
		src := byID[cur[i]]
		if src == nil {
			continue
		}
		c := ExtractCalendarCompany(m.Subject)
		if c == "" || companiesMatch(c, src.company) {
			continue
		}
		var target *wApp
		var matches []*wApp
		for _, a := range order {
			if a == src || a.status == "rejected" || !companiesMatch(c, a.company) {
				continue
			}
			matches = append(matches, a)
		}
		if len(matches) == 1 {
			target = matches[0]
		} else if t, ok := temps[compact(c)]; ok {
			target = t
		} else {
			target = &wApp{id: nextTemp, company: CleanCompanyName(c), status: "applied"}
			nextTemp--
			temps[compact(c)] = target
			byID[target.id] = target
			order = append(order, target)
			newApps = append(newApps, target)
		}
		if target.role == "" {
			target.role = ExtractRole(m.Subject, "")
		}
		src.msgs = removeIdx(src.msgs, i)
		src.lostMsgs = true
		target.msgs = append(target.msgs, i)
		cur[i] = target.id
	}

	// B: repair roles that no remaining message supports, only on applications that just
	// lost mail (the role was probably inherited from the moved messages).
	for _, a := range order {
		if !a.lostMsgs || a.role == "" || len(a.msgs) == 0 {
			continue
		}
		counts := map[string]int{}
		supported := false
		for _, i := range a.msgs {
			r := ExtractRole(msgs[i].Subject, "")
			if r == "" {
				continue
			}
			counts[r]++
			if rolesCompatible(r, a.role) {
				supported = true
			}
		}
		if supported || len(counts) == 0 {
			continue
		}
		best, bestN := "", 0
		for r, n := range counts {
			if n > bestN || (n == bestN && r < best) {
				best, bestN = r, n
			}
		}
		a.role = best
	}

	// C: tidy stored company names.
	for _, a := range order {
		if a.real {
			a.company = CleanCompanyName(a.company)
		}
	}

	// D: merge applications of the same company with compatible roles.
	groups := map[string][]*wApp{}
	var keys []string
	for _, a := range order {
		k := compact(a.company)
		if k == "" || len(a.msgs) == 0 {
			continue
		}
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], a)
	}
	sort.Strings(keys)
	for _, k := range keys {
		var clusters [][]*wApp
	next:
		for _, a := range groups[k] {
			for ci, cl := range clusters {
				if rolesCompatible(a.role, cl[0].role) {
					clusters[ci] = append(cl, a)
					continue next
				}
			}
			clusters = append(clusters, []*wApp{a})
		}
		clusters = mergeProgression(clusters, msgs)
		for _, cl := range clusters {
			if len(cl) < 2 {
				continue
			}
			win := cl[0]
			for _, a := range cl[1:] {
				// Keep the listing whose stored name was right, not one just repaired.
				named := func(w *wApp) bool { return w.origCo != "" && !isFragmentCompany(w.origCo) }
				better := len(a.msgs) > len(win.msgs)
				if named(a) != named(win) {
					better = named(a)
				}
				if (a.real && !win.real) || (a.real == win.real && better) {
					win = a
				}
			}
			for _, a := range cl {
				if a == win {
					continue
				}
				a.mergedInto = win.id
				for _, i := range a.msgs {
					cur[i] = win.id
				}
				win.msgs = append(win.msgs, a.msgs...)
				a.msgs = nil
				if win.role == "" {
					win.role = a.role
				}
			}
		}
	}

	// Emit.
	plan := RegroupPlan{Assign: map[int64]int64{}, Ignore: ignore, Reclassify: reclassify}
	survivingTemp := map[int64]bool{}
	for i, m := range msgs {
		if cur[i] != m.AppID && cur[i] != 0 {
			plan.Assign[m.ID] = cur[i]
			if cur[i] < 0 {
				survivingTemp[cur[i]] = true
			}
		}
	}
	for _, t := range newApps {
		if survivingTemp[t.id] {
			plan.NewApps = append(plan.NewApps, PlannedApp{TempID: t.id, Company: t.company, Role: t.role})
		}
	}
	mergeSrc := map[int64][]int64{}
	for _, a := range order {
		if a.real && a.mergedInto != 0 {
			mergeSrc[a.mergedInto] = append(mergeSrc[a.mergedInto], a.id)
		}
	}
	var targets []int64
	for t := range mergeSrc {
		targets = append(targets, t)
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i] < targets[j] })
	for _, t := range targets {
		src := mergeSrc[t]
		sort.Slice(src, func(i, j int) bool { return src[i] < src[j] })
		plan.Merges = append(plan.Merges, AppMerge{Target: t, Sources: src})
	}
	for _, a := range order {
		if !a.real || a.mergedInto != 0 {
			continue
		}
		if len(a.msgs) == 0 {
			if strings.TrimSpace(a.notes) == "" && !a.overridden {
				plan.DeleteEmpty = append(plan.DeleteEmpty, a.id)
			}
			continue
		}
		if a.company != a.origCo || a.role != a.origRole {
			plan.Renames = append(plan.Renames, AppRename{ID: a.id, Company: a.company, Role: a.role})
		}
	}
	return plan
}

type clusterStats struct {
	first, last time.Time
	terminal    bool // has an offer or rejection
	interviewed bool // has an interview or assessment
	onlyFollow  bool // every message is follow-up mail (no application confirmation)
}

func statsOf(cl []*wApp, msgs []RegroupMsg) clusterStats {
	st := clusterStats{onlyFollow: true}
	for _, a := range cl {
		for _, i := range a.msgs {
			m := msgs[i]
			if st.first.IsZero() || m.ReceivedAt.Before(st.first) {
				st.first = m.ReceivedAt
			}
			if m.ReceivedAt.After(st.last) {
				st.last = m.ReceivedAt
			}
			switch m.EventType {
			case EventOffer, EventRejected:
				st.terminal = true
			case EventInterviewInvite, EventAssessment:
				st.interviewed = true
			case EventOther:
			default:
				st.onlyFollow = false
			}
		}
	}
	return st
}

// mergeProgression joins two same-company clusters when one is clearly the next stage of
// the other even though the role wording differs: an offer or rejection thread that only
// contains follow-up mail and starts after an interviewed cluster began. With any other
// shape (confirmations in both, several clusters) it changes nothing.
func mergeProgression(clusters [][]*wApp, msgs []RegroupMsg) [][]*wApp {
	if len(clusters) != 2 {
		return clusters
	}
	a, b := statsOf(clusters[0], msgs), statsOf(clusters[1], msgs)
	early, late := 0, 1
	if b.first.Before(a.first) {
		early, late = 1, 0
	}
	es, ls := a, b
	if early == 1 {
		es, ls = b, a
	}
	if ls.terminal && ls.onlyFollow && es.interviewed && !es.terminal && ls.first.After(es.first) {
		return [][]*wApp{append(append([]*wApp{}, clusters[early]...), clusters[late]...)}
	}
	return clusters
}

func removeIdx(s []int, v int) []int {
	for i, x := range s {
		if x == v {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}

// compact lowercases and keeps letters and digits only, so "Ayuta Labs" == "ayutalabs".
func compact(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func companiesMatch(a, b string) bool {
	ca, cb := compact(a), compact(b)
	if ca == "" || cb == "" || isATSBrandName(a) || isATSBrandName(b) {
		return false
	}
	if ca == cb {
		return true
	}
	if len(ca) >= 3 && len(cb) >= 3 {
		return strings.Contains(ca, cb) || strings.Contains(cb, ca)
	}
	return false
}

// roleTokens normalises a role for comparison: "SDE - 1" ~ "Software Engineer - 1 (Backend)".
func roleTokens(r string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(r), func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsDigit(c)
	}) {
		switch w {
		case "sde", "swe":
			out["software"], out["engineer"] = true, true
		case "development", "developer", "engineering":
			if w != "development" {
				out["engineer"] = true
			}
		case "i":
			out["1"] = true
		case "ii":
			out["2"] = true
		default:
			out[w] = true
		}
	}
	return out
}

// rolesCompatible is true when either role is empty or one's tokens are a subset of the other's.
func rolesCompatible(a, b string) bool {
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return true
	}
	ta, tb := roleTokens(a), roleTokens(b)
	return subset(ta, tb) || subset(tb, ta)
}

func subset(a, b map[string]bool) bool {
	if len(a) == 0 {
		return true
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func isJobMail(m RegroupMsg) bool {
	return m.Direction == "out" || m.Body == "" || HasJobContext(m.From, m.Subject, m.Body)
}

func senderDomain(from string) string {
	addr := strings.ToLower(emailAddress(from))
	_, domain, _ := strings.Cut(addr, "@")
	return domain
}

var fragmentCompanyRe = regexp.MustCompile(`(?i)(^https?$|://|careers page|^(in|our|this|that|your) | position\b)`)

// isFragmentCompany is deliberately narrower than isPlausibleCompanyName: a
// stored name is only replaced when it is obviously a piece of a sentence, so
// real names such as "Media.net" are left alone.
func isFragmentCompany(c string) bool {
	return fragmentCompanyRe.MatchString(c)
}
