import type React from "react";
import type { FormedOrganizationRef, ProposalData } from "@/store/useCortexStore";

export type ManifestationAspectKey =
  | "organizations"
  | "proposals"
  | "pause_state"
  | "sandbox_diffs"
  | "teams"
  | "runs"
  | "artifacts"
  | (string & {});

export interface ManifestationProposalItem {
  id: string;
  proposal: ProposalData;
  status: string;
}

export interface ManifestationTeamItem {
  id: string;
  name: string;
  roleSummary: string;
}

export interface ManifestationRunItem {
  runId: string;
  stage: string;
}

export interface ManifestationArtifactItem {
  key: string;
  title: string;
  path?: string;
  verified: boolean;
}

export type ManifestationPauseReason =
  | "proposal_gate"
  | "budget_ceiling"
  | "auth_required"
  | "restart";

export interface ManifestationPauseItem {
  id: string;
  reason: ManifestationPauseReason;
  headline: string;
  nextStep: string;
  runId?: string;
  stepIndex?: number;
  budgetSummary?: string;
}

export interface ManifestationSandboxDiffItem {
  id: string;
  summary: string;
  fileCount: number;
  verified: boolean;
  branch?: string;
  paths?: string[];
  collisionDetected?: boolean;
}

export interface ManifestationSnapshot {
  organizations: FormedOrganizationRef[];
  proposals: ManifestationProposalItem[];
  teams: ManifestationTeamItem[];
  runs: ManifestationRunItem[];
  artifacts: ManifestationArtifactItem[];
  pauses?: ManifestationPauseItem[];
  sandboxDiffs?: ManifestationSandboxDiffItem[];
}

export interface ManifestationAspectProps {
  snapshot: ManifestationSnapshot;
  advancedMode: boolean;
}

export interface ManifestationAspectDescriptor {
  id: ManifestationAspectKey;
  label: string;
  shortLabel: string;
  priority: number;
  isVisible: (snapshot: ManifestationSnapshot) => boolean;
  getCount: (snapshot: ManifestationSnapshot) => number;
  render: (props: ManifestationAspectProps) => React.ReactNode;
}
