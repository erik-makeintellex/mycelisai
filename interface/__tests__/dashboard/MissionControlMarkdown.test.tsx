import React from "react";
import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import MissionControlMessageBubble from "@/components/dashboard/MissionControlMessageBubble";

vi.mock("@/store/useCortexStore", () => ({
  useCortexStore: (selector: (state: Record<string, unknown>) => unknown) =>
    selector({
      assistantName: "Soma",
      advancedMode: false,
      selectedTeamId: null,
      teamsDetail: [],
      setInspectedMessage: vi.fn(),
    }),
}));

describe("MissionControlMessageBubble user markdown quoting and copy", () => {
  it("renders user triple-backtick quoted blocks as formatted pre/code blocks with a copy button", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.assign(navigator, { clipboard: { writeText } });

    render(
      <MissionControlMessageBubble
        simpleMode
        msg={{
          role: "user",
          content: "Please review this snippet:\n```\nkey: value\nnext: item\n```",
        }}
      />,
    );

    const pre = document.querySelector("pre");
    expect(pre).not.toBeNull();
    expect(pre?.textContent).toContain("key: value");
    expect(pre?.textContent).toContain("next: item");

    fireEvent.click(screen.getByTestId("markdown-copy-block-btn"));
    await waitFor(() => {
      expect(writeText).toHaveBeenCalledWith("key: value\nnext: item");
    });
  });

  it("preserves multi-line plain pasted user text with whitespace-pre-wrap", () => {
    const { container } = render(
      <MissionControlMessageBubble
        simpleMode
        msg={{
          role: "user",
          content: "First line\nSecond line\nThird line",
        }}
      />,
    );

    const preWrap = container.querySelector(".whitespace-pre-wrap");
    expect(preWrap).not.toBeNull();
    expect(preWrap?.textContent).toBe("First line\nSecond line\nThird line");
  });
});
