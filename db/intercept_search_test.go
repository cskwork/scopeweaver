package db

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
)

func TestInterceptApprovalSearchAndRange(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	scope := "approval-search-" + t.Name()
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM intercept_pending WHERE task_id=$1`, scope) })
	rule, err := d.CreateInterceptRule("Needle rule", "tool_name", "string", "Bash", "deny", "fixture", 1, true, false, 0, "deny")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM intercept_rules WHERE id=$1`, rule.ID) })

	start := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	var ids []int64
	for i, record := range []struct {
		ruleID              int64
		tool, input, reason string
	}{
		{0, "Bash", `{"command":"echo \"a_b\" > C:\\tmp"}`, "quoted"},
		{0, "WebFetch", `{"url":"http://lab.internal/?q=100%&x=<y>"}`, "outside the declared scope"},
		{rule.ID, "Bash", `{"command":"echo axb 한국어","options":{"cwd":["/srv/lab"],"depth":3133701}}`, "matched"},
	} {
		id, err := d.CreateDecidedIntercept(record.ruleID, 0, scope, "Worker", record.tool, []byte(record.input), "denied", record.reason)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.Exec(`UPDATE intercept_pending SET created_at=$2 WHERE id=$1`, id, start.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	for _, tc := range []struct {
		name   string
		filter InterceptApprovalFilter
		want   []int64
	}{
		{"tool name ignores case", InterceptApprovalFilter{Query: "webfetch"}, ids[1:2]},
		{"reason", InterceptApprovalFilter{Query: "declared scope"}, ids[1:2]},
		{"rule name", InterceptApprovalFilter{Query: "needle"}, ids[2:]},
		{"quotes and backslashes as typed", InterceptApprovalFilter{Query: `"a_b" > C:\tmp`}, ids[:1]},
		{"wildcards are literal", InterceptApprovalFilter{Query: "a_b"}, ids[:1]},
		{"percent and markup are literal", InterceptApprovalFilter{Query: "100%&x=<y>"}, ids[1:2]},
		{"non-ASCII", InterceptApprovalFilter{Query: "한국어"}, ids[2:]},
		{"parameter names are not content", InterceptApprovalFilter{Query: "command"}, nil},
		{"nested parameter value", InterceptApprovalFilter{Query: "/srv/lab"}, ids[2:]},
		{"numeric parameter value", InterceptApprovalFilter{Query: "3133701"}, ids[2:]},
		{"record number", InterceptApprovalFilter{Query: fmt.Sprintf("#%d", ids[1])}, ids[1:2]},
		{"blank matches all", InterceptApprovalFilter{Query: "  "}, ids},
		{"SQL stays a value", InterceptApprovalFilter{Query: "' OR 1=1 --"}, nil},
		{"from is inclusive", InterceptApprovalFilter{From: start.Add(time.Hour)}, ids[1:]},
		{"to is exclusive", InterceptApprovalFilter{To: start.Add(time.Hour)}, ids[:1]},
		{"combined", InterceptApprovalFilter{Status: "denied", Query: "echo", From: start.Add(time.Minute), To: start.Add(24 * time.Hour)}, ids[2:]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := slices.Clone(tc.want)
			slices.Reverse(want) // newest first
			rows, total, err := d.ListTaskInterceptsPage(scope, 1, 100, tc.filter)
			if err != nil {
				t.Fatal(err)
			}
			var listed, exported []int64
			for _, row := range rows {
				listed = append(listed, row.ID)
			}
			if err := d.EachInterceptDetail(context.Background(), scope, tc.filter, func(r *InterceptDetail) error {
				exported = append(exported, r.ID)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if total != len(want) || !slices.Equal(listed, want) || !slices.Equal(exported, want) {
				t.Fatalf("total=%d listed=%v exported=%v want=%v", total, listed, exported, want)
			}
		})
	}
	stop := errors.New("stop")
	visits := 0
	if err := d.EachInterceptDetail(context.Background(), scope, InterceptApprovalFilter{}, func(*InterceptDetail) error {
		visits++
		return stop
	}); !errors.Is(err, stop) || visits != 1 {
		t.Fatalf("visitor error: %v after %d visits", err, visits)
	}
}
