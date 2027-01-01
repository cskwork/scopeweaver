"use client";

import { DownloadIcon } from "lucide-react";

import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { useI18n } from "@/i18n";
import { getIntlLocale } from "@/i18n/runtime";
import { saveBlob } from "@/lib/download";
import type { taskSummary } from "@/lib/task-summary";

const reasons = {
  not_recorded: "app.decidedUnknown",
  time_limit: "app.stopLimit",
  failure: "app.stopFailed",
  paused: "app.pausedSummary",
} as const;

export function TaskStatusSummary({ summary }: { summary: ReturnType<typeof taskSummary> }) {
  const { t } = useI18n();
  const { status, stop_reason: reason, coverage } = summary;
  const number = new Intl.NumberFormat(getIntlLocale());
  const fraction =
    coverage.state === "unknown"
      ? t("interface.m1377")
      : t(coverage.state === "complete" ? "app.completeFraction" : "app.incompleteFraction", {
          count: number.format(coverage.reviewed),
          total: number.format(coverage.total),
        });
  const download = () =>
    saveBlob(
      new Blob([JSON.stringify(summary, null, 2) + "\n"], { type: "application/json" }),
      `task-${summary.task_id}-status.json`,
    );

  return (
    <div
      className="flex flex-wrap items-center gap-x-6 gap-y-3 border-t pt-3 text-sm sm:col-span-2"
      data-task-summary=""
    >
      <StatusBadge domain="task" value={status} dot />
      {reason && (
        <dl>
          <dt className="text-muted-foreground text-xs">{t("app.stopReason")}</dt>
          <dd>{t(reasons[reason])}</dd>
        </dl>
      )}
      <dl>
        <dt className="text-muted-foreground text-xs">{t("app.coverageLabel")}</dt>
        <dd className="font-medium tabular-nums" data-coverage-state={coverage.state}>
          {fraction}
        </dd>
      </dl>
      <Button type="button" variant="outline" size="sm" className="sm:ms-auto" onClick={download}>
        <DownloadIcon aria-hidden="true" />
        {t("app.summaryDownload")}
      </Button>
    </div>
  );
}
