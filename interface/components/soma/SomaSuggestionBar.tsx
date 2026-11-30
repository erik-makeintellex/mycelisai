"use client";

import Link from "next/link";
import { ArrowUpRight } from "lucide-react";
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
      className="w-full max-w-2xl px-1 pt-2"
    >
      <div className="flex flex-wrap items-center justify-center gap-x-3 gap-y-1.5 text-xs text-cortex-text-muted">
        <span className="text-[11px] text-cortex-text-muted/75">
          Optional directions
        </span>
        {suggestions.map((item) => (
          <button
            key={item.label}
            type="button"
            onClick={() => onSelect(item.prompt)}
            title={item.detail}
            className="rounded-full border border-cortex-border/60 bg-cortex-bg/40 px-3 py-1 text-xs text-cortex-text-muted transition-colors hover:border-cortex-primary/35 hover:bg-cortex-surface hover:text-cortex-text-main"
          >
            <span>{item.label}</span>
            {item.detail ? <span className="sr-only"> — {item.detail}</span> : null}
          </button>
        ))}
        <Link
          href="/playbooks"
          data-testid="soma-open-playbooks-link"
          className="inline-flex items-center gap-0.5 text-[11px] font-medium text-cortex-text-muted/85 transition-colors hover:text-cortex-primary"
        >
          Playbooks
          <ArrowUpRight className="h-3 w-3" />
        </Link>
      </div>
    </div>
  );
}
