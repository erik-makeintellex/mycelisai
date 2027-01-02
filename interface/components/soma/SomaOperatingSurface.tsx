"use client";

import { useMemo, useState } from "react";
import { Activity, CheckSquare, ListChecks, PanelRightClose, PanelRightOpen, Wrench } from "lucide-react";
import MissionControlChat from "@/components/dashboard/MissionControlChat";
import { useCortexStore } from "@/store/useCortexStore";
import { SomaEvidencePanel, type SomaEvidenceItem } from "./SomaEvidencePanel";
import { SomaHeader } from "./SomaHeader";
import { SomaManifestationPanel } from "./SomaManifestationPanel";
import { DEFAULT_SOMA_SUGGESTIONS, type SomaSuggestion } from "./SomaSuggestionBar";
import {
  deriveSomaWorkspaceState,
  extractManifestationSnapshot,
  type FocusedTeamSummary,
} from "./workspaceState";

export function SomaOperatingSurface({
  organizationId,
  organizationName,
  activeMode,
  governancePosture,
  headerActions,
  contextSelector,
  focusedTeam,
  evidenceItems,
  suggestions = DEFAULT_SOMA_SUGGESTIONS,
}: {
  organizationId?: string;
  organizationName?: string | null;
  activeMode?: string | null;
  governancePosture?: string;
  headerActions?: React.ReactNode;
  contextSelector?: React.ReactNode;
  focusedTeam?: FocusedTeamSummary | null;
  evidenceItems?: SomaEvidenceItem[];
  suggestions?: readonly SomaSuggestion[];
}) {
  const missionChat = useCortexStore((state) => state.missionChat);
  const isMissionChatting = useCortexStore((state) => state.isMissionChatting);
  const isBroadcasting = useCortexStore((state) => state.isBroadcasting);
  const activeRunId = useCortexStore((state) => state.activeRunId);
  const advancedMode = useCortexStore((state) => state.advancedMode);
  const [manifestationCollapsed, setManifestationCollapsed] = useState(false);

  const evidence = evidenceItems ?? defaultEvidence;
  const workspaceState = useMemo(
    () =>
      deriveSomaWorkspaceState({
        messages: missionChat,
        isLoading: isMissionChatting || isBroadcasting,
        hasFocusedTeam: Boolean(focusedTeam),
        activeRunId,
      }),
    [missionChat, isMissionChatting, isBroadcasting, focusedTeam, activeRunId],
  );

  const manifestationSnapshot = useMemo(
    () => extractManifestationSnapshot({ messages: missionChat, focusedTeam }),
    [missionChat, focusedTeam],
  );

  const isManifesting = workspaceState === "governed_manifestation";
  const showManifestationPane = isManifesting && !manifestationCollapsed;
  const showEvidencePanel =
    Boolean(evidenceItems?.length) ||
    (workspaceState !== "intent_formation" && Boolean(organizationId)) ||
    advancedMode;

  const manifestationToggle = isManifesting ? (
    <button
      type="button"
      data-testid="soma-manifestation-toggle"
      onClick={() => setManifestationCollapsed((prev) => !prev)}
      className="inline-flex items-center gap-1.5 rounded-full border border-cortex-border/80 bg-cortex-bg/80 px-3 py-1.5 text-xs font-medium text-cortex-text-muted transition-colors hover:border-cortex-primary/35 hover:text-cortex-text-main"
    >
      {manifestationCollapsed ? (
        <>
          <PanelRightOpen className="h-3.5 w-3.5 text-cortex-primary" />
          <span>Show workspace</span>
        </>
      ) : (
        <>
          <PanelRightClose className="h-3.5 w-3.5 text-cortex-primary" />
          <span>Focus conversation</span>
        </>
      )}
    </button>
  ) : null;

  const isIntentFormation = workspaceState === "intent_formation";

  return (
    <section
      className={
        isIntentFormation
          ? "flex min-h-[calc(100vh-8rem)] flex-col overflow-hidden rounded-2xl bg-cortex-bg"
          : "flex min-h-[calc(100vh-8rem)] flex-col overflow-hidden rounded-3xl border border-cortex-border/80 bg-cortex-surface shadow-[0_18px_40px_rgba(148,163,184,0.14)]"
      }
      data-testid="soma-operating-surface"
      data-workspace-state={workspaceState}
    >
      <SomaHeader
        organizationName={organizationName}
        activeMode={activeMode}
        governancePosture={governancePosture}
        quickActions={headerActions}
        contextSelector={contextSelector}
        manifestationToggle={manifestationToggle}
        workspaceState={workspaceState}
      />

      <div className={`flex min-h-0 flex-1 flex-col space-y-4 ${isIntentFormation ? "p-2 sm:p-4" : "p-4 sm:p-5"}`}>
        <div
          className={
            showManifestationPane
              ? "grid min-h-[520px] flex-1 gap-4 xl:grid-cols-[minmax(0,1.2fr)_minmax(320px,0.8fr)]"
              : "flex min-h-[520px] flex-1 flex-col"
          }
        >
          <div
            data-testid="central-soma-chat-frame"
            className={`flex min-h-[520px] flex-1 flex-col overflow-hidden rounded-2xl ${
              isIntentFormation
                ? "bg-transparent"
                : "h-[calc(100vh-13rem)] min-h-[520px] border border-cortex-border bg-cortex-bg"
            }`}
          >
            <MissionControlChat
              simpleMode
              autoFocus
              organizationId={organizationId}
              organizationName={organizationName}
              workspaceState={workspaceState}
              suggestions={suggestions}
            />
          </div>

          {showManifestationPane ? (
            <div className="flex min-h-[360px] flex-1 flex-col xl:h-[calc(100vh-13rem)] xl:min-h-[520px]">
              <SomaManifestationPanel
                snapshot={manifestationSnapshot}
                organizationName={organizationName}
              />
            </div>
          ) : null}
        </div>

        {showEvidencePanel ? <SomaEvidencePanel items={evidence} /> : null}
      </div>
    </section>
  );
}

const defaultEvidence: SomaEvidenceItem[] = [
  {
    title: "Approval queue",
    detail: "Review gated actions, risk decisions, and pending confirmations.",
    href: "/automations?tab=approvals",
    icon: <CheckSquare className="h-4 w-4" />,
  },
  {
    title: "Activity and runs",
    detail: "See progress, events, and recent outcomes behind Soma actions.",
    href: "/activity",
    icon: <ListChecks className="h-4 w-4" />,
  },
  {
    title: "Learning and context",
    detail: "Inspect retained patterns, artifacts, and continuity evidence.",
    href: "/memory",
    icon: <Activity className="h-4 w-4" />,
  },
  {
    title: "Tool readiness",
    detail: "Check connected tools, search configuration, and MCP capability status.",
    href: "/resources?tab=tools",
    icon: <Wrench className="h-4 w-4" />,
  },
];
