package store

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// RegroupOps is a precomputed set of grouping changes applied atomically.
type RegroupOps struct {
	NewApps     []RegroupNewApp
	Assign      map[int64]int64 // message id -> application id (negative = RegroupNewApp.TempID)
	Merges      []RegroupMerge
	Renames     []RegroupRename
	DeleteEmpty []int64
	Ignore      []int64 // messages to detach and never re-group
	Reclassify  map[int64]string
}

type RegroupNewApp struct {
	TempID  int64
	Company string
	Role    string
}

type RegroupMerge struct {
	Target  int64
	Sources []int64
}

type RegroupRename struct {
	ID      int64
	Company string
	Role    string
}

// RegroupMessage is a linked, non-ignored message for the planner.
type RegroupMessage struct {
	ID            int64
	ApplicationID int64
	From          string
	Subject       string
	EventType     string
	ReceivedAt    time.Time
	Body          string
	Direction     string
	ThreadID      string
}

// ListRegroupMessages returns linked, non-ignored messages.
func (s *Store) ListRegroupMessages(ctx context.Context) ([]RegroupMessage, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, application_id, from_addr, subject, event_type, received_at, body_excerpt, direction, thread_id
		FROM messages WHERE application_id IS NOT NULL AND ignored = 0
		ORDER BY received_at ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RegroupMessage
	for rows.Next() {
		var m RegroupMessage
		var at string
		if err := rows.Scan(&m.ID, &m.ApplicationID, &m.From, &m.Subject, &m.EventType, &at, &m.Body, &m.Direction, &m.ThreadID); err != nil {
			return nil, err
		}
		m.ReceivedAt, _ = time.Parse(time.RFC3339, at)
		out = append(out, m)
	}
	return out, rows.Err()
}

// ApplyRegroup applies ops in one transaction and returns the ids of applications that
// still exist and were touched (so callers can recompute their status).
func (s *Store) ApplyRegroup(ctx context.Context, ops RegroupOps) ([]int64, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC().Format(time.RFC3339)
	resolve := map[int64]int64{}
	touched := map[int64]struct{}{}

	for _, n := range ops.NewApps {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO applications (company, role, status, source, created_at, updated_at)
			VALUES (?, ?, 'applied', 'email', ?, ?)
		`, n.Company, n.Role, now, now)
		if err != nil {
			return nil, err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		resolve[n.TempID] = id
		touched[id] = struct{}{}
	}

	for msgID, target := range ops.Assign {
		if target < 0 {
			real, ok := resolve[target]
			if !ok {
				continue
			}
			target = real
		}
		if _, err := tx.ExecContext(ctx, `UPDATE messages SET application_id = ? WHERE id = ?`, target, msgID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE events SET application_id = ? WHERE message_id = ?`, target, msgID); err != nil {
			return nil, err
		}
		touched[target] = struct{}{}
	}

	for id, event := range ops.Reclassify {
		var appID sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT application_id FROM messages WHERE id = ?`, id).Scan(&appID); err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE messages SET event_type = ?, classified_by = 'rule' WHERE id = ?`, event, id); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE events SET type = ? WHERE message_id = ?`, event, id); err != nil {
			return nil, err
		}
		if appID.Valid {
			touched[appID.Int64] = struct{}{}
		}
	}

	for _, id := range ops.Ignore {
		var appID sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT application_id FROM messages WHERE id = ?`, id).Scan(&appID); err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM events WHERE message_id = ?`, id); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE messages SET application_id = NULL, ignored = 1, classified_by = 'job_alert' WHERE id = ?`, id); err != nil {
			return nil, err
		}
		if appID.Valid {
			touched[appID.Int64] = struct{}{}
		}
	}

	for _, m := range ops.Merges {
		if err := mergeInto(ctx, tx, m, now); err != nil {
			return nil, err
		}
		touched[m.Target] = struct{}{}
		for _, src := range m.Sources {
			delete(touched, src)
		}
	}

	for _, r := range ops.Renames {
		if _, err := tx.ExecContext(ctx, `UPDATE applications SET company = ?, role = ?, updated_at = ? WHERE id = ?`,
			r.Company, r.Role, now, r.ID); err != nil {
			return nil, err
		}
		touched[r.ID] = struct{}{}
	}

	for _, id := range ops.DeleteEmpty {
		// Re-check inside the transaction: never delete an app that still has mail, notes or a manual status.
		var msgs, overridden int
		var notes string
		if err := tx.QueryRowContext(ctx, `
			SELECT (SELECT COUNT(*) FROM messages WHERE application_id = ? AND ignored = 0),
			       status_overridden, notes FROM applications WHERE id = ?
		`, id, id).Scan(&msgs, &overridden, &notes); err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return nil, err
		}
		if msgs > 0 || overridden == 1 || strings.TrimSpace(notes) != "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM applications WHERE id = ?`, id); err != nil {
			return nil, err
		}
		delete(touched, id)
	}
	// Merged or deleted applications no longer exist to recompute.
	for id := range touched {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM applications WHERE id = ?`, id).Scan(&n); err != nil {
			return nil, err
		}
		if n == 0 {
			delete(touched, id)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	out := make([]int64, 0, len(touched))
	for id := range touched {
		out = append(out, id)
	}
	return out, nil
}

// mergeInto folds source applications into target without losing notes, a manual
// status, or the earliest applied date.
func mergeInto(ctx context.Context, tx *sql.Tx, m RegroupMerge, now string) error {
	type row struct {
		status     string
		overridden int
		notes      string
		applied    sql.NullString
	}
	load := func(id int64) (row, error) {
		var r row
		err := tx.QueryRowContext(ctx, `SELECT status, status_overridden, notes, applied_at FROM applications WHERE id = ?`, id).
			Scan(&r.status, &r.overridden, &r.notes, &r.applied)
		return r, err
	}
	t, err := load(m.Target)
	if err != nil {
		return err
	}
	notes := strings.TrimSpace(t.notes)
	for _, src := range m.Sources {
		if src == m.Target {
			continue
		}
		sr, err := load(src)
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return err
		}
		if n := strings.TrimSpace(sr.notes); n != "" && !strings.Contains(notes, n) {
			if notes != "" {
				notes += "\n\n"
			}
			notes += n
		}
		if t.overridden == 0 && sr.overridden == 1 {
			t.status, t.overridden = sr.status, 1
		}
		if sr.applied.Valid && (!t.applied.Valid || sr.applied.String < t.applied.String) {
			t.applied = sr.applied
		}
		if _, err := tx.ExecContext(ctx, `UPDATE messages SET application_id = ? WHERE application_id = ?`, m.Target, src); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE events SET application_id = ? WHERE application_id = ?`, m.Target, src); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM applications WHERE id = ?`, src); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE applications SET notes = ?, status = ?, status_overridden = ?, applied_at = ?, updated_at = ? WHERE id = ?
	`, notes, t.status, t.overridden, t.applied, now, m.Target)
	return err
}
