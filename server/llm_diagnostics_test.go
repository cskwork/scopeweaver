package server

import (
	"encoding/json"
	"github.com/cskwork/scopeweaver/llmpool"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPoolTimeoutDiagnostics(t *testing.T) {
	t.Setenv("SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS", "42")
	t.Setenv("SCOPEWEAVER_LLM_IDLE_TIMEOUT_SECONDS", "0")
	s := &Server{m: &Manager{}, llmHealth: llmpool.NewRegistry(nil, nil), jwtKey: []byte("diagnostic-fixture")}
	out := httptest.NewRecorder()
	s.Handler().ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/api/llm/pool", nil))
	if out.Code != http.StatusUnauthorized {
		t.Fatalf("diagnostics need authentication, got %d", out.Code)
	}
	raw, err := json.Marshal(s.llmPoolStatus()["timeouts"])
	if err != nil {
		t.Fatal(err)
	}
	var limits struct {
		Header int64                  `json:"header_seconds"`
		Idle   int64                  `json:"idle_seconds"`
		Recent []llmpool.Interruption `json:"recent"`
	}
	limits.Idle = -1
	if json.Unmarshal(raw, &limits) != nil || limits.Header != 42 || limits.Idle != 0 || limits.Recent == nil || len(limits.Recent) != 0 {
		t.Fatalf("unexpected limits %s", raw)
	}
}
