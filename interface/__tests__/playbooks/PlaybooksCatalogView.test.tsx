import { describe, it, expect, vi, beforeEach } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";

const mockPush = vi.fn();
vi.mock("next/navigation", () => ({
  useRouter: () => ({
    push: mockPush,
    replace: vi.fn(),
    back: vi.fn(),
    prefetch: vi.fn(),
  }),
}));

import PlaybooksCatalogView from "@/components/playbooks/PlaybooksCatalogView";
import { SomaSuggestionBar } from "@/components/soma/SomaSuggestionBar";

describe("PlaybooksCatalogView and clean SomaSuggestionBar", () => {
  beforeEach(() => {
    mockPush.mockClear();
  });

  it("keeps SomaSuggestionBar focused on quiet optional directions without inline deliverable or playbook grids", () => {
    const onSelect = vi.fn();
    render(<SomaSuggestionBar onSelect={onSelect} />);

    expect(screen.getByText("Optional directions")).toBeDefined();
    expect(screen.getByTestId("soma-open-playbooks-link").getAttribute("href")).toBe("/playbooks");
    expect(screen.queryByTestId("deliverable-starter-0")).toBeNull();
    expect(screen.queryByTestId("orchestration-playbook-starter-0")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: /Plan something/i }));
    expect(onSelect).toHaveBeenCalledTimes(1);
  });

  it("renders deliverable starters and orchestration playbooks in the dedicated /playbooks view and launches into Soma", () => {
    render(<PlaybooksCatalogView />);

    expect(screen.getByTestId("playbooks-deliverables-section")).toBeDefined();
    expect(screen.getByTestId("playbooks-orchestration-section")).toBeDefined();
    expect(screen.getByTestId("deliverable-starter-0")).toBeDefined();
    expect(screen.getByTestId("orchestration-playbook-starter-0")).toBeDefined();

    fireEvent.click(screen.getByTestId("playbooks-filter-orchestration"));
    expect(screen.queryByTestId("playbooks-deliverables-section")).toBeNull();
    expect(screen.getByTestId("playbooks-orchestration-section")).toBeDefined();

    fireEvent.click(screen.getByTestId("playbooks-filter-deliverables"));
    expect(screen.getByTestId("playbooks-deliverables-section")).toBeDefined();
    expect(screen.queryByTestId("playbooks-orchestration-section")).toBeNull();

    fireEvent.click(screen.getByTestId("deliverable-starter-0"));
    expect(mockPush).toHaveBeenCalledWith(
      expect.stringContaining("/dashboard?prompt=Create%20marketing%20documentation"),
    );
  });
});
