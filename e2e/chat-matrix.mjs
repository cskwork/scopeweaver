import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { LOCALES } from "../web/src/i18n/config.ts";

// Keep the two extra zh-Hans cases apart from the English-only draft suite.
export function groupLocales(group) {
  if (!group) return LOCALES;
  assert.ok(group === "a" || group === "b", "Unknown CHAT_E2E_GROUP");
  return LOCALES.filter((locale) => ["en", "ko", "es"].includes(locale) === (group === "a"));
}

const draft = [
  "[en/1440/standalone] selected conversation blocks fallback input during list loading",
  "[en/390/standalone] selected conversation blocks fallback input during list loading",
  "[en/1440/standalone] selected conversation blocks fallback input during list retry",
  ...["new chat", "invalid selection", "missing selection", "missing approval source"].map(
    (name) => `[en/1440/standalone] ${name} preserves its initial composer policy`,
  ),
  "[en/1440/task] segment zero retains draft and attachment after creating another session",
  ...["queue", "steer"].flatMap((mode) =>
    ["success", "failure"].map((outcome) => `[en/1440/standalone] pending ${mode} ${outcome} protects composer and payload`),
  ),
];

const standard = [
  "queue edits, order, pause and request identity",
  "retry, edit, branches and archived attempts",
  "context visibility, capacity switch and manual compaction",
  "running tool steering and shared execution gate",
  "document paste retains files and editable text",
];

export function expectedCases(group, suite) {
  const locales = groupLocales(group);
  if (suite === "draft") {
    assert.ok(locales.includes("en"), "Only the English group runs draft checks");
    return [...draft];
  }
  assert.equal(suite, "standard");
  const names = [];
  for (const locale of locales) {
    for (const width of [1440, 390]) {
      for (const surface of ["standalone", "task"]) {
        for (const name of standard) names.push(`[${locale}/${width}/${surface}] ${name}`);
      }
    }
  }
  if (locales.includes("zh-Hans")) {
    names.push("[zh-Hans/1440/task] context panel survives initial controls hydration");
    names.push("[zh-Hans/1440/task] requested binding resets mounted inspector and rejects late context");
  }
  return names;
}

export function checkCases(group, suite, passed) {
  assert.deepEqual([...passed].sort(), expectedCases(group, suite).sort(), `Incomplete or duplicate cases in ${group} ${suite}`);
}

export async function verifyGroups(root) {
  const combined = [];
  for (const [group, suite] of [["a", "draft"], ["a", "standard"], ["b", "standard"]]) {
    const path = join(root, "chat-browser-results-" + group, "passed-" + suite + ".json");
    const cases = JSON.parse(await readFile(path, "utf8"));
    checkCases(group, suite, cases);
    combined.push(...cases);
    console.log(`${group} ${suite}: ${cases.length} passed`);
  }
  assert.equal(new Set(combined).size, combined.length, "Chat groups overlap");
  assert.deepEqual(combined.sort(), [...expectedCases(null, "draft"), ...expectedCases(null, "standard")].sort());
  console.log(`Verified ${combined.length} distinct chat scenarios`);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) await verifyGroups(process.argv[2]);
