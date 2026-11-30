"use client";

import { ArrowUp, Layers, Send } from "lucide-react";
import type React from "react";

export function SomaIntentInput({
  value,
  disabled,
  loading,
  placeholder,
  autoFocus,
  inputRef,
  variant = "docked",
  showQueueAction = false,
  onChange,
  onSubmit,
  onQueue,
}: {
  value: string;
  disabled?: boolean;
  loading?: boolean;
  placeholder: string;
  autoFocus?: boolean;
  inputRef?: React.RefObject<HTMLInputElement | HTMLTextAreaElement | null>;
  variant?: "hero" | "docked";
  showQueueAction?: boolean;
  onChange: (value: string) => void;
  onSubmit: () => void;
  onQueue?: () => void;
}) {
  const handleKeyDown = (event: React.KeyboardEvent<HTMLTextAreaElement | HTMLInputElement>) => {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      onSubmit();
    }
  };

  if (variant === "hero") {
    return (
      <div
        data-testid="soma-central-composer"
        className="w-full max-w-2xl rounded-3xl border border-cortex-border bg-cortex-surface p-3 shadow-[0_14px_36px_rgba(15,23,42,0.12)] transition-colors focus-within:border-cortex-primary/50 focus-within:ring-2 focus-within:ring-cortex-primary/15"
      >
        <textarea
          ref={inputRef as React.RefObject<HTMLTextAreaElement | null>}
          rows={3}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={placeholder}
          autoFocus={autoFocus}
          disabled={disabled}
          aria-label="Directive for Soma"
          className="w-full resize-none bg-transparent px-2 py-1.5 text-base leading-relaxed text-cortex-text-main placeholder-cortex-text-muted/65 focus:outline-none disabled:opacity-50"
        />
        <div className="mt-2 flex items-center justify-between gap-3 border-t border-cortex-border/60 pt-2.5">
          <span className="px-2 text-[11px] text-cortex-text-muted/80">
            Enter to send &middot; Shift+Enter for new line
          </span>
          <div className="flex items-center gap-2">
            {showQueueAction && !loading && onQueue ? (
              <button
                type="button"
                data-testid="soma-queue-prompt-btn"
                onClick={onQueue}
                disabled={disabled || !value.trim()}
                title="Stack work prompt into Soma's queue"
                className="inline-flex h-9 items-center justify-center gap-1 rounded-xl border border-cortex-primary/30 bg-cortex-primary/10 px-3 text-xs font-semibold text-cortex-primary transition-colors hover:bg-cortex-primary/20 disabled:border-cortex-border disabled:bg-cortex-bg disabled:text-cortex-text-muted"
              >
                <Layers className="h-3.5 w-3.5" />
                <span>+ Queue</span>
              </button>
            ) : null}
            <button
              type="button"
              data-testid="soma-send-btn"
              onClick={onSubmit}
              disabled={disabled || !value.trim()}
              title="Send to Soma"
              className="inline-flex h-9 items-center justify-center gap-1.5 rounded-xl bg-cortex-primary px-4 text-xs font-semibold text-cortex-bg transition-colors hover:opacity-90 disabled:bg-cortex-border disabled:text-cortex-text-muted"
            >
              <span>Begin</span>
              <ArrowUp className="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="flex gap-2">
      <input
        ref={inputRef as React.RefObject<HTMLInputElement | null>}
        type="text"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={handleKeyDown}
        placeholder={loading ? "Type another work prompt to stack into Soma's queue..." : placeholder}
        autoFocus={autoFocus}
        disabled={disabled}
        className="flex-1 rounded-xl border border-cortex-border bg-cortex-bg px-3.5 py-2 text-sm text-cortex-text-main placeholder-cortex-text-muted/60 focus:border-cortex-primary focus:outline-none focus:ring-1 focus:ring-cortex-primary/30 disabled:opacity-50"
      />
      {!loading && onQueue && showQueueAction ? (
        <button
          type="button"
          data-testid="soma-queue-prompt-btn"
          onClick={onQueue}
          disabled={disabled || !value.trim()}
          title="Stack work prompt into Soma's queue"
          className="flex h-10 items-center justify-center gap-1 rounded-xl border border-cortex-primary/30 bg-cortex-primary/10 px-2.5 text-xs font-semibold text-cortex-primary transition-colors hover:bg-cortex-primary/20 disabled:border-cortex-border disabled:bg-cortex-bg disabled:text-cortex-text-muted"
        >
          <Layers className="h-3.5 w-3.5" />
          <span>+ Queue</span>
        </button>
      ) : null}
      <button
        type="button"
        data-testid="soma-send-btn"
        onClick={onSubmit}
        disabled={disabled || !value.trim()}
        title={loading ? "Queue work prompt for Soma to review next" : "Send to Soma"}
        className="flex h-10 min-w-10 items-center justify-center gap-1.5 rounded-xl bg-cortex-primary px-3 text-xs font-semibold text-white transition-colors hover:bg-cortex-primary/80 disabled:bg-cortex-border disabled:text-cortex-text-muted"
      >
        {loading ? (
          <>
            <Layers className="h-3.5 w-3.5" />
            <span>Queue</span>
          </>
        ) : (
          <Send className="h-3.5 w-3.5" />
        )}
      </button>
    </div>
  );
}
