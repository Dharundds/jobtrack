package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dharundds/jobtrack/internal/store"
)

func TestChatComplete_RetriesWithoutOptionalFields(t *testing.T) {
	var mu sync.Mutex
	var bodies []map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		bodies = append(bodies, body)
		mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer nvapi-test" {
			t.Errorf("missing bearer auth")
		}
		// Strict provider: rejects any request carrying optional fields.
		if _, ok := body["reasoning_effort"]; ok {
			http.Error(w, `{"error":"extra inputs not permitted"}`, http.StatusBadRequest)
			return
		}
		if _, ok := body["response_format"]; ok {
			http.Error(w, `{"error":"unsupported"}`, http.StatusUnprocessableEntity)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"ok\":true}"}}]}`))
	}))
	defer srv.Close()

	c := NewClient(store.LLMConfig{BaseURL: srv.URL, Model: "m", APIKey: "nvapi-test"})
	got, err := c.chatComplete(context.Background(), classifyTimeout, "sys", "user")
	if err != nil {
		t.Fatalf("chatComplete: %v", err)
	}
	// A second request must reuse the working variant: exactly one more call.
	if _, err := c.chatComplete(context.Background(), classifyTimeout, "sys", "user"); err != nil {
		t.Fatalf("second chatComplete: %v", err)
	}
	if len(bodies) != 4 {
		t.Fatalf("expected 3 attempts + 1 cached call, got %d", len(bodies))
	}
	bodies = bodies[:3]
	if !strings.Contains(got, "ok") {
		t.Fatalf("unexpected content %q", got)
	}
	if len(bodies) != 3 {
		t.Fatalf("expected 3 attempts, got %d", len(bodies))
	}
}

func TestChatComplete_NoRetryOnServerError(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient(store.LLMConfig{BaseURL: srv.URL, Model: "m"})
	if _, err := c.chatComplete(context.Background(), classifyTimeout, "s", "u"); err == nil {
		t.Fatal("expected error")
	}
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

func TestCheck_FailsOnBadKeyEvenWhenModelsIsPublic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			_, _ = w.Write([]byte(`{"data":[]}`)) // public, no auth needed
			return
		}
		http.Error(w, `{"detail":"Authorization failed"}`, http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := NewClient(store.LLMConfig{BaseURL: srv.URL, Model: "m", APIKey: "bad"})
	if !c.Ping(context.Background()) {
		t.Fatal("ping should succeed on public /models")
	}
	err := c.Check(context.Background())
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected 401 error, got %v", err)
	}
}

func TestChatComplete_TimeoutErrorIsDescriptive(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-time.After(5 * time.Second):
		}
	}))
	defer srv.Close()
	defer close(release) // runs first: unblock the handler so Close can return

	c := NewClient(store.LLMConfig{BaseURL: srv.URL, Model: "slow-model"})
	_, err := c.chatComplete(context.Background(), 50*time.Millisecond, "s", "u")
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	for _, want := range []string{"timed out", "slow-model", "host=", "limit 50ms"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q missing %q", msg, want)
		}
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error should wrap context.DeadlineExceeded")
	}
}

func TestChatComplete_RetriesOn429(t *testing.T) {
	old := rateLimitBackoffBase
	rateLimitBackoffBase = time.Millisecond
	defer func() { rateLimitBackoffBase = old }()

	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			http.Error(w, `{"status":429,"title":"Too Many Requests"}`, http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"ok\":true}"}}]}`))
	}))
	defer srv.Close()

	c := NewClient(store.LLMConfig{BaseURL: srv.URL, Model: "m429"})
	if _, err := c.chatComplete(context.Background(), classifyTimeout, "s", "u"); err != nil {
		t.Fatalf("expected success after retries: %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 calls, got %d", calls)
	}
}

func TestBackoffDelay(t *testing.T) {
	if got := backoffDelay(0, "7"); got != 7*time.Second {
		t.Errorf("retry-after: got %v", got)
	}
	if got := backoffDelay(10, ""); got != 30*time.Second {
		t.Errorf("cap: got %v", got)
	}
}
