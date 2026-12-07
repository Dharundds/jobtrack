package store_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dharundds/jobtrack/internal/store"
)

func TestApplyRegroup_mergeKeepsNotesAndManualStatus(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := store.RunMigrations(st.DB, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	exec := func(q string, a ...any) {
		t.Helper()
		if _, err := st.DB.ExecContext(ctx, q, a...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO applications (id, company, role, status, notes, created_at, updated_at) VALUES (1,'Acme','Eng','applied','target note','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	exec(`INSERT INTO applications (id, company, role, status, status_overridden, notes, created_at, updated_at) VALUES (2,'Acme','','offer',1,'source note','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	exec(`INSERT INTO applications (id, company, created_at, updated_at) VALUES (3,'Pat Lee','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	exec(`INSERT INTO applications (id, company, notes, created_at, updated_at) VALUES (4,'Keeps Notes','mine','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	exec(`INSERT INTO messages (id, gmail_id, thread_id, application_id, direction, received_at) VALUES (10,'g10','t1',2,'in','2026-01-02T00:00:00Z')`)
	exec(`INSERT INTO events (application_id, type, occurred_at, message_id) VALUES (2,'interview_invite','2026-01-02T00:00:00Z',10)`)

	touched, err := st.ApplyRegroup(ctx, store.RegroupOps{
		Merges:      []store.RegroupMerge{{Target: 1, Sources: []int64{2}}},
		DeleteEmpty: []int64{3, 4}, // 3 is empty and plain; 4 has notes and must survive
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(touched) != 1 || touched[0] != 1 {
		t.Fatalf("touched = %v", touched)
	}

	var notes, status string
	var overridden int
	if err := st.DB.QueryRow(`SELECT notes, status, status_overridden FROM applications WHERE id = 1`).Scan(&notes, &status, &overridden); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(notes, "target note") || !strings.Contains(notes, "source note") {
		t.Errorf("notes lost: %q", notes)
	}
	if status != "offer" || overridden != 1 {
		t.Errorf("manual status lost: %q overridden=%d", status, overridden)
	}
	var n int
	st.DB.QueryRow(`SELECT COUNT(*) FROM applications WHERE id IN (2,3)`).Scan(&n)
	if n != 0 {
		t.Errorf("source and empty apps should be gone, %d remain", n)
	}
	st.DB.QueryRow(`SELECT COUNT(*) FROM applications WHERE id = 4`).Scan(&n)
	if n != 1 {
		t.Error("application with notes must not be deleted")
	}
	var app int64
	st.DB.QueryRow(`SELECT application_id FROM messages WHERE id = 10`).Scan(&app)
	if app != 1 {
		t.Errorf("message not moved: %d", app)
	}
	st.DB.QueryRow(`SELECT application_id FROM events WHERE message_id = 10`).Scan(&app)
	if app != 1 {
		t.Errorf("event not moved: %d", app)
	}
}
