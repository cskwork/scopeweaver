import type { InterceptApprovalFilter, InterceptApprovalRow } from "./types";

// A calendar day is entered in the operator's time zone, while records are stored
// as instants. Building the date from its parts keeps days with a clock change correct.
function dayStart(day: string, offset = 0): Date | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day);
  if (!match) return null;
  const [year, month, date] = match.slice(1).map(Number);
  const start = new Date(year, month - 1, date + offset);
  return Number.isNaN(start.getTime()) ? null : start;
}

/** Both days are inclusive on screen, so the last day ends when the next one starts. */
export function approvalFilterParams(filter: InterceptApprovalFilter): URLSearchParams {
  const params = new URLSearchParams();
  if (filter.status) params.set("status", filter.status);
  if (filter.decision_source) params.set("decision_source", filter.decision_source);
  const query = filter.query?.trim();
  if (query) params.set("q", query);
  const from = filter.from_day ? dayStart(filter.from_day) : null;
  if (from) params.set("from", from.toISOString());
  const to = filter.to_day ? dayStart(filter.to_day, 1) : null;
  if (to) params.set("to", to.toISOString());
  return params;
}

export function approvalRangeIsInvalid(filter: InterceptApprovalFilter): boolean {
  return Boolean(filter.from_day && filter.to_day && filter.from_day > filter.to_day);
}

export function approvalFilterIsActive(filter: InterceptApprovalFilter): boolean {
  return [filter.status, filter.decision_source, filter.query?.trim(), filter.from_day, filter.to_day].some(Boolean);
}

// Match the server's closed summary schema for the standalone demo.
export function approvalSummary(row: InterceptApprovalRow) {
  const code = (value: string | undefined, allowed: string[]) =>
    value !== undefined && allowed.includes(value) ? value : "unknown";
  return {
    id: row.id,
    created_at: row.created_at,
    decided_at: row.decided_at ?? null,
    status: code(row.status, ["pending", "allowed", "denied", "timeout"]),
    decision_source: code(row.decision_source, ["rule", "model"]),
    decided_by: code(row.decided_by, ["", "human", "model", "rule", "timeout", "cancelled"]),
  };
}

const PRIMARY_INPUTS = ["command", "cmd", "url", "query", "file_path", "path"];

/** The one value that tells a reviewer what the call does; otherwise all parameters. */
export function toolInputSummary(input: Record<string, unknown> | null | undefined): string {
  for (const key of PRIMARY_INPUTS) {
    const value = input?.[key];
    if (typeof value === "string" && value.trim()) return value;
  }
  return JSON.stringify(input ?? {});
}
