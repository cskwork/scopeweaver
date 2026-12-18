package agent

import (
	"testing"
	"time"

	"github.com/cskwork/scopeweaver/llmnet"
)

func TestLLMTimeoutsFromEnv(t *testing.T) {
	t.Setenv("SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS", "")
	t.Setenv("SCOPEWEAVER_LLM_IDLE_TIMEOUT_SECONDS", "")
	if got := llmTimeoutsFromEnv(); got != llmnet.DefaultTimeouts {
		t.Fatalf("absent env: got %+v, want defaults %+v", got, llmnet.DefaultTimeouts)
	}
	t.Setenv("SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS", "30")
	t.Setenv("SCOPEWEAVER_LLM_IDLE_TIMEOUT_SECONDS", "0") // 0 disables
	got := llmTimeoutsFromEnv()
	if got.ResponseHeader != 30*time.Second || got.Idle != 0 {
		t.Fatalf("override: got %+v, want header=30s idle=0", got)
	}
	t.Setenv("SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS", "bogus")
	if got := llmTimeoutsFromEnv(); got.ResponseHeader != llmnet.DefaultTimeouts.ResponseHeader {
		t.Fatalf("non-numeric env: got %v, want default", got.ResponseHeader)
	}
}
