package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	"github.com/Autumn-27/norma/tool"
	"github.com/cskwork/scopeweaver/db"
	"github.com/cskwork/scopeweaver/guard"
	"github.com/cskwork/scopeweaver/intercept"
	"github.com/cskwork/scopeweaver/internal/dbtest"
)

// The README and the site tell auditors where a command goes that no rule
// matches: it runs, leaves no approval record, and a task's own call is listed
// under "Tool executions". With the model check on it does get a record.
// Change those texts together with this test.
func TestUnmatchedCommandRunsWithoutApprovalRecord(t *testing.T) {
	d, err := db.Open(dbtest.DSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	expID, err := d.CreateExploration("unmatched command probe", "probe")
	if err != nil {
		t.Fatal(err)
	}
	taskID := fmt.Sprint(expID)
	t.Cleanup(func() {
		_, _ = d.Exec(`DELETE FROM intercept_pending WHERE task_id=$1`, taskID)
		_, _ = d.Exec(`DELETE FROM explorations WHERE id=$1`, expID)
	})
	ic := intercept.New(d)
	priorTools, err := ic.GetEnabledTools()
	if err != nil {
		t.Fatal(err)
	}
	priorConfig := ic.GetJudgeConfig()
	t.Cleanup(func() { _ = ic.SetEnabledTools(priorTools); _ = ic.SetJudgeConfig(priorConfig) })
	const probeName, probeInput = "UnmatchedCommandProbe", `{"command":"echo unmatched"}`
	if err := ic.SetEnabledTools([]string{probeName}); err != nil {
		t.Fatal(err)
	}
	// A clean database has no stored model-check setting, so this is the default.
	if _, err := d.Exec(`DELETE FROM settings WHERE key='llm_judge_enabled'`); err != nil {
		t.Fatal(err)
	}
	if ic.GetJudgeConfig().Enabled {
		t.Fatal("the model check must be off by default")
	}
	ic.SetReviewer(func(context.Context, int64, string, intercept.ReviewInput) (intercept.Decision, error) {
		return intercept.Decision{Action: "allow", Message: "probe"}, nil
	})

	store := d.Exploration(expID)
	run := func(callID string) {
		t.Helper()
		turn, executions := 0, 0
		provider := captureUsageProvider{stream: func(_ context.Context, yield func(llm.StreamEvent, error) bool) {
			turn++
			events := []llm.StreamEvent{{Type: llm.SETextDelta, Text: "done"}, {Type: llm.SEMessageDelta, StopReason: "end_turn"}}
			if turn == 1 {
				events = []llm.StreamEvent{
					{Type: llm.SEToolUseStart, ToolID: callID, ToolName: probeName},
					{Type: llm.SEToolInputJSON, Text: probeInput}, {Type: llm.SEMessageDelta, StopReason: "tool_use"},
				}
			}
			for _, event := range events {
				if !yield(event, nil) {
					return
				}
			}
		}}
		probe := tool.Build(tool.Spec{Name: probeName, Schema: map[string]any{"type": "object"},
			Run: func(context.Context, json.RawMessage, *tool.ToolContext) (tool.Result, error) {
				executions++
				return tool.Text("probe output"), nil
			},
		})
		_, _, err := captureRun(intercept.WithTaskContext(t.Context(), taskID, "test-agent", nil), agentcore.Options{
			Provider: provider, Tools: []tool.CoreTool{probe}, Hooks: guard.NewWithInterceptor(ic).Hooks(),
			PermissionMode: permission.ModeBypass, WorkingDir: t.TempDir(), MaxTurns: 2,
		}, "run the probe", func(a db.Activity) {
			a.Worker = "test-agent"
			if _, err := store.AppendActivity(a); err != nil {
				t.Error(err)
			}
		})
		if err != nil || executions != 1 {
			t.Fatalf("executions=%d err=%v", executions, err)
		}
	}
	approvals := func() int {
		t.Helper()
		rows, err := d.ListTaskIntercepts(taskID)
		if err != nil {
			t.Fatal(err)
		}
		return len(rows)
	}

	run("model-check-off")
	if n := approvals(); n != 0 {
		t.Fatalf("an unmatched command left %d approval records, wanted none", n)
	}
	list, total, err := d.ListCommands(&expID, "", 0, 50)
	if err != nil || total != 1 {
		t.Fatalf("tool executions=%d err=%v", total, err)
	}
	got := list[0]
	if got.ExpID != expID || got.Worker != "test-agent" || got.Tool != probeName || got.Command != probeInput ||
		got.Output != "probe output" || got.IsError || got.CreatedAt.IsZero() {
		t.Fatalf("tool execution lost what the documentation promises: %+v", got)
	}

	config := ic.GetJudgeConfig()
	config.Enabled = true
	if err := ic.SetJudgeConfig(config); err != nil {
		t.Fatal(err)
	}
	run("model-check-on")
	if n := approvals(); n != 1 {
		t.Fatalf("the model check left %d approval records, wanted one", n)
	}
}
