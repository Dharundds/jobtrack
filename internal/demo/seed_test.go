package demo_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/dharundds/jobtrack/internal/demo"
	"github.com/dharundds/jobtrack/internal/store"
)

func openStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := store.RunMigrations(st.DB, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestSeed_populatesOnceAndIsIdempotent(t *testing.T) {
	st := openStore(t)
	ctx := context.Background()

	seeded, err := demo.Seed(ctx, st)
	if err != nil || !seeded {
		t.Fatalf("first seed: seeded=%v err=%v", seeded, err)
	}
	apps, _ := st.ListApplications(ctx)
	if len(apps) < 10 {
		t.Fatalf("expected a realistic demo set, got %d applications", len(apps))
	}
	if acc, err := st.GetAccount(ctx); err != nil || acc.Email != demo.Email {
		t.Fatalf("demo account missing: %v %v", acc, err)
	}

	seeded, err = demo.Seed(ctx, st)
	if err != nil || seeded {
		t.Fatalf("second seed should be a no-op: seeded=%v err=%v", seeded, err)
	}
	again, _ := st.ListApplications(ctx)
	if len(again) != len(apps) {
		t.Fatalf("seed duplicated data: %d -> %d", len(apps), len(again))
	}
}

func TestSeed_refusesRealAccount(t *testing.T) {
	st := openStore(t)
	ctx := context.Background()
	if _, err := st.UpsertAccount(ctx, "someone@gmail.com", "enc"); err != nil {
		t.Fatal(err)
	}
	if _, err := demo.Seed(ctx, st); err == nil {
		t.Fatal("expected demo seed to refuse a database with a real account")
	}
}
