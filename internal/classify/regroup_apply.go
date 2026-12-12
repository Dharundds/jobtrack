package classify

import (
	"context"

	"github.com/dharundds/jobtrack/internal/store"
)

// BuildRegroupPlan loads current data and computes the plan (no writes).
func BuildRegroupPlan(ctx context.Context, st *store.Store) (RegroupPlan, []store.ApplicationFull, error) {
	apps, err := st.ListApplicationsFull(ctx, "", "")
	if err != nil {
		return RegroupPlan{}, nil, err
	}
	rows, err := st.ListRegroupMessages(ctx)
	if err != nil {
		return RegroupPlan{}, nil, err
	}
	ra := make([]RegroupApp, len(apps))
	for i, a := range apps {
		ra[i] = RegroupApp{ID: a.ID, Company: a.Company, Role: a.Role, Status: a.Status,
			Overridden: a.StatusOverridden, Notes: a.Notes}
	}
	rm := make([]RegroupMsg, len(rows))
	for i, m := range rows {
		rm[i] = RegroupMsg{ID: m.ID, AppID: m.ApplicationID, From: m.From, Subject: m.Subject,
			EventType: m.EventType, ReceivedAt: m.ReceivedAt,
			Body: m.Body, Direction: m.Direction, ThreadID: m.ThreadID}
	}
	return PlanRegroup(ra, rm), apps, nil
}

// ApplyRegroupPlan writes the plan and recomputes status for touched applications.
func ApplyRegroupPlan(ctx context.Context, st *store.Store, plan RegroupPlan) error {
	ops := store.RegroupOps{Assign: plan.Assign, DeleteEmpty: plan.DeleteEmpty, Ignore: plan.Ignore, Reclassify: plan.Reclassify}
	for _, n := range plan.NewApps {
		ops.NewApps = append(ops.NewApps, store.RegroupNewApp{TempID: n.TempID, Company: n.Company, Role: n.Role})
	}
	for _, m := range plan.Merges {
		ops.Merges = append(ops.Merges, store.RegroupMerge{Target: m.Target, Sources: m.Sources})
	}
	for _, r := range plan.Renames {
		ops.Renames = append(ops.Renames, store.RegroupRename{ID: r.ID, Company: r.Company, Role: r.Role})
	}
	touched, err := st.ApplyRegroup(ctx, ops)
	if err != nil {
		return err
	}
	for _, id := range touched {
		if err := RecomputeApplicationStatusFromEvents(ctx, st, id); err != nil {
			return err
		}
	}
	return nil
}
