package handlers

import (
	"net/http"
	"sort"
	"strconv"

	"github.com/dharundds/jobtrack/internal/api/apperrors"
	"github.com/dharundds/jobtrack/internal/api/middleware"
	"github.com/dharundds/jobtrack/internal/classify"
	"github.com/gin-gonic/gin"
)

type regroupRequest struct {
	// DryRun must be explicitly false to change anything.
	DryRun *bool `json:"dry_run"`
}

type regroupLine struct {
	Kind   string `json:"kind"` // move | merge | rename | delete | create
	Text   string `json:"text"`
	Detail string `json:"detail,omitempty"`
}

// Regroup previews (dry_run) or applies a regrouping of existing applications.
func (h *ApplicationsHandler) Regroup(c *gin.Context) {
	var req regroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.AbortWithError(c, apperrors.BadRequest("invalid_body", err.Error()))
		return
	}
	dryRun := req.DryRun == nil || *req.DryRun
	ctx := c.Request.Context()
	plan, apps, err := classify.BuildRegroupPlan(ctx, h.Store)
	if err != nil {
		middleware.AbortWithError(c, apperrors.Internal("failed to build regroup plan: "+err.Error()))
		return
	}

	label := map[int64]string{}
	for _, a := range apps {
		l := a.Company
		if a.Role != "" {
			l += " — " + a.Role
		}
		if l == "" {
			l = "(unnamed)"
		}
		label[a.ID] = l
	}
	for _, n := range plan.NewApps {
		l := n.Company
		if n.Role != "" {
			l += " — " + n.Role
		}
		label[n.TempID] = l + " (new)"
	}

	var lines []regroupLine
	for _, m := range plan.Merges {
		for _, s := range m.Sources {
			lines = append(lines, regroupLine{Kind: "merge", Text: label[s] + "  →  " + label[m.Target]})
		}
	}
	type pair struct{ from, to int64 }
	moves := map[pair]int{}
	// Source application of each moved message is its current owner; recompute from plan keys.
	msgs, err := h.Store.ListRegroupMessages(ctx)
	if err != nil {
		middleware.AbortWithError(c, apperrors.Internal("failed to load messages"))
		return
	}
	for _, m := range msgs {
		if to, ok := plan.Assign[m.ID]; ok {
			moves[pair{m.ApplicationID, to}]++
		}
	}
	merged := map[int64]int64{}
	for _, m := range plan.Merges {
		for _, s := range m.Sources {
			merged[s] = m.Target
		}
	}
	var mv []regroupLine
	for p, n := range moves {
		if t, ok := merged[p.from]; ok && t == p.to {
			continue // already described by the merge line
		}
		mv = append(mv, regroupLine{Kind: "move", Text: label[p.from] + "  →  " + label[p.to], Detail: pluralMessages(n)})
	}
	sort.Slice(mv, func(i, j int) bool { return mv[i].Text < mv[j].Text })
	lines = append(lines, mv...)
	for _, r := range plan.Renames {
		lines = append(lines, regroupLine{Kind: "rename", Text: label[r.ID] + "  →  " + r.Company + roleSuffix(r.Role)})
	}
	if len(plan.Ignore) > 0 {
		drop := map[int64]bool{}
		for _, id := range plan.Ignore {
			drop[id] = true
		}
		for _, m := range msgs {
			if drop[m.ID] {
				lines = append(lines, regroupLine{Kind: "remove", Text: label[m.ApplicationID] + "  ✕  " + m.Subject, Detail: ignoreReason(m.From, m.Subject)})
			}
		}
	}
	for _, m := range msgs {
		if event, ok := plan.Reclassify[m.ID]; ok {
			lines = append(lines, regroupLine{Kind: "status", Text: label[m.ApplicationID] + "  →  " + event, Detail: m.Subject})
		}
	}
	for _, id := range plan.DeleteEmpty {
		lines = append(lines, regroupLine{Kind: "delete", Text: label[id], Detail: "no messages left"})
	}

	resp := gin.H{
		"dry_run": dryRun,
		"summary": gin.H{
			"messages_moved": len(plan.Assign),
			"merges":         len(plan.Merges),
			"new":            len(plan.NewApps),
			"renames":        len(plan.Renames),
			"deleted":        len(plan.DeleteEmpty),
			"ignored":        len(plan.Ignore),
			"reclassified":   len(plan.Reclassify),
		},
		"lines": lines,
		"empty": plan.Empty(),
	}
	if !dryRun && !plan.Empty() {
		if err := classify.ApplyRegroupPlan(ctx, h.Store, plan); err != nil {
			middleware.AbortWithError(c, apperrors.Internal("regroup failed: "+err.Error()))
			return
		}
	}
	c.JSON(http.StatusOK, resp)
}

func ignoreReason(from, subject string) string {
	if classify.IsJobAlert(from, subject) {
		return "job alert"
	}
	return "not about an application"
}

func pluralMessages(n int) string {
	if n == 1 {
		return "1 message"
	}
	return strconv.Itoa(n) + " messages"
}

func roleSuffix(r string) string {
	if r == "" {
		return ""
	}
	return " — " + r
}
