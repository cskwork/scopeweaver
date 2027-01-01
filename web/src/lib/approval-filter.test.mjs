import assert from "node:assert/strict";
import test from "node:test";

import {
  approvalFilterIsActive,
  approvalFilterParams,
  approvalRangeIsInvalid,
  approvalSummary,
  toolInputSummary,
} from "./approval-filter.ts";

process.env.TZ = "America/New_York";

test("approval filters send only what the operator set", () => {
  assert.equal(approvalFilterParams({}).toString(), "");
  assert.equal(approvalFilterParams({ query: "   " }).toString(), "");
  assert.equal(approvalFilterIsActive({ query: "   " }), false);
  assert.equal(
    approvalFilterParams({ status: "denied", decision_source: "rule", query: " rm -rf & %_ " }).toString(),
    "status=denied&decision_source=rule&q=rm+-rf+%26+%25_",
  );
  assert.equal(approvalFilterIsActive({ to_day: "2026-03-08" }), true);
});

test("a day range covers whole local days, including one with a clock change", () => {
  const params = approvalFilterParams({ from_day: "2026-03-08", to_day: "2026-03-08" });
  assert.equal(params.get("from"), "2026-03-08T05:00:00.000Z");
  assert.equal(params.get("to"), "2026-03-09T04:00:00.000Z"); // 23 hours
  assert.equal(approvalFilterParams({ to_day: "2026-12-31" }).get("to"), "2027-01-01T05:00:00.000Z");
  assert.equal(approvalFilterParams({ from_day: "20260" }).has("from"), false);
});

test("a reversed range is reported; open and single-day ranges are valid", () => {
  assert.equal(approvalRangeIsInvalid({ from_day: "2026-02-02", to_day: "2026-02-01" }), true);
  assert.equal(approvalRangeIsInvalid({ from_day: "2026-02-02", to_day: "2026-02-02" }), false);
  assert.equal(approvalRangeIsInvalid({ from_day: "2026-02-02" }), false);
});

test("shareable approval summaries retain only IDs, dates and decision codes", () => {
  const result = approvalSummary({
    id: 12, created_at: "2026-01-01T10:00:00Z", status: "allowed",
    decided_by: "human", decision_source: "private-source", rule_name: "private-rule",
    tool_input: { key: "private-input" }, audit: { output: "private-output" },
  });
  assert.deepEqual(result, { id: 12, created_at: "2026-01-01T10:00:00Z", decided_at: null,
    status: "allowed", decided_by: "human", decision_source: "unknown" });
  assert.equal(approvalSummary({ status: "private-status" }).status, "unknown");
});

test("a tool call is summarised by its main value, with all parameters as the fallback", () => {
  assert.equal(toolInputSummary({ timeout: 5, command: "nmap -sV lab" }), "nmap -sV lab");
  assert.equal(toolInputSummary({ command: " ", content: "x" }), '{"command":" ","content":"x"}');
  assert.equal(toolInputSummary({ command: 7 }), '{"command":7}');
  assert.equal(toolInputSummary(null), "{}");
});
