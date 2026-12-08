"use client";

import Link from "next/link";
import { useState } from "react";
import {
  ArrowRight,
  Brain,
  ChevronDown,
  ChevronUp,
  KeyRound,
  Layers,
  Shield,
  User,
  Wrench,
  type LucideIcon,
} from "lucide-react";

export type SettingsTabId =
  | "profile"
  | "profiles"
  | "users"
  | "engines"
  | "auth"
  | "tools";

type WorkflowCardDefinition = {
  id: SettingsTabId;
  title: string;
  summary: string;
  buttonLabel: string;
  icon: LucideIcon;
  href?: string;
};

const DEFAULT_WORKFLOW_CARDS: WorkflowCardDefinition[] = [
  {
    id: "profile",
    title: "Name Soma and set the workspace look",
    summary: "Assistant identity and workspace theme.",
    buttonLabel: "Open Profile",
    icon: User,
  },
  {
    id: "profiles",
    title: "Shape reusable mission defaults",
    summary: "Keep workflow-ready mission profiles available.",
    buttonLabel: "Open Mission Profiles",
    icon: Layers,
  },
  {
    id: "users",
    title: "Review people and access",
    summary: "Confirm who can work in this workspace.",
    buttonLabel: "Open People & Access",
    icon: Shield,
  },
];

const ADVANCED_WORKFLOW_CARDS: WorkflowCardDefinition[] = [
  {
    id: "engines",
    title: "Inspect AI engine posture",
    summary: "Configure local Ollama/vLLM or hosted web agentry providers.",
    buttonLabel: "Open AI Engines",
    icon: Brain,
  },
  {
    id: "tools",
    title: "Manage connected tools",
    summary: "Use Resources as the primary MCP, search, and tool readiness home.",
    buttonLabel: "Open Resources",
    icon: Wrench,
    href: "/resources?tab=tools",
  },
  {
    id: "auth",
    title: "Plan enterprise authentication",
    summary: "Review SSO, SAML, OIDC, Entra, Google Workspace, GitHub, and SCIM.",
    buttonLabel: "Open Auth Providers",
    icon: KeyRound,
  },
];

export function SettingsGuidedWorkflow({
  advancedMode,
  activeTab,
  onSelect,
}: {
  advancedMode: boolean;
  activeTab: SettingsTabId;
  onSelect: (tab: SettingsTabId) => void;
}) {
  const [collapsed, setCollapsed] = useState(false);

  return (
    <section className="rounded-2xl border border-cortex-border bg-cortex-surface px-4 py-3 shadow-sm">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1 min-w-0">
          <span className="text-[11px] font-mono uppercase tracking-[0.2em] text-cortex-primary">
            Guided setup path
          </span>
          <h2 className="text-sm font-semibold text-cortex-text-main">
            Start with the controls most operators actually need.
          </h2>
          <span className="hidden md:inline text-xs text-cortex-text-muted">
            Tools live in{" "}
            <Link href="/resources?tab=tools" className="text-cortex-primary hover:underline">
              Resources
            </Link>
            .
          </span>
        </div>
        <button
          type="button"
          data-testid="settings-guide-toggle"
          aria-expanded={!collapsed}
          onClick={() => setCollapsed((prev) => !prev)}
          className="inline-flex items-center gap-1 rounded-lg border border-cortex-border bg-cortex-bg px-2.5 py-1 text-xs font-medium text-cortex-text-muted hover:border-cortex-primary/30 hover:text-cortex-text-main transition-colors"
        >
          {collapsed ? (
            <>
              <ChevronDown className="h-3.5 w-3.5" />
              Show guide
            </>
          ) : (
            <>
              <ChevronUp className="h-3.5 w-3.5" />
              Hide guide
            </>
          )}
        </button>
      </div>

      {!collapsed && (
        <div className="mt-3 space-y-2.5">
          <div className="grid gap-2.5 lg:grid-cols-3">
            {DEFAULT_WORKFLOW_CARDS.map((card) => (
              <WorkflowCard
                key={card.id}
                {...card}
                active={activeTab === card.id}
                onSelect={() => onSelect(card.id)}
              />
            ))}
          </div>
          {advancedMode ? (
            <div className="rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2.5">
              <p className="text-xs font-semibold text-cortex-text-main">
                Advanced controls are open
              </p>
              <div className="mt-2 grid gap-2.5 lg:grid-cols-3">
                {ADVANCED_WORKFLOW_CARDS.map((card) => (
                  <WorkflowCard
                    key={card.id}
                    {...card}
                    active={activeTab === card.id}
                    onSelect={() => onSelect(card.id)}
                  />
                ))}
              </div>
            </div>
          ) : (
            <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-cortex-border bg-cortex-bg px-3 py-2 text-xs text-cortex-text-muted">
              <span className="font-medium text-cortex-text-main">
                Advanced controls unlock when you need them
              </span>
              <span>
                Turn on Advanced mode for AI engines, enterprise auth, or tool settings.
              </span>
            </div>
          )}
        </div>
      )}
    </section>
  );
}

function WorkflowCard({
  title,
  summary,
  buttonLabel,
  icon: Icon,
  active,
  href,
  onSelect,
}: WorkflowCardDefinition & {
  active: boolean;
  onSelect: () => void;
}) {
  const className =
    "mt-2 inline-flex items-center gap-1.5 rounded-lg border border-cortex-border bg-cortex-surface px-2.5 py-1 text-xs font-medium text-cortex-text-main transition-colors hover:border-cortex-primary/30 hover:text-cortex-primary";
  return (
    <div
      className={`rounded-xl border px-3 py-2.5 transition-colors ${
        active
          ? "border-cortex-primary/40 bg-cortex-primary/10"
          : "border-cortex-border bg-cortex-bg"
      }`}
    >
      <div className="flex items-center gap-2 text-cortex-primary">
        <Icon className="h-3.5 w-3.5 shrink-0" />
        <p className="text-xs font-semibold text-cortex-text-main">{title}</p>
      </div>
      <p className="mt-1 text-xs leading-5 text-cortex-text-muted">{summary}</p>
      {href ? (
        <Link href={href} className={className}>
          {buttonLabel}
          <ArrowRight className="h-3.5 w-3.5" />
        </Link>
      ) : (
        <button type="button" onClick={onSelect} className={className}>
          {buttonLabel}
          <ArrowRight className="h-3.5 w-3.5" />
        </button>
      )}
    </div>
  );
}
