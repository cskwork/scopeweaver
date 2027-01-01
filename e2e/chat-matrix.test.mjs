import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { checkCases, expectedCases, groupLocales, verifyGroups } from "./chat-matrix.mjs";

test("parallel chat runs preserve the entire unsplit inventory", () => {
  assert.deepEqual(groupLocales("a"), ["en", "ko", "es"]);
  assert.deepEqual(groupLocales("b"), ["zh-Hans", "zh-Hant", "ja"]);
  assert.throws(() => groupLocales("unknown"));
  assert.throws(() => expectedCases("b", "draft"));
  assert.equal(expectedCases("a", "draft").length, 12);
  assert.equal(expectedCases(null, "standard").length, 122);
  const combined = ["a", "b"].flatMap((group) => expectedCases(group, "standard"));
  checkCases(null, "standard", combined);
  assert.equal(new Set(combined).size, 122);
});

test("aggregate check rejects missing jobs, misplaced groups and repeated scenarios", async (t) => {
  const dir = await mkdtemp(join(tmpdir(), "chat-inventory-"));
  t.after(() => rm(dir, { recursive: true, force: true }));
  async function save(group, suite, cases = expectedCases(group, suite)) {
    const path = join(dir, "chat-browser-results-" + group);
    await mkdir(path, { recursive: true });
    await writeFile(join(path, "passed-" + suite + ".json"), JSON.stringify(cases));
  }
  await save("a", "draft");
  await save("a", "standard");
  await assert.rejects(verifyGroups(dir), /ENOENT/);
  await save("b", "standard", expectedCases("a", "standard"));
  await assert.rejects(verifyGroups(dir), /Incomplete/);
  const cases = expectedCases("b", "standard");
  cases[0] = cases[1];
  await save("b", "standard", cases);
  await assert.rejects(verifyGroups(dir), /duplicate/);
  await save("b", "standard");
  await verifyGroups(dir);
});
