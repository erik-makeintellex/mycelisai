import type { LucideIcon } from "lucide-react";
import {
  BarChart3,
  BrainCircuit,
  ClipboardCheck,
  Compass,
  FileText,
  Gamepad2,
  GitBranch,
  LayoutTemplate,
  Megaphone,
  Search,
  Settings2,
  ShieldAlert,
  Sparkles,
  Terminal,
  Wrench,
} from "lucide-react";

export type SomaSuggestion = {
  id?: string;
  label: string;
  detail?: string;
  summary?: string;
  badge?: string;
  hint?: string;
  prompt: string;
  icon?: LucideIcon;
};

export const DEFAULT_SOMA_SUGGESTIONS: SomaSuggestion[] = [
  {
    label: "Plan something",
    detail: "Break a project idea into simple steps.",
    prompt: "Help me break my project idea into simple, practical steps.",
    icon: Compass,
  },
  {
    label: "Research something",
    detail: "Look up options and summarize clearly.",
    prompt: "Research this topic and give me a simple summary of the best options.",
    icon: Search,
  },
  {
    label: "Create something",
    detail: "Build an app, game, or project files.",
    prompt: "Create a clean task tracker web app project with an interactive HTML UI and quickstart README.",
    icon: Sparkles,
  },
  {
    label: "Review something",
    detail: "Check work and highlight what matters.",
    prompt: "Review this project and give me a simple summary of what looks good and what to fix next.",
    icon: FileText,
  },
  {
    label: "Configure tools",
    detail: "See active AI engines and tools.",
    prompt: "What is the current runtime and AI engine status of Mycelis?",
    icon: Settings2,
  },
];

export const POPULAR_DELIVERABLE_STARTERS: SomaSuggestion[] = [
  {
    label: "Marketing Launch Kit",
    detail: "Launch brief, email copy, and FAQ.",
    prompt: "Create marketing documentation for our product launch including a positioning brief, launch email, and customer FAQ.",
    icon: Megaphone,
  },
  {
    label: "Playable Puzzle Game",
    detail: "Interactive browser game + rules.",
    prompt: "Create a simple browser sliding-tile puzzle game with playable HTML, game rules, and controls.",
    icon: Gamepad2,
  },
  {
    label: "Engineering Task Pack",
    detail: "Clear implementation steps and test checklist.",
    prompt: "Create an engineering task pack with clear implementation steps, acceptance criteria, and a validation checklist.",
    icon: Terminal,
  },
  {
    label: "Customer Onboarding Kit",
    detail: "Welcome guide, 30-day checklist, and FAQ.",
    prompt: "Create a customer onboarding kit with a welcome guide, first 30 days checklist, and escalation FAQ.",
    icon: ClipboardCheck,
  },
  {
    label: "Interactive KPI Dashboard",
    detail: "Live HTML5 metrics view and definitions.",
    prompt: "Create an interactive browser KPI dashboard with playable HTML, metrics definitions, and governance notes.",
    icon: BarChart3,
  },
  {
    id: "product-wireframe",
    label: "Product Spec & Wireframe",
    detail: "Interactive HTML5 clickable UI prototype and user flows.",
    summary: "Interactive HTML5 clickable UI prototype and user flows.",
    prompt: "Create an interactive product wireframe prototype and product spec in the workspace with clickable screens and user flows.",
    icon: LayoutTemplate,
  },
];

export const ORCHESTRATION_PLAYBOOK_STARTERS: SomaSuggestion[] = [
  {
    label: "Council Architecture & Security Review",
    detail: "Consult Architect + Sentry on system design and risk posture.",
    prompt: "Consult the Architect and Sentry council specialists to review our current architecture tradeoffs, security boundaries, and recommended next steps.",
    icon: ShieldAlert,
  },
  {
    label: "Multi-Team Mission Blueprint",
    detail: "Design a plan -> develop -> verify -> deliver team workflow.",
    prompt: "Design a multi-agent mission blueprint with explicit plan, develop, verify, and deliver team lanes and governance checkpoints.",
    icon: GitBranch,
  },
  {
    label: "Trusted-Memory & Doctrine Audit",
    detail: "Inspect governed doctrine, project memory, and continuity.",
    prompt: "Audit our current trusted memory layers, highlight any candidate lessons ready for promotion to Governed Doctrine, and check for contradictions.",
    icon: BrainCircuit,
  },
  {
    label: "Service & Tool Capability Plan",
    detail: "Verify connected services and available tool readiness.",
    prompt: "Check our current connected services and available tools, and recommend the next capability or workflow to enable.",
    icon: Wrench,
  },
  {
    label: "Chain Multi-Team Workflows",
    detail: "Connects two or more teams so one team's verified output triggers the next team.",
    prompt: "Chain two team workflows together: have an upstream research and discovery team produce a verified summary, and have a downstream delivery team build the final deliverable package from it.",
    badge: "Multi-Team Chain",
    hint: "Connects two or more teams so one team's verified output feeds the next team",
    icon: GitBranch,
  },
];
