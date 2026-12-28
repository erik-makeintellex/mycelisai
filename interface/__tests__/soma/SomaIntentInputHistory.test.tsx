import React, { useState } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { SomaIntentInput } from "@/components/soma/SomaIntentInput";
import { useCortexStore } from "@/store/useCortexStore";

function ControlledComposer({ onSubmit = vi.fn() }: { onSubmit?: (sent: string) => void }) {
  const [value, setValue] = useState("");
  return (
    <SomaIntentInput
      value={value}
      placeholder="Message Soma"
      onChange={setValue}
      onSubmit={() => {
        onSubmit(value);
        setValue("");
      }}
    />
  );
}

describe("SomaIntentInput ArrowUp/ArrowDown prompt history", () => {
  beforeEach(() => {
    useCortexStore.setState({
      missionChat: [
        { role: "user", content: "first prompt" },
        { role: "council", content: "first reply" },
        { role: "user", content: "second prompt" },
        { role: "council", content: "second reply" },
      ],
    });
  });

  it("cycles backward with ArrowUp and restores draft with ArrowDown", () => {
    render(<ControlledComposer />);
    const input = screen.getByRole("textbox", { name: /message soma/i }) as HTMLTextAreaElement;

    fireEvent.change(input, { target: { value: "unsent draft" } });
    input.setSelectionRange(12, 12);

    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(input.value).toBe("second prompt");

    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(input.value).toBe("first prompt");

    // Staying at oldest entry clamps cleanly
    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(input.value).toBe("first prompt");

    // ArrowDown walks forward and restores the unsent draft
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input.value).toBe("second prompt");

    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input.value).toBe("unsent draft");
  });

  it("does not hijack ArrowUp when editing lower lines of a multi-line prompt", () => {
    render(<ControlledComposer />);
    const input = screen.getByRole("textbox", { name: /message soma/i }) as HTMLTextAreaElement;

    fireEvent.change(input, { target: { value: "line one\nline two" } });
    input.setSelectionRange(17, 17);

    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(input.value).toBe("line one\nline two");
  });

  it("recalls freshly submitted prompts immediately", () => {
    const onSubmit = vi.fn();
    render(<ControlledComposer onSubmit={onSubmit} />);
    const input = screen.getByRole("textbox", { name: /message soma/i }) as HTMLTextAreaElement;

    fireEvent.change(input, { target: { value: "what mcp are installed" } });
    fireEvent.keyDown(input, { key: "Enter" });
    expect(onSubmit).toHaveBeenCalledWith("what mcp are installed");
    expect(input.value).toBe("");

    fireEvent.keyDown(input, { key: "ArrowUp" });
    expect(input.value).toBe("what mcp are installed");
  });
});
