"use client";

import { ArrowUp, Code2, Layers, Send } from "lucide-react";
import type React from "react";
import { useEffect, useRef } from "react";
import {
  countQuotedMarkdownBlocks,
  insertTextAtSelection,
  isCursorInsideOpenFence,
  normalizePastedText,
  syncTextareaHeight,
  wrapSelectionInMarkdownQuote,
} from "./intentInputFormatting";
import { usePromptHistory } from "./usePromptHistory";
import { useCortexStore } from "@/store/useCortexStore";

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
  history,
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
  history?: string[];
}) {
  const assistantName = useCortexStore((s) => s.assistantName) || "Soma";
  const localRef = useRef<HTMLTextAreaElement | null>(null);
  const { handleHistoryKeyDown, resetNavigation, recordSubmitted } = usePromptHistory({
    value,
    onChange,
    textareaRef: localRef,
    historyOverride: history,
  });
  const submitWithHistory = () => {
    recordSubmitted(value);
    onSubmit();
  };
  const queueWithHistory = () => {
    recordSubmitted(value);
    onQueue?.();
  };
  const assignRef = (node: HTMLTextAreaElement | null) => {
    localRef.current = node;
    if (inputRef) {
      inputRef.current = node;
    }
  };

  useEffect(() => {
    syncTextareaHeight(localRef.current, variant === "hero" ? 256 : 192);
  }, [value, variant]);

  const quotedBlockCount = countQuotedMarkdownBlocks(value);
  const insideOpenFence = isCursorInsideOpenFence(value, value.length);

  const handleKeyDown = (event: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (handleHistoryKeyDown(event)) {
      return;
    }
    if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
      event.preventDefault();
      submitWithHistory();
      return;
    }
    if (event.key === "Enter" && !event.shiftKey) {
      const cursor = event.currentTarget.selectionStart ?? value.length;
      if (isCursorInsideOpenFence(value, cursor)) {
        return;
      }
      event.preventDefault();
      submitWithHistory();
    }
  };

  const handlePaste = (event: React.ClipboardEvent<HTMLTextAreaElement>) => {
    const pasted = event.clipboardData?.getData("text/plain");
    if (!pasted) return;
    event.preventDefault();
    const target = event.currentTarget;
    const start = target.selectionStart ?? value.length;
    const end = target.selectionEnd ?? start;
    const { value: nextValue, cursor } = insertTextAtSelection(
      value,
      normalizePastedText(pasted),
      start,
      end,
    );
    onChange(nextValue);
    if (typeof window !== "undefined") {
      window.requestAnimationFrame(() => {
        localRef.current?.setSelectionRange(cursor, cursor);
      });
    }
  };

  const handleInsertQuoteBlock = () => {
    const target = localRef.current;
    const start = target?.selectionStart ?? value.length;
    const end = target?.selectionEnd ?? start;
    const next = wrapSelectionInMarkdownQuote(value, start, end);
    onChange(next.value);
    if (typeof window !== "undefined") {
      window.requestAnimationFrame(() => {
        localRef.current?.focus();
        localRef.current?.setSelectionRange(next.selectionStart, next.selectionEnd);
      });
    }
  };

  const quoteHint = insideOpenFence
    ? "Inside ``` quote block · Enter for new line · Ctrl+Enter to send"
    : "Enter to send · Shift+Enter for new line · ``` to quote";

  if (variant === "hero") {
    return (
      <div
        data-testid="soma-central-composer"
        className="w-full max-w-2xl rounded-3xl border border-cortex-border bg-cortex-surface p-3 shadow-[0_14px_36px_rgba(15,23,42,0.12)] transition-colors focus-within:border-cortex-primary/50 focus-within:ring-2 focus-within:ring-cortex-primary/15"
      >
        <textarea
          ref={assignRef}
          rows={3}
          value={value}
          onChange={(event) => {
            resetNavigation();
            onChange(event.target.value);
          }}
          onKeyDown={handleKeyDown}
          onPaste={handlePaste}
          placeholder={placeholder}
          autoFocus={autoFocus}
          disabled={disabled}
          aria-label={`Message ${assistantName}`}
          className="max-h-64 w-full resize-none overflow-y-auto bg-transparent px-2 py-1.5 text-base leading-relaxed text-cortex-text-main placeholder-cortex-text-muted/65 focus:outline-none disabled:opacity-50"
        />
        <div className="mt-2 flex flex-wrap items-center justify-between gap-2 border-t border-cortex-border/60 pt-2.5">
          <div className="flex items-center gap-2">
            <button
              type="button"
              data-testid="soma-insert-quote-block-btn"
              onClick={handleInsertQuoteBlock}
              disabled={disabled}
              aria-label="Quote text"
              title="Insert or wrap selection in a markdown quote block (```)"
              className="inline-flex h-7 items-center gap-1 rounded-lg border border-cortex-border/80 bg-cortex-bg/70 px-2 text-[11px] font-medium text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-primary disabled:opacity-50"
            >
              <Code2 className="h-3.5 w-3.5" />
              <span>Quote text</span>
            </button>
            {quotedBlockCount > 0 ? (
              <span
                data-testid="soma-quoted-block-indicator"
                className="rounded-full border border-cortex-primary/30 bg-cortex-primary/10 px-2 py-0.5 text-[10px] font-mono text-cortex-primary"
              >
                {quotedBlockCount} quoted {quotedBlockCount === 1 ? "block" : "blocks"}
              </span>
            ) : (
              <span className="hidden px-1 text-[11px] text-cortex-text-muted/80 sm:inline">
                {quoteHint}
              </span>
            )}
          </div>
          <div className="flex items-center gap-2">
            {showQueueAction && !loading && onQueue ? (
              <button
                type="button"
                data-testid="soma-queue-prompt-btn"
                onClick={queueWithHistory}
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
              onClick={submitWithHistory}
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
    <div className="space-y-1.5">
      <div className="flex items-end gap-2">
        <textarea
          ref={assignRef}
          rows={1}
          value={value}
          onChange={(event) => {
            resetNavigation();
            onChange(event.target.value);
          }}
          onKeyDown={handleKeyDown}
          onPaste={handlePaste}
          placeholder={loading ? "Type another work prompt to stack into Soma's queue..." : placeholder}
          autoFocus={autoFocus}
          disabled={disabled}
          aria-label={`Message ${assistantName}`}
          className="min-h-[40px] max-h-48 flex-1 resize-none overflow-y-auto rounded-xl border border-cortex-border bg-cortex-bg px-3.5 py-2 text-sm leading-relaxed text-cortex-text-main placeholder-cortex-text-muted/60 focus:border-cortex-primary focus:outline-none focus:ring-1 focus:ring-cortex-primary/30 disabled:opacity-50"
        />
        <button
          type="button"
          data-testid="soma-insert-quote-block-btn"
          onClick={handleInsertQuoteBlock}
          disabled={disabled}
          aria-label="Quote text"
          title="Insert or wrap selection in a markdown quote block (```)"
          className="flex h-10 items-center justify-center gap-1 rounded-xl border border-cortex-border bg-cortex-bg px-2.5 text-[11px] font-medium text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-primary disabled:opacity-50"
        >
          <Code2 className="h-3.5 w-3.5" />
          <span className="hidden sm:inline">Quote</span>
        </button>
        {!loading && onQueue && showQueueAction ? (
          <button
            type="button"
            data-testid="soma-queue-prompt-btn"
            onClick={queueWithHistory}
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
          onClick={submitWithHistory}
          disabled={disabled || !value.trim()}
          title={loading ? "Queue work prompt for Soma to review next" : "Send to Soma"}
          className="flex h-10 min-w-10 items-center justify-center gap-1.5 rounded-xl bg-cortex-primary px-3 text-xs font-semibold text-cortex-bg transition-colors hover:opacity-90 disabled:bg-cortex-border disabled:text-cortex-text-muted"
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
      {(quotedBlockCount > 0 || insideOpenFence) ? (
        <div className="flex items-center justify-between gap-2 px-1 text-[10px] font-mono text-cortex-text-muted">
          {quotedBlockCount > 0 ? (
            <span data-testid="soma-quoted-block-indicator" className="text-cortex-primary">
              {quotedBlockCount} quoted {quotedBlockCount === 1 ? "block" : "blocks"} ready
            </span>
          ) : (
            <span className="text-cortex-primary">Inside ``` quote block</span>
          )}
          <span>{quoteHint}</span>
        </div>
      ) : null}
    </div>
  );
}
