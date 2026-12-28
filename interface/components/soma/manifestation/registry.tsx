import {
  ArtifactsAspect,
  OrganizationsAspect,
  ProposalsAspect,
  RunsAspect,
  TeamsAspect,
} from "./CoreManifestationAspects";
import { PauseStateAspect, SandboxDiffsAspect } from "./KernelManifestationAspects";
import type { ManifestationAspectDescriptor, ManifestationSnapshot } from "./types";

export const MANIFESTATION_ASPECT_REGISTRY: readonly ManifestationAspectDescriptor[] = [
  {
    id: "organizations",
    label: "Formed Organizations",
    shortLabel: "Organizations",
    priority: 10,
    isVisible: (s) => s.organizations.length > 0,
    getCount: (s) => s.organizations.length,
    render: (props) => <OrganizationsAspect {...props} />,
  },
  {
    id: "proposals",
    label: "Approvals & Decisions",
    shortLabel: "Approvals",
    priority: 20,
    isVisible: (s) => s.proposals.length > 0,
    getCount: (s) => s.proposals.length,
    render: (props) => <ProposalsAspect {...props} />,
  },
  {
    id: "pause_state",
    label: "Paused & Ready to Resume",
    shortLabel: "Paused",
    priority: 25,
    isVisible: (s) => Boolean(s.pauses && s.pauses.length > 0),
    getCount: (s) => s.pauses?.length ?? 0,
    render: (props) => <PauseStateAspect {...props} />,
  },
  {
    id: "sandbox_diffs",
    label: "Prepared Workspace Changes",
    shortLabel: "Changes",
    priority: 30,
    isVisible: (s) => Boolean(s.sandboxDiffs && s.sandboxDiffs.length > 0),
    getCount: (s) => s.sandboxDiffs?.length ?? 0,
    render: (props) => <SandboxDiffsAspect {...props} />,
  },
  {
    id: "teams",
    label: "Teams & Expertise",
    shortLabel: "Teams",
    priority: 40,
    isVisible: (s) => s.teams.length > 0,
    getCount: (s) => s.teams.length,
    render: (props) => <TeamsAspect {...props} />,
  },
  {
    id: "runs",
    label: "Execution Progress",
    shortLabel: "Progress",
    priority: 50,
    isVisible: (s) => s.runs.length > 0,
    getCount: (s) => s.runs.length,
    render: (props) => <RunsAspect {...props} />,
  },
  {
    id: "artifacts",
    label: "Artifacts & Deliverables",
    shortLabel: "Deliverables",
    priority: 60,
    isVisible: (s) => s.artifacts.length > 0,
    getCount: (s) => s.artifacts.length,
    render: (props) => <ArtifactsAspect {...props} />,
  },
];

export function resolveVisibleManifestationAspects(
  snapshot: ManifestationSnapshot,
  registry: readonly ManifestationAspectDescriptor[] = MANIFESTATION_ASPECT_REGISTRY,
): ManifestationAspectDescriptor[] {
  return [...registry]
    .filter((aspect) => aspect.isVisible(snapshot))
    .sort((a, b) => a.priority - b.priority);
}
