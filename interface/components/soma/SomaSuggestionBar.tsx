"use client";

import Link from "next/link";
import { ArrowUpRight, Sparkles } from "lucide-react";
import {
  DEFAULT_SOMA_SUGGESTIONS,
  ORCHESTRATION_PLAYBOOK_STARTERS,
  POPULAR_DELIVERABLE_STARTERS,
  type SomaSuggestion,
} from "./somaCatalog";

export {
  DEFAULT_SOMA_SUGGESTIONS,
  ORCHESTRATION_PLAYBOOK_STARTERS,
  POPULAR_DELIVERABLE_STARTERS,
  type SomaSuggestion,
};

export function SomaSuggestionBar({
  suggestions = DEFAULT_SOMA_SUGGESTIONS,
  onSelect,
}: {
  suggestions?: readonly SomaSuggestion[];
  onSelect: (prompt: string) => void;
}) {
  return (
    <div
      data-testid="soma-suggestion-bar"
      className="w-full max-w-2xl rounded-2xl border border-cortex-border/80 bg-cortex-bg/60 px-4 py-3"
    >
      <div className="flex items-center justify-between gap-2">
        <p className="text-[11px] font-mono uppercase tracking-[0.18em] text-cortex-primary">
          Start with Soma
        </p>
        <Link
          href="/playbooks"
          data-testid="soma-open-playbooks-link"
          className="inline-flex items-center gap-1 text-[11px] font-medium text-cortex-text-muted transition hover:text-cortex-primary"
        >
          Playbooks &amp; Starters
          <ArrowUpRight className="h-3 w-3" />
        </Link>
      </div>
      <div className="mt-2.5 flex flex-wrap gap-2">
        {suggestions.map((item) => {
          const Icon = item.icon ?? Sparkles;
          return (
            <button
              key={item.label}
              type="button"
              onClick={() => onSelect(item.prompt)}
              title={item.detail}
              className="inline-flex items-center gap-1.5 rounded-full border border-cortex-border bg-cortex-surface px-3 py-1.5 text-xs font-medium text-cortex-text-main transition hover:border-cortex-primary/40 hover:bg-cortex-primary/5 hover:text-cortex-primary"
            >
              <Icon className="h-3.5 w-3.5 text-cortex-primary" />
              <span>{item.label}</span>
              {item.detail ? <span className="sr-only"> — {item.detail}</span> : null}
            </button>
          );
        })}
      </div>
    </div>
  );
}
