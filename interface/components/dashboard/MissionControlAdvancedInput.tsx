"use client";

import { Code2, Layers, Send } from "lucide-react";
import type React from "react";
import { useEffect, useRef } from "react";
import {
  countQuotedMarkdownBlocks,
  insertTextAtSelection,
  isCursorInsideOpenFence,
  normalizePastedText,
  syncTextareaHeight,
  wrapSelectionInMarkdownQuote,
} from "@/components/soma/intentInputFormatting";
import { usePromptHistory } from "@/components/soma/usePromptHistory";

export function MissionControlAdvancedInput({
  value,
  autoFocus,
  broadcastMode,
  isLoading,
  placeholder,
  inputRef,
  onChange,
  onSubmit,
  onQueue,
  history,
}: {
  value: string;
  autoFocus?: boolean;
  broadcastMode: boolean;
  isLoading: boolean;
  placeholder: string;
  inputRef: React.RefObject<HTMLInputElement | HTMLTextAreaElement | null>;
  onChange: (value: string) => void;
  onSubmit: () => void;
  onQueue?: () => void;
  history?: string[];
}) {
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
    inputRef.current = node;
  };

  useEffect(() => {
    syncTextareaHeight(localRef.current, 192);
  }, [value]);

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
          autoFocus={autoFocus}
          placeholder={isLoading ? "Stack another work prompt into Soma's queue..." : placeholder}
          className={`min-h-[40px] max-h-48 flex-1 resize-none overflow-y-auto rounded-lg border bg-cortex-bg px-3 py-2 text-sm font-mono leading-relaxed text-cortex-text-main placeholder-cortex-text-muted/60 focus:outline-none focus:ring-1 ${
            broadcastMode
              ? "border-cortex-warning/40 focus:border-cortex-warning focus:ring-cortex-warning/30"
              : "border-cortex-border focus:border-cortex-primary focus:ring-cortex-primary/30"
          }`}
        />
        <button
          type="button"
          data-testid="soma-insert-quote-block-btn"
          onClick={handleInsertQuoteBlock}
          title="Insert or wrap selection in a markdown quote block (```)"
          className="flex h-10 items-center justify-center gap-1 rounded-lg border border-cortex-border bg-cortex-bg px-2.5 text-[11px] font-mono text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-primary"
        >
          <Code2 className="h-3.5 w-3.5" />
          <span className="hidden sm:inline">```</span>
        </button>
        {!isLoading && onQueue && (
          <button
            type="button"
            data-testid="soma-queue-prompt-btn"
            onClick={queueWithHistory}
            disabled={!value.trim()}
            title="Stack work prompt into Soma's queue"
            className="flex h-10 items-center justify-center gap-1 rounded-lg border border-cortex-primary/30 bg-cortex-primary/10 px-2.5 text-xs font-mono text-cortex-primary transition-colors hover:bg-cortex-primary/20 disabled:border-cortex-border disabled:bg-cortex-bg disabled:text-cortex-text-muted"
          >
            <Layers className="h-3.5 w-3.5" />
            <span>+ Queue</span>
          </button>
        )}
        <button
          type="button"
          onClick={submitWithHistory}
          disabled={!value.trim()}
          className={`flex h-10 min-w-10 items-center justify-center gap-1.5 rounded-lg px-3 text-xs font-mono text-cortex-bg transition-colors disabled:bg-cortex-border disabled:text-cortex-text-muted ${
            broadcastMode
              ? "bg-cortex-warning hover:bg-cortex-warning/80"
              : "bg-cortex-primary hover:bg-cortex-primary/80"
          }`}
        >
          {isLoading ? (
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
            <span className="text-cortex-primary">Inside ``` quote block · Ctrl+Enter to send</span>
          )}
          <span>Shift+Enter for new line</span>
        </div>
      ) : null}
    </div>
  );
}
