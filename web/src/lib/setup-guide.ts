export type SetupStepId = "model" | "scope" | "task";

export interface SetupFacts {
  modelConnected: boolean;
  /** Companies whose declared scope lists at least one target. */
  scopedCompanies: number;
  tasks: number;
}

export interface SetupStep {
  id: SetupStepId;
  done: boolean;
  optional: boolean;
}

/** The path from an empty installation to a running task, in the order it has to happen. */
export function setupSteps(facts: SetupFacts): SetupStep[] {
  return [
    { id: "model", done: facts.modelConnected, optional: false },
    { id: "scope", done: facts.scopedCompanies > 0, optional: true },
    { id: "task", done: facts.tasks > 0, optional: false },
  ];
}

/** Optional steps never keep the guide open. */
export function setupIsComplete(steps: SetupStep[]): boolean {
  return steps.every((step) => step.done || step.optional);
}

/** The step to emphasise: required work first, so an optional step cannot block it. */
export function nextSetupStep(steps: SetupStep[]): SetupStepId | null {
  return (steps.find((step) => !step.done && !step.optional) ?? steps.find((step) => !step.done))?.id ?? null;
}
