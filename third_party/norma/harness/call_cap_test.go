// Added by ScopeWeaver on 2026-12-18: per-call model deadline regression tests.
package harness

import (
	"context"
	"encoding/json"
	"io"
	"iter"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	"github.com/Autumn-27/norma/tool"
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

// The primary budget can expire during a tool. Its checkpoint has a separate
// turn limit and must retain the parent's deadline, even for a slow model.
func TestCallCapPreservesSettlementContext(t *testing.T) {
	for _, mode := range []string{"stream", "sync"} {
		t.Run(mode, func(t *testing.T) {
			parent, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			outer, _ := parent.Deadline()
			var deadlines []time.Time
			observe := func(ctx context.Context) {
				deadline, _ := ctx.Deadline()
				deadlines = append(deadlines, deadline)
			}
			stream := &scriptedModel{turns: [][]llm.StreamEvent{
				toolTurn("wait", "sleep", `{"seconds":3600}`), textTurn("saved"),
			}}
			syncModel := &scriptedSyncModel{turns: []syncTurn{
				syncToolTurn("wait", "sleep", `{"seconds":3600}`), syncTextTurn("saved"),
			}}
			term := drainWithCtx(t, parent, QueryInput{
				Messages:       []llm.Message{llm.UserText("go")},
				NonStreaming:   mode == "sync",
				Tools:          tool.NewRegistry(tool.NewSleep()),
				PermissionMode: permission.ModeBypass,
				MaxDuration:    100 * time.Millisecond,
				Settlement:     &Settlement{Prompt: "checkpoint"},
			}, QueryDeps{
				CallModel: func(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error] {
					observe(ctx)
					return stream.call(ctx, req)
				},
				CallModelSync: func(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error) {
					observe(ctx)
					return syncModel.call(ctx, req)
				},
			})
			if term.Reason != ReasonTimeout || term.Text != "saved" || len(deadlines) != 2 {
				t.Fatalf("reason=%v text=%q calls=%d", term.Reason, term.Text, len(deadlines))
			}
			if deadlines[0].IsZero() || !deadlines[0].Before(outer) || !deadlines[1].Equal(outer) {
				t.Fatalf("primary and checkpoint deadlines %v, want a capped call then parent deadline %v", deadlines, outer)
			}
		})
	}
}

func TestCallCapDiscardsInterruptedToolInput(t *testing.T) {
	for _, mode := range []string{"deadline", "eof", "truncated", "invalid"} {
		t.Run(mode, func(t *testing.T) {
			calls := 0
			call := func(ctx context.Context, _ llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error] {
				calls++
				return func(yield func(llm.StreamEvent, error) bool) {
					if calls > 1 {
						yield(llm.StreamEvent{}, context.DeadlineExceeded)
						return
					}
					raw := `{"value":`
					if mode == "invalid" {
						raw = `{"value":}`
					}
					if !yield(llm.StreamEvent{Type: llm.SEToolUseStart, ToolID: "incomplete", ToolName: "fixture"}, nil) ||
						!yield(llm.StreamEvent{Type: llm.SEToolInputJSON, Text: raw}, nil) {
						return
					}
					switch mode {
					case "deadline":
						yield(llm.StreamEvent{}, context.DeadlineExceeded)
					case "truncated", "invalid":
						yield(llm.StreamEvent{Type: llm.SEMessageStop}, nil)
					}
				}
			}
			in := QueryInput{Messages: []llm.Message{llm.UserText("go")}, MaxDuration: time.Second, Tools: tool.NewRegistry()}
			var reason TerminalReason
			for event, err := range Query(t.Context(), in, QueryDeps{CallModel: call}) {
				if err != nil {
					t.Fatal(err)
				}
				if event.Kind == KindToolUse {
					t.Errorf("interrupted input was dispatched as %s", event.ToolUse.Input)
				}
				if event.Kind == KindResult {
					reason = event.Terminal.Reason
				}
			}
			if reason != ReasonModelError || calls != 1 {
				t.Fatalf("reason=%v calls=%d, want one failed model call", reason, calls)
			}
		})
	}
}

// Test the wire adapter as well as the harness: a bare EOF must not become
// a synthetic success for the pending block, even if its JSON looks complete.
func TestOpenAIStreamRequiresToolCompletion(t *testing.T) {
	const start = `data: {"choices":[{"delta":{"tool_calls":[{"id":"call","index":0,"type":"function","function":{"name":"fixture"}}]}}]}` + "\n\n"
	const parallel = `data: {"choices":[{"delta":{"tool_calls":[{"id":"a","index":0,"function":{"name":"first"}},{"id":"b","index":1,"function":{"name":"second"}}]}}]}` + "\n\n"
	const partial = `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{"}}]}}]}` + "\n\n"
	const complete = `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{}"}}]}}]}` + "\n\n"
	const finish = `data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}` + "\n\n"
	const length = `data: {"choices":[{"delta":{},"finish_reason":"length"}]}` + "\n\n"
	const done = "data: [DONE]\n\n"
	for _, tc := range []struct {
		name, body string
		wantCall   bool
	}{
		{"two names then EOF", parallel, false},
		{"two names then incomplete input", parallel + partial + finish + done, false},
		{"name then EOF", start, false},
		{"fragment then EOF", start + partial, false},
		{"valid prefix then EOF", start + complete, false},
		{"limit", start + length + done, false},
		{"truncated at marker", start + partial + finish + done, false},
		{"explicit no arguments", start + finish + done, true},
		{"explicit object", start + complete + finish + done, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			provider, err := llm.NewProvider(llm.Config{Format: llm.FormatOpenAI, BaseURL: srv.URL, Model: "test", APIKey: "fixture", HTTPClient: srv.Client()})
			if err != nil {
				t.Fatal(err)
			}
			in := QueryInput{Messages: []llm.Message{llm.UserText("go")}, Tools: tool.NewRegistry(), MaxTurns: 1, Provider: provider}
			var calls int
			var reason TerminalReason
			for event, err := range Query(t.Context(), in, QueryDeps{}) {
				if err != nil {
					t.Fatal(err)
				}
				if event.Kind == KindToolUse {
					calls++
					if string(event.ToolUse.Input) != "{}" {
						t.Errorf("input=%s", event.ToolUse.Input)
					}
				}
				if event.Kind == KindResult {
					reason = event.Terminal.Reason
				}
			}
			if (tc.wantCall && calls != 1) || (!tc.wantCall && (calls != 0 || reason != ReasonModelError)) {
				t.Fatalf("dispatches=%d reason=%v, expected dispatch=%v", calls, reason, tc.wantCall)
			}
		})
	}
}

