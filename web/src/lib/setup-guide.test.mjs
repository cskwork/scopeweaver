import assert from "node:assert/strict";
import test from "node:test";

import { nextSetupStep, setupIsComplete, setupSteps } from "./setup-guide.ts";

const facts = { modelConnected: false, scopedCompanies: 0, tasks: 0 };

test("a new installation starts with the model", () => {
  const steps = setupSteps(facts);
  assert.deepEqual(steps.map((step) => step.id), ["model", "scope", "task"]);
  assert.equal(setupIsComplete(steps), false);
  assert.equal(nextSetupStep(steps), "model");
});

test("the optional scope step does not block completion or hide the next required step", () => {
  assert.equal(nextSetupStep(setupSteps({ ...facts, modelConnected: true })), "task");
  assert.equal(setupIsComplete(setupSteps({ ...facts, modelConnected: true, tasks: 1 })), true);
});

test("a task without a model is not a finished setup", () => {
  const steps = setupSteps({ ...facts, scopedCompanies: 1, tasks: 3 });
  assert.equal(setupIsComplete(steps), false);
  assert.equal(nextSetupStep(steps), "model");
});

test("nothing is next once every step is done", () => {
  assert.equal(nextSetupStep(setupSteps({ modelConnected: true, scopedCompanies: 1, tasks: 1 })), null);
});
