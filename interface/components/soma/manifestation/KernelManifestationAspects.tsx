"use client";

import { GitBranch, PauseCircle, ShieldCheck } from "lucide-react";
import { ManifestationAspectFrame, ManifestationProofDrawer } from "./ManifestationAspectFrame";
import type { ManifestationAspectProps, ManifestationPauseReason } from "./types";

function pauseReasonLabel(reason: ManifestationPauseReason): string {
  switch (reason) {
    case "budget_ceiling":
      return "Limit reached";
    case "auth_required":
      return "Access required";
    case "restart":
      return "Ready to resume";
    default:
      return "Awaiting decision";
  }
}

export function PauseStateAspect({ snapshot, advancedMode }: ManifestationAspectProps) {
  const pauses = snapshot.pauses ?? [];
  return (
    <ManifestationAspectFrame
      id="pause_state"
      testId="manifestation-pause-section"
      icon={<PauseCircle className="h-3.5 w-3.5 text-cortex-warning" />}
      label="Paused & Ready to Resume"
      count={pauses.length}
    >
      <div className="space-y-2">
        {pauses.map((item) => (
          <div
            key={item.id}
            className="rounded-xl border border-cortex-warning/35 bg-cortex-surface p-3 text-xs"
          >
            <div className="flex items-center justify-between gap-2">
              <span className="font-semibold text-cortex-text-main">{item.headline}</span>
              <span className="rounded-full border border-cortex-warning/35 bg-cortex-warning/10 px-2 py-0.5 text-[11px] font-medium text-cortex-warning">
                {pauseReasonLabel(item.reason)}
              </span>
            </div>
            <p className="mt-1 text-[11px] text-cortex-text-muted">{item.nextStep}</p>

            {item.runId || item.stepIndex !== undefined || item.budgetSummary ? (
              <ManifestationProofDrawer
                testId={`pause-proof-${item.id}`}
                advancedMode={advancedMode}
              >
                {item.runId ? <p className="truncate">run_id: {item.runId}</p> : null}
                {item.stepIndex !== undefined ? <p>checkpoint_step: {item.stepIndex}</p> : null}
                {item.budgetSummary ? <p>ledger: {item.budgetSummary}</p> : null}
              </ManifestationProofDrawer>
            ) : null}
          </div>
        ))}
      </div>
    </ManifestationAspectFrame>
  );
}

export function SandboxDiffsAspect({ snapshot, advancedMode }: ManifestationAspectProps) {
  const diffs = snapshot.sandboxDiffs ?? [];
  return (
    <ManifestationAspectFrame
      id="sandbox_diffs"
      testId="manifestation-sandbox-section"
      icon={<GitBranch className="h-3.5 w-3.5 text-cortex-primary" />}
      label="Prepared Workspace Changes"
      count={diffs.length}
    >
      <div className="space-y-2">
        {diffs.map((item) => (
          <div
            key={item.id}
            className="rounded-xl border border-cortex-border bg-cortex-surface p-3 text-xs"
          >
            <div className="flex items-center justify-between gap-2">
              <span className="font-semibold text-cortex-text-main">{item.summary}</span>
              <span
                className={`inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium ${
                  item.collisionDetected
                    ? "border-cortex-warning/40 bg-cortex-warning/10 text-cortex-warning"
                    : "border-cortex-success/35 bg-cortex-success/10 text-cortex-success"
                }`}
              >
                <ShieldCheck className="h-3 w-3" />
                {item.collisionDetected ? "Needs review" : item.verified ? "Isolated & checked" : "Pending review"}
              </span>
            </div>
            <p className="mt-1 text-[11px] text-cortex-text-muted">
              {item.fileCount} {item.fileCount === 1 ? "file" : "files"} staged outside durable workspace until approved
            </p>

            {item.branch || (item.paths && item.paths.length > 0) ? (
              <ManifestationProofDrawer
                testId={`sandbox-proof-${item.id}`}
                advancedMode={advancedMode}
              >
                {item.branch ? <p className="truncate">worktree: {item.branch}</p> : null}
                {item.paths?.map((filePath) => (
                  <p key={filePath} className="truncate">
                    {filePath}
                  </p>
                ))}
              </ManifestationProofDrawer>
            ) : null}
          </div>
        ))}
      </div>
    </ManifestationAspectFrame>
  );
}
