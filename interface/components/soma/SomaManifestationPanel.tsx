"use client";

import Link from "next/link";
import {
  Building2,
  CheckCircle2,
  ExternalLink,
  FileCheck2,
  FolderOpen,
  ShieldAlert,
  Users,
  Zap,
} from "lucide-react";
import { extractProposalPermissions } from "@/lib/permissionLabels";
import { useCortexStore } from "@/store/useCortexStore";
import { humanizeManifestationLabel, type ManifestationSnapshot } from "./workspaceState";

function proposalBadgeLabel(status: string, riskLevel?: string, approvalRequired?: boolean, advancedMode = false): string {
  if (status === "executed") return "Executed";
  if (advancedMode && riskLevel) return `Risk: ${riskLevel}`;
  if (approvalRequired === false) return "Ready to run";
  if (riskLevel === "high" || riskLevel === "critical") return "Needs review";
  return "Awaiting approval";
}

export function SomaManifestationPanel({
  snapshot,
  organizationName,
}: {
  snapshot: ManifestationSnapshot;
  organizationName?: string | null;
}) {
  const advancedMode = useCortexStore((s) => s.advancedMode);
  const { organizations, proposals, teams, runs, artifacts } = snapshot;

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

      {organizations.length > 0 ? (
        <section data-testid="manifestation-organizations-section" className="space-y-2">
          <SectionHeading icon={<Building2 className="h-3.5 w-3.5 text-cortex-primary" />} label="Formed Organizations" count={organizations.length} />
          <div className="space-y-2">
            {organizations.map((org) => (
              <div
                key={org.id}
                className="rounded-xl border border-cortex-primary/30 bg-cortex-surface p-3 text-xs"
              >
                <p className="truncate font-semibold text-cortex-text-main">{org.name}</p>
                {org.purpose ? (
                  <p className="mt-0.5 line-clamp-2 text-[11px] text-cortex-text-muted">{org.purpose}</p>
                ) : null}
                <div className="mt-2.5 flex items-center justify-end">
                  <Link
                    href={org.href}
                    className="inline-flex items-center gap-1 rounded-lg border border-cortex-primary/40 bg-cortex-primary/10 px-2.5 py-1 text-[11px] font-medium text-cortex-primary transition-colors hover:bg-cortex-primary/20"
                  >
                    Open organization
                    <ExternalLink className="h-3 w-3" />
                  </Link>
                </div>
              </div>
            ))}
          </div>
        </section>
      ) : null}

      {proposals.length > 0 ? (
        <section data-testid="manifestation-proposals-section" className="space-y-2">
          <SectionHeading icon={<ShieldAlert className="h-3.5 w-3.5 text-cortex-warning" />} label="Approvals & Decisions" count={proposals.length} />
          <div className="space-y-2">
            {proposals.map((item) => (
              <div
                key={item.id}
                className="rounded-xl border border-cortex-border bg-cortex-surface p-3 text-xs"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="font-semibold text-cortex-text-main line-clamp-1">
                    {item.proposal.operator_summary || item.proposal.intent}
                  </span>
                  <span
                    className={`rounded-full border border-cortex-primary/30 bg-cortex-primary/10 px-2 py-0.5 text-cortex-primary ${
                      advancedMode ? "font-mono text-[10px] uppercase" : "text-[11px] font-medium"
                    }`}
                  >
                    {proposalBadgeLabel(item.status, item.proposal.risk_level, item.proposal.approval_required, advancedMode)}
                  </span>
                </div>
                <p className="mt-1.5 text-[11px] text-cortex-text-muted">
                  {item.proposal.teams} {item.proposal.teams === 1 ? "team" : "teams"} &middot;{" "}
                  {item.proposal.agents} {item.proposal.agents === 1 ? "agent" : "agents"}
                </p>
                {extractProposalPermissions(item.proposal).length > 0 ? (
                  <div className="mt-1.5 flex flex-wrap gap-1">
                    {extractProposalPermissions(item.proposal)
                      .slice(0, 2)
                      .map((perm) => (
                        <span
                          key={perm.id}
                          title={perm.description}
                          className="rounded-full border border-cortex-border bg-cortex-bg px-2 py-0.5 text-[10px] text-cortex-text-muted"
                        >
                          {perm.label}
                        </span>
                      ))}
                  </div>
                ) : null}
              </div>
            ))}
          </div>
        </section>
      ) : null}

      {teams.length > 0 ? (
        <section data-testid="manifestation-teams-section" className="space-y-2">
          <div className="flex items-center justify-between gap-2">
            <SectionHeading icon={<Users className="h-3.5 w-3.5 text-cortex-primary" />} label="Teams & Expertise" count={teams.length} />
            <Link href="/teams" className="text-[11px] font-medium text-cortex-primary hover:underline">
              Open Teams
            </Link>
          </div>
          <div className="space-y-1.5">
            {teams.map((team) => (
              <div
                key={team.id}
                className="rounded-xl border border-cortex-border bg-cortex-surface px-3 py-2 text-xs"
              >
                <p className="font-medium text-cortex-text-main">{team.name}</p>
                <p className="mt-0.5 line-clamp-2 text-[11px] text-cortex-text-muted">{team.roleSummary}</p>
              </div>
            ))}
          </div>
        </section>
      ) : null}

      {runs.length > 0 ? (
        <section data-testid="manifestation-runs-section" className="space-y-2">
          <SectionHeading icon={<Zap className="h-3.5 w-3.5 text-cortex-success" />} label="Execution Progress" count={runs.length} />
          <div className="space-y-1.5">
            {runs.map((run) => (
              <Link
                key={run.runId}
                href={`/runs/${run.runId}`}
                className="flex items-center justify-between gap-2 rounded-xl border border-cortex-border bg-cortex-surface px-3 py-2 text-xs transition-colors hover:border-cortex-primary/40"
              >
                <div className="min-w-0">
                  <p className="font-medium text-cortex-text-main">{run.stage}</p>
                  {advancedMode ? (
                    <p className="truncate font-mono text-[10px] text-cortex-text-muted">{run.runId}</p>
                  ) : (
                    <p className="truncate text-[11px] text-cortex-text-muted">View execution timeline</p>
                  )}
                </div>
                <ExternalLink className="h-3.5 w-3.5 flex-shrink-0 text-cortex-primary" />
              </Link>
            ))}
          </div>
        </section>
      ) : null}

      {artifacts.length > 0 ? (
        <section data-testid="manifestation-artifacts-section" className="space-y-2">
          <SectionHeading icon={<FileCheck2 className="h-3.5 w-3.5 text-cortex-primary" />} label="Artifacts & Deliverables" count={artifacts.length} />
          <div className="space-y-1.5">
            {artifacts.map((art) => (
              <div
                key={art.key}
                className="rounded-xl border border-cortex-border bg-cortex-surface px-3 py-2 text-xs"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="truncate font-medium text-cortex-text-main">
                    {advancedMode ? art.title : humanizeManifestationLabel(art.title)}
                  </span>
                  {art.verified ? (
                    <span className="inline-flex items-center gap-1 font-mono text-[10px] text-cortex-success">
                      <CheckCircle2 className="h-3 w-3" />
                      Verified
                    </span>
                  ) : null}
                </div>
                {advancedMode && art.path ? (
                  <p className="mt-0.5 truncate font-mono text-[10px] text-cortex-text-muted">{art.path}</p>
                ) : null}
              </div>
            ))}
          </div>
        </section>
      ) : null}
    </aside>
  );
}

function SectionHeading({
  icon,
  label,
  count,
}: {
  icon: React.ReactNode;
  label: string;
  count: number;
}) {
  return (
    <div className="flex items-center gap-1.5">
      {icon}
      <h2 className="text-[11px] font-mono uppercase tracking-[0.16em] text-cortex-text-muted">
        {label}
      </h2>
      <span className="rounded-full bg-cortex-surface px-1.5 py-0.5 font-mono text-[10px] text-cortex-text-muted">
        {count}
      </span>
    </div>
  );
}
