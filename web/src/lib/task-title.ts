import type { Task } from "./types";

type TitleSource = Pick<Task, "id" | "name" | "description">;

/** What to call a task in a list: its name, else how it was described, else its ID. */
export function taskTitle(task: TitleSource): string {
  const firstLine = task.description?.split("\n").find((line) => line.trim());
  return task.name?.trim() || firstLine?.trim() || task.id;
}

/** The description, when it adds something the title does not already say. */
export function taskSubtitle(task: TitleSource): string {
  const description = task.description?.replace(/\s+/g, " ").trim() ?? "";
  return description === taskTitle(task) ? "" : description;
}
