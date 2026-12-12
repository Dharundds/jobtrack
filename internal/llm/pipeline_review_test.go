package llm

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dharundds/jobtrack/internal/store"
	"github.com/rs/zerolog"
)

// Stopping mid-review must not save rule fallbacks as LLM results or delete the listing.
func TestReviewApplication_stoppedRunWritesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 { // the listing review says "remove this"
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"is_job_application\":false,\"reason\":\"newsletter\"}"}}]}`))
			return
		}
		cancel() // the user presses Stop while messages are being classified
		http.Error(w, "stopped", http.StatusInternalServerError)
	}))
	defer srv.Close()

	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := store.RunMigrations(st.DB, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	appID, _ := st.CreateApplication(bg, "Globex", "Engineer", "applied", nil)
	mid, err := st.InsertMessage(bg, store.MessageInsert{
		GmailID: "a", ThreadID: "t", Direction: "in", FromAddr: "hr@globex.example",
		Subject: "Your application", BodyExcerpt: "Hello", ReceivedAt: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateMessageClassification(bg, mid, appID, "applied", "rule"); err != nil {
		t.Fatal(err)
	}

	client := NewClient(store.LLMConfig{BaseURL: srv.URL, Model: "m"})
	_, err = ReviewApplicationWithLLM(ctx, st, zerolog.Nop(), client, "me@example.com", appID, 1)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	msg, err := st.GetMessage(bg, mid)
	if err != nil {
		t.Fatalf("message gone: %v", err)
	}
	if msg.ClassifiedBy != "rule" {
		t.Fatalf("classified_by = %q, want rule", msg.ClassifiedBy)
	}
	if _, err := st.GetApplication(bg, appID); err != nil {
		t.Fatalf("application removed: %v", err)
	}
	if calls.Load() < 2 {
		t.Fatalf("expected the run to reach message classification, calls = %d", calls.Load())
	}
}