func TestOpenAIBatchRetainsIndexedInputs(t *testing.T) {
	const frames = `data: {"choices":[{"delta":{"tool_calls":[{"id":"a","index":0,"function":{"name":"first"}},{"id":"b","index":1,"function":{"name":"second"}}]}}]}

data: {"choices":[{"delta":{"tool_calls":[{"index":1,"function":{"arguments":"{\"n\":2}"}},{"index":0,"function":{"arguments":"{\"n\":1}"}}]}}]}

data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}

data: [DONE]

`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, frames)
	}))
	defer srv.Close()
	provider, err := llm.NewProvider(llm.Config{Format: llm.FormatOpenAI, BaseURL: srv.URL, Model: "test", APIKey: "fixture", HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	acc := llm.NewAccumulator()
	for event, err := range provider.Stream(t.Context(), llm.CompletionRequest{Messages: []llm.Message{llm.UserText("go")}}) {
		if err != nil {
			t.Fatal(err)
		}
		acc.Add(event)
	}
	calls := acc.Message().ToolUses()
	if len(calls) != 2 || calls[0].ID != "a" || calls[1].ID != "b" || string(calls[0].Input) != `{"n":1}` || string(calls[1].Input) != `{"n":2}` {
		t.Fatalf("incorrectly bound arguments: %+v", calls)
	}
}

// A wire-level regression for the registered raw-input contract. Ordinary
// handlers and incomplete streams must never receive the same malformed bytes.
func TestOpenAIRawInputRequiresOptInAndCompletion(t *testing.T) {
	const frame = `data: {"choices":[{"delta":{"tool_calls":[{"id":"one","index":0,"function":{"name":"record","arguments":"{\"content\":[],}"}}]}}]}` + "\n\n"
	const finish = `data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}` + "\n\n"
	for _, tc := range []struct {
		name          string
		raw, finished bool
	}{
		{"explicit raw", true, true}, {"ordinary", false, true}, {"incomplete raw", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got json.RawMessage
			handler := recordingSpec("record", tc.raw, &got)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, frame)
				if tc.finished {
					_, _ = io.WriteString(w, finish)
				}
			}))
			defer srv.Close()
			provider, err := llm.NewProvider(llm.Config{Format: llm.FormatOpenAI, BaseURL: srv.URL, Model: "test", APIKey: "fixture", HTTPClient: srv.Client()})
			if err != nil {
				t.Fatal(err)
			}
			in := QueryInput{Messages: []llm.Message{llm.UserText("go")}, Tools: tool.NewRegistry(handler), MaxTurns: 1, Provider: provider}
			term := drainWithCtx(t, t.Context(), in, QueryDeps{})
			if tc.raw && tc.finished {
				if string(got) != `{"content":[],}` || term.Reason != ReasonMaxTurns {
					t.Fatalf("raw input=%q reason=%v", got, term.Reason)
				}
			} else if got != nil || term.Reason != ReasonModelError {
				t.Fatalf("unexpected input=%q reason=%v", got, term.Reason)
			}
		})
	}
}
