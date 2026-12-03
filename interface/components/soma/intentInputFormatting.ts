export function normalizePastedText(raw: string): string {
  if (!raw.includes("\r")) return raw;
  return raw.replace(/\r\n/g, "\n").replace(/\r/g, "\n");
}

export function insertTextAtSelection(
  current: string,
  insertion: string,
  start: number,
  end: number,
): { value: string; cursor: number } {
  const safeStart = Math.max(0, Math.min(start, current.length));
  const safeEnd = Math.max(safeStart, Math.min(end, current.length));
  const next = current.slice(0, safeStart) + insertion + current.slice(safeEnd);
  return { value: next, cursor: safeStart + insertion.length };
}

function parseOpeningFenceLen(line: string): number {
  const trimmed = line.replace(/^ {0,3}/, "");
  const match = /^(`{3,})([^`]*)$/.exec(trimmed);
  return match ? match[1].length : 0;
}

function isClosingFenceLine(line: string, openLen: number): boolean {
  const trimmed = line.replace(/^ {0,3}/, "");
  const match = /^(`{3,})[ \t]*$/.exec(trimmed);
  return Boolean(match && match[1].length >= openLen);
}

export function isCursorInsideOpenFence(value: string, cursor: number): boolean {
  const prefix = normalizePastedText(value.slice(0, Math.max(0, cursor)));
  if (!prefix.includes("```")) return false;
  const lines = prefix.split("\n");
  let openLen = 0;
  for (const line of lines) {
    if (openLen === 0) {
      const nextLen = parseOpeningFenceLen(line);
      if (nextLen >= 3) openLen = nextLen;
    } else if (isClosingFenceLine(line, openLen)) {
      openLen = 0;
    }
  }
  return openLen >= 3;
}

export function countQuotedMarkdownBlocks(value: string): number {
  const normalized = normalizePastedText(value);
  if (!normalized.includes("```")) return 0;
  const lines = normalized.split("\n");
  let openLen = 0;
  let count = 0;
  for (const line of lines) {
    if (openLen === 0) {
      const nextLen = parseOpeningFenceLen(line);
      if (nextLen >= 3) openLen = nextLen;
    } else if (isClosingFenceLine(line, openLen)) {
      openLen = 0;
      count += 1;
    }
  }
  return count;
}

function chooseSafeFence(selected: string): string {
  const matches = selected.match(/`{3,}/g);
  if (!matches) return "```";
  const longest = matches.reduce((max, run) => Math.max(max, run.length), 3);
  return "`".repeat(longest + 1);
}

export function wrapSelectionInMarkdownQuote(
  value: string,
  start: number,
  end: number,
): { value: string; selectionStart: number; selectionEnd: number } {
  const safeStart = Math.max(0, Math.min(start, value.length));
  const safeEnd = Math.max(safeStart, Math.min(end, value.length));
  const before = value.slice(0, safeStart);
  const selected = normalizePastedText(value.slice(safeStart, safeEnd));
  const after = value.slice(safeEnd);

  const fence = chooseSafeFence(selected);
  const needsLeadingNewline = before.length > 0 && !before.endsWith("\n");
  const needsTrailingNewline = after.length > 0 && !after.startsWith("\n");
  const leading = needsLeadingNewline ? "\n" : "";
  const trailing = needsTrailingNewline ? "\n" : "";

  if (selected.length > 0) {
    const cleanSelected = selected.replace(/^\n+|\n+$/g, "");
    const block = `${leading}${fence}\n${cleanSelected}\n${fence}${trailing}`;
    const next = before + block + after;
    const caret = before.length + block.length;
    return { value: next, selectionStart: caret, selectionEnd: caret };
  }

  const opener = `${leading}${fence}\n`;
  const closer = `\n${fence}${trailing}`;
  const next = before + opener + closer + after;
  const caret = before.length + opener.length;
  return { value: next, selectionStart: caret, selectionEnd: caret };
}

export function syncTextareaHeight(el: HTMLTextAreaElement | null, maxHeightPx: number): void {
  if (!el || typeof window === "undefined") return;
  el.style.height = "auto";
  if (el.scrollHeight > 0) {
    el.style.height = `${Math.min(el.scrollHeight, maxHeightPx)}px`;
  }
}
