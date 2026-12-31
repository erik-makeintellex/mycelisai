"use client";

import type React from "react";
import { useRef } from "react";
import { useCortexStore } from "@/store/useCortexStore";

function dedupeConsecutive(items: string[]): string[] {
  const out: string[] = [];
  for (const raw of items) {
    const text = raw.trim();
    if (!text) continue;
    if (out.length === 0 || out[out.length - 1] !== text) {
      out.push(text);
    }
  }
  return out;
}

export function usePromptHistory({
  value,
  onChange,
  textareaRef,
  historyOverride,
}: {
  value: string;
  onChange: (next: string) => void;
  textareaRef: React.RefObject<HTMLTextAreaElement | null>;
  historyOverride?: string[];
}) {
  const missionChat = useCortexStore((s) => s.missionChat);
  const localSubmittedRef = useRef<string[]>([]);
  const historyIndexRef = useRef<number | null>(null);
  const draftRef = useRef<string>("");

  const getEntries = () => {
    if (historyOverride) {
      return dedupeConsecutive([...historyOverride, ...localSubmittedRef.current]);
    }
    const fromChat = missionChat
      .filter((msg) => msg.role === "user" && typeof msg.content === "string")
      .map((msg) => msg.content);
    return dedupeConsecutive([...fromChat, ...localSubmittedRef.current]);
  };

  const placeCursorAtEnd = (nextValue: string) => {
    if (typeof window === "undefined") return;
    window.requestAnimationFrame(() => {
      const node = textareaRef.current;
      if (!node) return;
      const end = nextValue.length;
      node.setSelectionRange(end, end);
    });
  };

  const resetNavigation = () => {
    historyIndexRef.current = null;
  };

  const recordSubmitted = (submitted: string) => {
    const trimmed = submitted.trim();
    if (trimmed) {
      localSubmittedRef.current = dedupeConsecutive([...localSubmittedRef.current, trimmed]);
    }
    historyIndexRef.current = null;
    draftRef.current = "";
  };

  const handleHistoryKeyDown = (event: React.KeyboardEvent<HTMLTextAreaElement>): boolean => {
    if (event.shiftKey || event.altKey || event.ctrlKey || event.metaKey) {
      return false;
    }
    if (event.key !== "ArrowUp" && event.key !== "ArrowDown") {
      return false;
    }
    const entries = getEntries();
    if (entries.length === 0) {
      return false;
    }

    const target = event.currentTarget;
    const start = target.selectionStart ?? value.length;
    const end = target.selectionEnd ?? start;
    if (start !== end) {
      return false;
    }

    if (event.key === "ArrowUp") {
      const onFirstLine = !value.slice(0, start).includes("\n");
      if (!onFirstLine) {
        return false;
      }
      event.preventDefault();
      if (historyIndexRef.current === null) {
        draftRef.current = value;
        historyIndexRef.current = entries.length - 1;
      } else if (historyIndexRef.current > 0) {
        historyIndexRef.current -= 1;
      }
      const recalled = entries[historyIndexRef.current];
      onChange(recalled);
      placeCursorAtEnd(recalled);
      return true;
    }

    // ArrowDown: only active once user has entered history via ArrowUp.
    if (historyIndexRef.current === null) {
      return false;
    }
    const onLastLine = !value.slice(end).includes("\n");
    if (!onLastLine) {
      return false;
    }
    event.preventDefault();
    if (historyIndexRef.current < entries.length - 1) {
      historyIndexRef.current += 1;
      const recalled = entries[historyIndexRef.current];
      onChange(recalled);
      placeCursorAtEnd(recalled);
    } else {
      historyIndexRef.current = null;
      const restored = draftRef.current;
      onChange(restored);
      placeCursorAtEnd(restored);
    }
    return true;
  };

  return {
    handleHistoryKeyDown,
    resetNavigation,
    recordSubmitted,
  };
}
