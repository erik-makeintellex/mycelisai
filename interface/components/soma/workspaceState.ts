import { COUNCIL_LABELS, sourceNodeLabel } from "@/lib/labels";
import type { ChatArtifactRef, ChatMessage, FormedOrganizationRef, OutputRef, ProposalData } from "@/store/useCortexStore";

export function humanizeManifestationLabel(raw: string): string {
  const trimmed = raw.trim();
  if (!trimmed) return raw;
  if (trimmed === "admin" || trimmed in COUNCIL_LABELS || trimmed.startsWith("council-")) {
    return sourceNodeLabel(trimmed);
  }
  if (/^[a-z0-9]+([-_][a-z0-9]+)+$/.test(trimmed)) {
    return trimmed
      .split(/[-_]+/)
      .filter(Boolean)
      .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
      .join(" ");
  }
  return trimmed;
}

export type SomaWorkspaceState =
  | "intent_formation"
  | "collaborative_understanding"
  | "governed_manifestation";

export interface FocusedTeamSummary {
  id: string;
  name: string;
  agents?: Array<{ id?: string; name?: string; role?: string }>;
}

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

export interface ManifestationSnapshot {
  organizations: FormedOrganizationRef[];
  proposals: ManifestationProposalItem[];
  teams: ManifestationTeamItem[];
  runs: ManifestationRunItem[];
  artifacts: ManifestationArtifactItem[];
}

export function messageHasManifestation(message: ChatMessage): boolean {
  if (message.formed_organization) return true;
  if (message.proposal && message.proposal_status !== "cancelled") return true;
  if (message.delivery_package) return true;
  if (message.execution_summary) return true;
  if (message.output_refs && message.output_refs.length > 0) return true;
  if (message.artifacts && message.artifacts.length > 0) return true;
  if (message.run_id) return true;
  return false;
}

export function deriveSomaWorkspaceState({
  messages,
  isLoading = false,
  hasFocusedTeam = false,
  activeRunId,
}: {
  messages: ChatMessage[];
  isLoading?: boolean;
  hasFocusedTeam?: boolean;
  activeRunId?: string | null;
}): SomaWorkspaceState {
  if (hasFocusedTeam || Boolean(activeRunId) || messages.some(messageHasManifestation)) {
    return "governed_manifestation";
  }
  if (messages.length > 0 || isLoading) {
    return "collaborative_understanding";
  }
  return "intent_formation";
}

export function extractManifestationSnapshot({
  messages,
  focusedTeam,
}: {
  messages: ChatMessage[];
  focusedTeam?: FocusedTeamSummary | null;
}): ManifestationSnapshot {
  const organizationsMap = new Map<string, FormedOrganizationRef>();
  const proposals: ManifestationProposalItem[] = [];
  const teamsMap = new Map<string, ManifestationTeamItem>();
  const runsMap = new Map<string, ManifestationRunItem>();
  const artifactsMap = new Map<string, ManifestationArtifactItem>();

  if (focusedTeam) {
    const count = focusedTeam.agents?.length ?? 0;
    teamsMap.set(focusedTeam.id, {
      id: focusedTeam.id,
      name: focusedTeam.name,
      roleSummary: count > 0 ? `${count} active ${count === 1 ? "specialist" : "specialists"}` : "Focused team",
    });
  }

  for (const msg of messages) {
    if (msg.formed_organization && !organizationsMap.has(msg.formed_organization.id)) {
      organizationsMap.set(msg.formed_organization.id, msg.formed_organization);
    }

    if (msg.proposal && msg.proposal_status !== "cancelled") {
      proposals.push({
        id: msg.proposal.intent_proof_id || msg.proposal.confirm_token || msg.proposal.intent,
        proposal: msg.proposal,
        status: msg.proposal_status ?? "active",
      });
      for (const expr of msg.proposal.team_expressions ?? []) {
        const key = expr.team_id || expr.expression_id || expr.objective;
        if (!teamsMap.has(key)) {
          teamsMap.set(key, {
            id: key,
            name: humanizeManifestationLabel(expr.team_id || expr.objective),
            roleSummary: expr.role_plan?.length ? expr.role_plan.map(humanizeManifestationLabel).join(", ") : "Proposed team",
          });
        }
      }
    }

    for (const c of msg.consultations ?? []) {
      const key = `consult:${c.member}`;
      if (!teamsMap.has(key)) {
        teamsMap.set(key, {
          id: key,
          name: humanizeManifestationLabel(c.member),
          roleSummary: c.summary || "Consulted expertise",
        });
      }
    }

    const runId = msg.run_id || msg.delivery_package?.run_id || msg.execution_summary?.run_id;
    if (runId && !runsMap.has(runId)) {
      const stage = msg.delivery_package || msg.execution_summary
        ? "Proof Verified"
        : msg.proposal
          ? msg.proposal_status === "executed" ? "Executed" : "Awaiting Approval"
          : "Active Run";
      runsMap.set(runId, { runId, stage });
    }

    for (const ref of collectOutputRefs(msg)) {
      const key = ref.storage_ref || ref.id || ref.label;
      if (!artifactsMap.has(key)) {
        artifactsMap.set(key, {
          key,
          title: ref.label || ref.storage_ref || "Deliverable",
          path: ref.storage_ref,
          verified: ref.proof?.readback_status === "verified" || ref.status === "verified",
        });
      }
    }

    for (const art of (msg.artifacts ?? []) as ChatArtifactRef[]) {
      const key = art.saved_path || art.id || art.title;
      if (!artifactsMap.has(key)) {
        artifactsMap.set(key, {
          key,
          title: art.title || art.type || "Artifact",
          path: art.saved_path,
          verified: Boolean(art.saved_path),
        });
      }
    }
  }

  return {
    organizations: Array.from(organizationsMap.values()),
    proposals,
    teams: Array.from(teamsMap.values()),
    runs: Array.from(runsMap.values()),
    artifacts: Array.from(artifactsMap.values()),
  };
}

function collectOutputRefs(msg: ChatMessage): OutputRef[] {
  const refs: OutputRef[] = [];
  if (msg.output_refs?.length) refs.push(...msg.output_refs);
  if (msg.delivery_package?.primary_output_ref) refs.push(msg.delivery_package.primary_output_ref);
  if (msg.delivery_package?.items?.length) refs.push(...msg.delivery_package.items);
  return refs;
}
