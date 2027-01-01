"use client";

import { useState } from "react";

import { RefreshCwIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { useI18n } from "@/i18n";
import type { RequestTimeouts } from "@/lib/types";

const labels = {
  headers: "app.timeoutHeaders",
  idle: "app.timeoutIdle",
  cancelled: "app.timeoutCancel",
  deadline: "app.timeoutDeadline",
} as const;

export function RequestDiagnostics({
  timeouts,
  onRefresh,
}: {
  timeouts: RequestTimeouts | undefined;
  onRefresh: () => Promise<void>;
}) {
  const { t, fmt } = useI18n();
  const [busy, setBusy] = useState(false);
  const limit = (seconds: number) =>
    seconds === 0 ? t("common.disabled") : fmt.number(seconds, { style: "unit", unit: "second" });
  const reload = async () => {
    setBusy(true);
    try {
      await onRefresh();
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className="space-y-3 rounded-lg border p-3 text-sm" data-timeout-diagnostics="">
      <div className="flex items-center justify-between gap-2">
        <h3 className="font-semibold">{t("app.requestTiming")}</h3>
        <Button type="button" variant="ghost" size="sm" onClick={() => void reload()} disabled={busy}>
          <RefreshCwIcon className={busy ? "animate-spin" : ""} />
          {t("common.refresh")}
        </Button>
      </div>
      {timeouts ? (
        <>
          <dl className="grid grid-cols-[1fr_auto] gap-x-2 gap-y-1 tabular-nums">
            <dt className="text-muted-foreground">{t("app.waitHeaders")}</dt>
            <dd className="text-end">{limit(timeouts.header_seconds)}</dd>
            <dt className="text-muted-foreground">{t("app.idleLimit")}</dt>
            <dd className="text-end">{limit(timeouts.idle_seconds)}</dd>
          </dl>
          <p className="text-muted-foreground text-xs leading-relaxed">{t("app.timeHistory")}</p>
          {timeouts.recent.length === 0 ? (
            <p className="text-xs">{t("app.noTimeouts")}</p>
          ) : (
            <ol className="max-h-64 divide-y overflow-y-auto text-xs">
              {timeouts.recent.map((item) => (
                <li key={item.at + "-" + item.profile_id} className="space-y-1 py-2">
                  <div className="flex flex-wrap justify-between gap-1">
                    <span className="font-medium">{t(labels[item.reason])}</span>
                    <span className="tabular-nums">
                      {fmt.number(item.elapsed_ms, { style: "unit", unit: "millisecond" })}
                    </span>
                  </div>
                  <div className="flex flex-wrap gap-x-2 gap-y-1 text-muted-foreground">
                    <time dateTime={item.at}>{fmt.dateTime(item.at)}</time>
                    <span>
                      {item.profile_id === "0" ? t("common.default") : t("app.timingProfile", { id: item.profile_id })}
                    </span>
                    <span>{item.backup_attempted ? t("app.backupTried") : t("app.noBackupTried")}</span>
                  </div>
                </li>
              ))}
            </ol>
          )}
        </>
      ) : (
        <p role="alert" className="text-destructive text-sm">
          {t("app.poolRefreshFailed")}
        </p>
      )}
    </section>
  );
}
