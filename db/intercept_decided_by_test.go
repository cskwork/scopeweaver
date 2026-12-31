package db

import (
	"context"
	"testing"
)

// An auditor must be able to tell a person's decision from an automatic one, and an
// older record that did not store it must say so instead of naming a person.
func TestInterceptDecidedBy(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	const task = "decided-by-test"
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM intercept_pending WHERE task_id=$1`, task) })
	input := []byte(`{"command":"true"}`)
	ask := func() int64 {
		id, err := d.CreateInterceptPending(0, 0, task, "work", "Bash", input, "[Model] confirm", &InterceptAudit{InitialAction: "ask"})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	resolve := func(status, action, by string) int64 {
		id := ask()
		if ok, err := d.ResolveIntercept(id, status, action, "", by); err != nil || !ok {
			t.Fatalf("resolve %s: %v %v", by, ok, err)
		}
		return id
	}
	decided := func(status, action, reason string) int64 {
		id, err := d.CreateDecidedIntercept(0, 0, task, "work", "Bash", input, status, reason, &InterceptAudit{InitialAction: action, EffectiveAction: action})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	legacy := func(status string) int64 {
		id := resolve(status, "deny", DecidedByHuman)
		if _, err := d.Exec(`UPDATE intercept_pending SET audit=audit-'decided_by' WHERE id=$1`, id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	noAudit, err := d.CreateDecidedIntercept(0, 0, task, "work", "Bash", input, "denied", "old")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64]string{
		ask(): "",
		resolve("allowed", "allow", DecidedByHuman):   "human",
		resolve("denied", "deny", DecidedByHuman):     "human",
		resolve("denied", "deny", DecidedByCancelled): "cancelled",
		resolve("timeout", "allow", DecidedByTimeout): "timeout",
		decided("denied", "deny", "[Model] no"):       "model",
		legacy("allowed"):                             "human",
		legacy("denied"):                              "unknown",
		noAudit:                                       "unknown",
	}
	rows, err := d.ListTaskIntercepts(task)
	if err != nil || len(rows) != len(want) {
		t.Fatalf("rows %d, want %d: %v", len(rows), len(want), err)
	}
	for _, row := range rows {
		if row.DecidedBy != want[row.ID] {
			t.Errorf("list #%d (%s): decided_by %q, want %q", row.ID, row.Status, row.DecidedBy, want[row.ID])
		}
	}
	if err := d.EachInterceptDetail(context.Background(), task, InterceptApprovalFilter{}, func(row *InterceptDetail) error {
		if row.DecidedBy != want[row.ID] {
			t.Errorf("detail #%d: decided_by %q, want %q", row.ID, row.DecidedBy, want[row.ID])
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
