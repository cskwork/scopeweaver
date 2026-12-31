import assert from "node:assert/strict";
import test from "node:test";

import { taskSubtitle, taskTitle } from "./task-title.ts";

test("a task is titled by name, then description, then ID", () => {
  assert.equal(taskTitle({ id: "7", name: " Lab ", description: "Check login" }), "Lab");
  assert.equal(taskTitle({ id: "7", name: " ", description: "\n  Check login\nMore" }), "Check login");
  assert.equal(taskTitle({ id: "7", description: "" }), "7");
});

test("the description is not repeated under a title that already shows it", () => {
  assert.equal(taskSubtitle({ id: "7", description: " Check login " }), "");
  assert.equal(taskSubtitle({ id: "7", description: "Check login\nMore" }), "Check login More");
  assert.equal(taskSubtitle({ id: "7", name: "Lab", description: "Check login" }), "Check login");
});
