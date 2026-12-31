"use client";

import * as React from "react";

import Link from "next/link";

import { CheckIcon, XIcon } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { useI18n } from "@/i18n";
import type { MessageKey } from "@/i18n/catalog";
import { api } from "@/lib/api";
import { getLocalStorageValue, setLocalStorageValue } from "@/lib/local-storage.client";
import { nextSetupStep, type SetupStep, type SetupStepId, setupIsComplete, setupSteps } from "@/lib/setup-guide";
import { cn } from "@/lib/utils";

const HIDDEN_KEY = "scopeweaver_setup_guide_hidden";

const STEP_COPY: Record<SetupStepId, { title: MessageKey; help: MessageKey; action: MessageKey; href: string }> = {
  model: {
    title: "app.setupModelTitle",
    help: "app.setupModelHelp",
    action: "app.setupModelAction",
    href: "/system/llm",
  },
  scope: {
    title: "app.setupScopeTitle",
    help: "app.setupScopeHelp",
    action: "app.setupScopeAction",
    href: "/function/assets",
  },
  task: {
    title: "app.setupTaskTitle",
    help: "app.setupTaskHelp",
    action: "interface.m1028",
    href: "/function/tasks?new=1",
  },
};

/** Shown until a model is connected and a task exists, or until the operator hides it. */
export function SetupGuide() {
  "use no memo";
  const { t } = useI18n();
  // null until the real state is known, so a configured console never flashes the guide.
  const [steps, setSteps] = React.useState<SetupStep[] | null>(null);
  const [hidden, setHidden] = React.useState(false);

  React.useEffect(() => {
    if (getLocalStorageValue(HIDDEN_KEY) === "1") {
      setHidden(true);
      return;
    }
    let alive = true;
    const load = () => {
      Promise.all([api.stats(), api.companies(), api.tasks()])
        .then(([stats, companies, tasks]) => {
          if (!alive) return;
          setSteps(
            setupSteps({
              modelConnected: stats.llm_configured,
              scopedCompanies: companies.filter((company) => company.scope?.length).length,
              tasks: tasks.tasks.length,
            }),
          );
        })
        .catch(() => {
          // The dashboard reports connection problems; the guide keeps its last known state.
        });
    };
    load();
    window.addEventListener("focus", load);
    return () => {
      alive = false;
      window.removeEventListener("focus", load);
    };
  }, []);

  if (hidden || !steps || setupIsComplete(steps)) return null;
  const next = nextSetupStep(steps);

  return (
    <Card role="region" aria-labelledby="setup-guide-title" className="gap-0 py-0">
      <div className="flex items-start justify-between gap-4 p-5">
        <div className="flex max-w-2xl flex-col gap-1">
          <h2 id="setup-guide-title" className="font-semibold text-base">
            {t("app.setupGuideTitle")}
          </h2>
          <p className="text-muted-foreground text-sm">{t("app.setupGuideHelp")}</p>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <span className="hidden text-muted-foreground text-xs tabular-nums sm:inline">
            {t("app.setupGuideProgress", { done: steps.filter((step) => step.done).length, total: steps.length })}
          </span>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={t("app.setupGuideHide")}
            title={t("app.setupGuideHide")}
            onClick={() => {
              setLocalStorageValue(HIDDEN_KEY, "1");
              setHidden(true);
            }}
          >
            <XIcon />
          </Button>
        </div>
      </div>
      <ol className="border-t">
        {steps.map((step, index) => {
          const copy = STEP_COPY[step.id];
          return (
            <li
              key={step.id}
              className="flex flex-wrap items-start gap-x-4 gap-y-3 border-b p-5 last:border-b-0 sm:items-center"
            >
              <span
                aria-hidden="true"
                className={cn(
                  "flex size-7 shrink-0 items-center justify-center rounded-full border font-medium text-xs tabular-nums",
                  step.done && "border-transparent bg-emerald-600 text-white",
                  step.id === next && "border-transparent bg-primary text-primary-foreground",
                )}
              >
                {step.done ? <CheckIcon className="size-4" /> : index + 1}
              </span>
              <div className="min-w-0 flex-1">
                <h3 className="flex flex-wrap items-center gap-2 font-medium text-sm">
                  {t(copy.title)}
                  {step.optional && !step.done ? <Badge variant="outline">{t("app.setupOptional")}</Badge> : null}
                </h3>
                <p className="mt-0.5 max-w-prose text-muted-foreground text-sm">{t(copy.help)}</p>
              </div>
              <div className="basis-full pl-11 sm:basis-auto sm:pl-0">
                {step.done ? (
                  <span className="font-medium text-emerald-700 text-sm dark:text-emerald-400">
                    {t("app.setupDone")}
                  </span>
                ) : (
                  <Button asChild size="sm" variant={step.id === next ? "default" : "outline"}>
                    <Link href={copy.href}>{t(copy.action)}</Link>
                  </Button>
                )}
              </div>
            </li>
          );
        })}
      </ol>
    </Card>
  );
}
