package agent

import (
	"context"
	"errors"
	"github.com/Autumn-27/norma/llm"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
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

	t.Setenv("SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS", "9223372037")
	if got := llmTimeoutsFromEnv(); got.ResponseHeader != llmnet.DefaultTimeouts.ResponseHeader {
		t.Errorf("overflow must keep default timeout, got %v", got.ResponseHeader)
	}
}

func TestStalledRateLimitBodyRetainsIdleTimeout(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	client, err := llmnet.NewClientTimeouts("", true, nil, llmnet.Timeouts{Idle: 100 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	client.Transport = quotaAwareTransport{base: client.Transport}
	provider, err := llm.NewProvider(llm.Config{Format: llm.FormatAnthropic, Model: "test", BaseURL: srv.URL, APIKey: "fixture", HTTPClient: client})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	_, _, _, err = provider.Complete(ctx, llm.CompletionRequest{Messages: []llm.Message{llm.UserText("test")}})
	if !errors.Is(err, llmnet.ErrIdleTimeout) || calls.Load() != 1 || ctx.Err() != nil {
		t.Fatalf("got %v after %d calls with parent=%v", err, calls.Load(), ctx.Err())
	}
}
