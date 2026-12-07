package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dharundds/jobtrack/internal/config"
	"github.com/dharundds/jobtrack/internal/store"
	"github.com/gin-gonic/gin"
)

func newSettingsHandler(t *testing.T, savedBase string) *SettingsHandler {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := store.RunMigrations(st.DB, filepath.Join("..", "..", "..", "migrations")); err != nil {
		t.Fatal(err)
	}
	key := bytes.Repeat([]byte{7}, 32)
	if err := st.SetLLMConfig(context.Background(), key, savedBase, "saved-model", "saved-secret", true); err != nil {
		t.Fatal(err)
	}
	return &SettingsHandler{Store: st, Cfg: &config.Config{TokenEncKey: key}}
}

func postTest(t *testing.T, h *SettingsHandler, body string) map[string]any {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/settings/llm/test", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	h.TestLLM(c)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out
}

func okServer(t *testing.T, auth *string, model *string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/chat/completions") {
			*auth = r.Header.Get("Authorization")
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			*model, _ = b["model"].(string)
		}
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"ok\":true}"}}]}`))
	}))
}

func TestTestLLM_usesUnsavedValuesAndNeverSendsSavedKeyToAnotherServer(t *testing.T) {
	var auth, model string
	srv := okServer(t, &auth, &model)
	defer srv.Close()

	h := newSettingsHandler(t, "https://saved.example/v1")
	res := postTest(t, h, `{"base_url":"`+srv.URL+`","model":"draft-model"}`)
	if res["ok"] != true {
		t.Fatalf("expected ok, got %v", res)
	}
	if model != "draft-model" {
		t.Errorf("draft model not used: %q", model)
	}
	if auth != "" {
		t.Errorf("saved key leaked to a different server: %q", auth)
	}

	// An explicitly typed key is used.
	res = postTest(t, h, `{"base_url":"`+srv.URL+`","model":"m","api_key":"typed"}`)
	if res["ok"] != true || auth != "Bearer typed" {
		t.Errorf("typed key not used: ok=%v auth=%q", res["ok"], auth)
	}
}

func TestTestLLM_savedKeyUsedWhenServerUnchanged(t *testing.T) {
	var auth, model string
	srv := okServer(t, &auth, &model)
	defer srv.Close()

	h := newSettingsHandler(t, srv.URL+"/v1")
	// Same server (with or without the /v1 suffix), model edited only.
	res := postTest(t, h, `{"base_url":"`+srv.URL+`","model":"edited"}`)
	if res["ok"] != true || auth != "Bearer saved-secret" || model != "edited" {
		t.Errorf("ok=%v auth=%q model=%q", res["ok"], auth, model)
	}
}
