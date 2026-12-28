"use client";

import type React from "react";
import { useState } from "react";
import { ChevronDown, ChevronRight } from "lucide-react";

export function ManifestationAspectFrame({
  id,
  testId,
  icon,
  label,
  count,
  headerAction,
  children,
}: {
  id: string;
  testId: string;
  icon: React.ReactNode;
  label: string;
  count: number;
  headerAction?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    <section
      id={`manifestation-aspect-${id}`}
      data-testid={testId}
      className="space-y-2 scroll-mt-3"
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-1.5">
          {icon}
          <h2 className="text-[11px] font-mono uppercase tracking-[0.16em] text-cortex-text-muted">
            {label}
          </h2>
          <span className="rounded-full bg-cortex-surface px-1.5 py-0.5 font-mono text-[10px] text-cortex-text-muted">
            {count}
          </span>
        </div>
        {headerAction ?? null}
      </div>
      {children}
    </section>
  );
}

export function ManifestationProofDrawer({
  testId,
  advancedMode,
  children,
}: {
  testId: string;
  advancedMode: boolean;
  children: React.ReactNode;
}) {
  const [open, setOpen] = useState(false);
  const expanded = advancedMode || open;

  return (
    <div className="mt-2 border-t border-cortex-border/60 pt-2">
      {!advancedMode ? (
        <button
          type="button"
          data-testid={`${testId}-toggle`}
          aria-expanded={open}
          onClick={() => setOpen((prev) => !prev)}
          className="inline-flex items-center gap-1 text-[11px] font-medium text-cortex-text-muted transition-colors hover:text-cortex-primary"
        >
          {open ? <ChevronDown className="h-3 w-3" /> : <ChevronRight className="h-3 w-3" />}
          <span>{open ? "Hide Details" : "View Details"}</span>
        </button>
      ) : null}
      {expanded ? (
        <div
          data-testid={`${testId}-content`}
          className="mt-1.5 space-y-1 rounded-lg border border-cortex-border/70 bg-cortex-bg/90 p-2 font-mono text-[10px] text-cortex-text-muted"
        >
          {children}
        </div>
      ) : null}
    </div>
  );
}
