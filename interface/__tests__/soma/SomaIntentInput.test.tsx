import React, { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { SomaIntentInput } from "@/components/soma/SomaIntentInput";
import { MissionControlAdvancedInput } from "@/components/dashboard/MissionControlAdvancedInput";

function ControlledSomaInput({
  variant,
  initialValue = "",
  onSubmit = vi.fn(),
}: {
  variant: "hero" | "docked";
  initialValue?: string;
  onSubmit?: () => void;
}) {
  const [value, setValue] = useState(initialValue);
  return (
    <SomaIntentInput
      variant={variant}
      value={value}
      onChange={setValue}
      onSubmit={onSubmit}
      placeholder="Describe what you need"
    />
  );
}

describe("SomaIntentInput copy-paste and markdown triple-backtick quoting", () => {
  it("preserves multi-line CRLF clipboard paste cleanly in docked mode", () => {
    render(<ControlledSomaInput variant="docked" initialValue={"Review this:\n"} />);
    const textarea = screen.getByPlaceholderText("Describe what you need") as HTMLTextAreaElement;
    textarea.setSelectionRange(textarea.value.length, textarea.value.length);

    fireEvent.paste(textarea, {
      clipboardData: {
        getData: () => "line 1\r\nline 2\r\nline 3",
      },
    });

    expect(textarea.value).toBe("Review this:\nline 1\nline 2\nline 3");
  });

  it("wraps selected text in triple-backtick markdown quotes and handles nested backticks", () => {
    render(<ControlledSomaInput variant="hero" initialValue="Check: hello world" />);
    const textarea = screen.getByPlaceholderText("Describe what you need") as HTMLTextAreaElement;
    textarea.setSelectionRange(7, 18);

    fireEvent.click(screen.getByTestId("soma-insert-quote-block-btn"));

    expect(screen.getByTestId("soma-insert-quote-block-btn").textContent).toContain("Quote text");
    expect(textarea.value).toBe("Check: \n```\nhello world\n```");
    expect(screen.getByTestId("soma-quoted-block-indicator").textContent).toContain("1 quoted block");
  });

  it("uses semantic high-contrast foreground text on the docked primary submit button", () => {
    render(<ControlledSomaInput variant="docked" initialValue="Hello Soma" />);
    const sendBtn = screen.getByTestId("soma-send-btn");
    expect(sendBtn.className).toContain("text-cortex-bg");
    expect(sendBtn.className).not.toContain("text-white");
  });

  it("uses a 4-backtick fence when selected content already contains triple backticks", () => {
    const inner = "```go\nfmt.Println(1)\n```";
    render(<ControlledSomaInput variant="hero" initialValue={inner} />);
    const textarea = screen.getByPlaceholderText("Describe what you need") as HTMLTextAreaElement;
    textarea.setSelectionRange(0, inner.length);

    fireEvent.click(screen.getByTestId("soma-insert-quote-block-btn"));

    expect(textarea.value).toBe("````\n```go\nfmt.Println(1)\n```\n````");
    expect(screen.getByTestId("soma-quoted-block-indicator").textContent).toContain("1 quoted block");
  });

  it("does not submit on Enter inside an unclosed triple-backtick block, but submits after closing or with Ctrl+Enter", () => {
    const onSubmit = vi.fn();
    render(<ControlledSomaInput variant="docked" initialValue={"Inspect:\n```json\n{\"ok\":true}"} onSubmit={onSubmit} />);
    const textarea = screen.getByPlaceholderText("Describe what you need") as HTMLTextAreaElement;
    textarea.setSelectionRange(textarea.value.length, textarea.value.length);

    fireEvent.keyDown(textarea, { key: "Enter" });
    expect(onSubmit).not.toHaveBeenCalled();

    fireEvent.keyDown(textarea, { key: "Enter", ctrlKey: true });
    expect(onSubmit).toHaveBeenCalledTimes(1);

    fireEvent.change(textarea, { target: { value: "Inspect:\n```json\n{\"ok\":true}\n```" } });
    textarea.setSelectionRange(textarea.value.length, textarea.value.length);
    fireEvent.keyDown(textarea, { key: "Enter" });
    expect(onSubmit).toHaveBeenCalledTimes(2);
  });

  it("supports multi-line paste and quote block insertion in MissionControlAdvancedInput", () => {
    const onSubmit = vi.fn();
    function Wrapper() {
      const [value, setValue] = useState("");
      const ref = React.useRef<HTMLInputElement | HTMLTextAreaElement | null>(null);
      return (
        <MissionControlAdvancedInput
          value={value}
          onChange={setValue}
          onSubmit={onSubmit}
          inputRef={ref}
          broadcastMode={false}
          isLoading={false}
          placeholder="Ask Soma"
        />
      );
    }
    render(<Wrapper />);
    const textarea = screen.getByPlaceholderText("Ask Soma") as HTMLTextAreaElement;
    fireEvent.paste(textarea, {
      clipboardData: { getData: () => "```\nalpha\r\nbeta\n```" },
    });
    expect(textarea.value).toBe("```\nalpha\nbeta\n```");
    expect(screen.getByTestId("soma-quoted-block-indicator").textContent).toContain("1 quoted block");
  });
});
