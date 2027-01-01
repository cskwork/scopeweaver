"use client";

import { useEffect, useState } from "react";

import { EyeIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { useI18n } from "@/i18n";
import { api } from "@/lib/api";
import type { RestorePreview, TaskArchive } from "@/lib/types";

export function RestorePreviewDialog({ archive }: { archive: TaskArchive }) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          aria-label={t("app.previewRestore")}
          title={t("app.previewRestore")}
        >
          <EyeIcon aria-hidden="true" />
        </Button>
      </DialogTrigger>
      <DialogContent className="max-h-[85dvh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{t("app.previewRestore")}</DialogTitle>
          <DialogDescription>{t("app.previewHelp", { id: archive.task_id })}</DialogDescription>
        </DialogHeader>
        {open && <Preview key={archive.id} id={archive.id} />}
      </DialogContent>
    </Dialog>
  );
}

function Preview({ id }: { id: number }) {
  const { t, fmt } = useI18n();
  const [data, setData] = useState<RestorePreview | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    if (failed) return;
    const request = new AbortController();
    api
      .previewRestore(id, request.signal)
      .then((result) => {
        if (!request.signal.aborted) setData(result);
      })
      .catch(() => {
        if (!request.signal.aborted) setFailed(true);
      });
    return () => request.abort();
  }, [id, failed]);

  if (failed)
    return (
      <div role="alert" className="space-y-2 text-sm">
        <p>{t("app.previewUnavailable")}</p>
        <Button size="sm" variant="outline" onClick={() => setFailed(false)}>
          {t("common.retry")}
        </Button>
      </div>
    );
  if (!data)
    return (
      <p role="status" className="text-muted-foreground text-sm">
        {t("common.loading")}
      </p>
    );
  return (
    <div className="min-w-0 space-y-4 text-sm" data-restore-preview="">
      {data.demo ? (
        <p className="text-muted-foreground">{t("app.previewDemo")}</p>
      ) : (
        <>
          <section className="space-y-1">
            <h3 className="font-semibold">{t("app.previewCollisions")}</h3>
            {data.conflicts.length === 0 ? (
              <p>{t("common.none")}</p>
            ) : (
              <>
                <p className="text-muted-foreground text-xs">{t("app.previewCollisionsHelp")}</p>
                <ul className="space-y-2">
                  {data.conflicts.map((item) => (
                    <li key={item.table} className="rounded-md border border-amber-500/50 p-2">
                      <div className="flex flex-wrap justify-between gap-2">
                        <code className="break-all">
                          {item.table}.{item.column}
                        </code>
                        <span>{t("app.previewConflictsCount", { count: fmt.number(item.count) })}</span>
                      </div>
                      <div className="break-all text-muted-foreground text-xs">{item.examples.join(", ")}</div>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </section>
          <section className="space-y-2">
            <h3 className="font-semibold">{t("app.previewLocks")}</h3>
            <div className="flex flex-wrap gap-1">
              {data.write_tables.map((table) => (
                <code key={table} className="rounded bg-muted px-1.5 py-0.5 text-xs">
                  {table}
                </code>
              ))}
            </div>
          </section>
        </>
      )}
      <section className="space-y-1">
        <h3 className="font-semibold">{t("app.previewRecords")}</h3>
        <dl className="divide-y">
          {Object.entries(data.counts).map(([table, count]) => (
            <div className="flex justify-between gap-2 py-1" key={table}>
              <dt className="break-all font-mono text-xs">{table}</dt>
              <dd className="tabular-nums">{fmt.number(count)}</dd>
            </div>
          ))}
        </dl>
      </section>
    </div>
  );
}
