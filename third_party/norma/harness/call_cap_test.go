// Added by ScopeWeaver on 2026-12-18: per-call model deadline regression tests.
package harness

import (
	"context"
	"iter"
	"testing"
	"time"

	"github.com/Autumn-27/norma/llm"
)

// blockingModel sends nothing and blocks until its ctx is done, then yields a
// single error. It models a provider that accepts the request but never answers.
type blockingModel struct {
	calls int
}

func (m *blockingModel) call(ctx context.Context, _ llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error] {
	m.calls++
	return func(yield func(llm.StreamEvent, error) bool) {
		<-ctx.Done()
		yield(llm.StreamEvent{}, ctx.Err())
	}
}

// A model call capped by the run's MaxDuration must end with ReasonModelError
// within roughly the cap — NOT hang forever and NOT abort as if the user had
// stopped the run. This is the wedged-provider case: the loop's own budget kills
// the call while l.ctx stays alive.
func TestCallCapEndsWithModelError(t *testing.T) {
	m := &blockingModel{}
	in := QueryInput{
		Messages:    []llm.Message{llm.UserText("go")},
		MaxDuration: 300 * time.Millisecond,
	}
	start := time.Now()
	term := drainWithCtx(t, context.Background(), in, QueryDeps{CallModel: m.call})
	elapsed := time.Since(start)

	if term.Reason != ReasonModelError {
		t.Fatalf("reason=%v, want ReasonModelError", term.Reason)
	}
	// Effective cap = max(remaining, 1s floor) = 1s for a 300ms budget. Prove
	// the cap killed the call (a wedged provider with no cap would hang until the
	// test binary times out); allow slack over the 1s floor.
	if elapsed < 900*time.Millisecond || elapsed > 2*time.Second {
		t.Fatalf("run took %v, want ~1s (the per-call floor)", elapsed)
	}
	if m.calls == 0 {
		t.Fatal("model was never called")
	}
}

// With no MaxDuration the same fake must behave exactly as before: only a
// PARENT-ctx cancellation ends the run, and it aborts streaming (unchanged).
func TestNoCapParentCancelStillAbortsStreaming(t *testing.T) {
	m := &blockingModel{}
	in := QueryInput{
		Messages:    []llm.Message{llm.UserText("go")},
		MaxDuration: 0, // no wall-clock budget
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(300 * time.Millisecond)
		cancel()
	}()
	term := drainWithCtx(t, ctx, in, QueryDeps{CallModel: m.call})

	if term.Reason != ReasonAbortedStreaming {
		t.Fatalf("reason=%v, want ReasonAbortedStreaming (parent cancel, no cap)", term.Reason)
	}
}
