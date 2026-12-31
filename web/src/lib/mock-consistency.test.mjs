import assert from "node:assert/strict";
import fs from "node:fs";
import { registerHooks } from "node:module";
import test from "node:test";

// Resolve the same aliases as Next.js while loading the real TypeScript mock client.
const hooks = registerHooks({
  resolve(specifier, context, nextResolve) {
    const url = specifier.startsWith("@/")
      ? new URL(`../${specifier.slice(2)}`, import.meta.url)
      : specifier.startsWith(".") ? new URL(specifier, context.parentURL) : null;
    if (url && !/\.[a-z]+$/i.test(url.pathname)) {
      for (const suffix of [".ts", "/index.ts"]) {
        const candidate = new URL(url.href + suffix);
        if (fs.existsSync(candidate)) return nextResolve(candidate.href, context);
      }
    }
    return nextResolve(specifier, context);
  },
});
const { mockHandle } = await import("./mock/handler.ts");
hooks.deregister();


// The demo is what people judge the audit trail by, and the site's screenshots show it.
const tasks = await mockHandle("GET", "/tasks");
const findings = await mockHandle("GET", "/exploration/findings");
const { items: approvals } = await mockHandle("GET", "/intercept/history");
const rows = Array.isArray(tasks) ? tasks : (tasks.tasks ?? tasks.items);
const list = Array.isArray(findings) ? findings : (findings.findings ?? findings.items);

test("demo task counts add up to the findings page", () => {
  const sum = { critical: 0, high: 0, medium: 0, low: 0 };
  for (const task of rows) for (const key of Object.keys(sum)) sum[key] += task.findings?.[key] ?? 0;
  const expected = { critical: 0, high: 0, medium: 0, low: 0 };
  for (const finding of list) expected[finding.severity]++;
  assert.ok(list.length > 0);
  assert.deepEqual(sum, expected);
});

test("nothing in the demo happened before its task was created", () => {
  for (const task of rows) assert.equal(task.created_unix, Date.parse(task.created_at) / 1000, task.id);
  const created = new Map(rows.map((task) => [task.id, task.created_unix * 1000]));
  for (const finding of list) assert.ok(Date.parse(finding.ts) >= created.get(finding.task_id), finding.id);
  for (const row of approvals) {
    assert.ok(Date.parse(row.created_at) >= created.get(row.task_id), `approval ${row.id}`);
    if (row.decided_at) assert.ok(Date.parse(row.decided_at) >= Date.parse(row.created_at), `approval ${row.id}`);
  }
});

test("each demo approval names a decider that fits its rule", async () => {
  const { rules } = await mockHandle("GET", "/intercept/rules");
  for (const row of approvals) {
    const rule = rules.find((candidate) => candidate.id === row.rule_id);
    if (row.status === "pending") assert.equal(row.decided_by, "");
    else assert.equal(row.decided_by, rule ? (rule.action === "ask" ? "human" : "rule") : "model", `approval ${row.id}`);
    if (rule) {
      const pattern = new RegExp(rule.pattern.replace("(?i)", ""), "i");
      assert.match(JSON.stringify(row.tool_input), pattern, `approval ${row.id}`);
      assert.equal(row.rule_name, rule.name);
    }
  }
});

test("chat controls in the demo describe an idle session", async () => {
  for (const path of ["/tasks/t-acme-web/chat/controls?seg=0", "/conversations/1/controls"]) {
    const state = await mockHandle("GET", path);
    assert.deepEqual(state.inputs, [], path);
    assert.equal(state.active, null, path);
  }
});
