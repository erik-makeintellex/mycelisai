"use client";

import React from "react";
import Link from "next/link";
import { FolderOpen } from "lucide-react";
import { useCortexStore } from "@/store/useCortexStore";
import {
  MANIFESTATION_ASPECT_REGISTRY,
  resolveVisibleManifestationAspects,
} from "./manifestation/registry";
import type {
  ManifestationAspectDescriptor,
  ManifestationSnapshot,
} from "./manifestation/types";

export function SomaManifestationPanel({
  snapshot,
  organizationName,
  aspects = MANIFESTATION_ASPECT_REGISTRY,
}: {
  snapshot: ManifestationSnapshot;
  organizationName?: string | null;
  aspects?: readonly ManifestationAspectDescriptor[];
}) {
  const advancedMode = useCortexStore((s) => s.advancedMode);
  const visibleAspects = resolveVisibleManifestationAspects(snapshot, aspects);

  const jumpToAspect = (aspectId: string) => {
    const target = document.getElementById(`manifestation-aspect-${aspectId}`);
    target?.scrollIntoView({ behavior: "smooth", block: "nearest" });
  };

  return (
    <aside
      data-testid="soma-manifestation-panel"
      aria-label="Governed manifestation workspace"
      className="flex h-full min-h-0 flex-col gap-3 overflow-y-auto rounded-2xl border border-cortex-border bg-cortex-bg/80 p-4"
    >
      <div className="flex items-center justify-between gap-2 border-b border-cortex-border/70 pb-2.5">
        <div>
          <p className="text-[10px] font-mono uppercase tracking-[0.2em] text-cortex-primary">
            Governed Manifestation
          </p>
          <p className="mt-0.5 text-xs text-cortex-text-muted">
            {organizationName
              ? `Active structure and outputs for ${organizationName}`
              : "Active decisions, expertise, progress, and outputs"}
          </p>
        </div>
        <Link
          href="/resources"
          className="inline-flex items-center gap-1 rounded-lg border border-cortex-border bg-cortex-surface px-2.5 py-1 text-[11px] font-medium text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-primary"
        >
          <FolderOpen className="h-3 w-3" />
          Files
        </Link>
      </div>

      {visibleAspects.length >= 3 ? (
        <nav
          aria-label="Manifested aspects"
          data-testid="manifestation-aspect-nav"
          className="flex flex-wrap gap-1.5"
        >
          {visibleAspects.map((aspect) => (
            <button
              key={aspect.id}
              type="button"
              onClick={() => jumpToAspect(aspect.id)}
              className="inline-flex items-center gap-1 rounded-full border border-cortex-border bg-cortex-surface px-2.5 py-0.5 text-[11px] font-medium text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-text-main"
            >
              <span>{aspect.shortLabel}</span>
              <span className="font-mono text-[10px] text-cortex-primary">
                {aspect.getCount(snapshot)}
              </span>
            </button>
          ))}
        </nav>
      ) : null}

      {visibleAspects.map((aspect) => (
        <React.Fragment key={aspect.id}>
          {aspect.render({ snapshot, advancedMode })}
        </React.Fragment>
      ))}
    </aside>
  );
}
