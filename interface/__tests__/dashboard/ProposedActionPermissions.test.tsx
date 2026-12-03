import React from "react";
import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import ProposedActionBlock from "@/components/dashboard/ProposedActionBlock";
import {
  extractProposalPermissions,
  formatApprovalReason,
  formatPermissionLabel,
  formatPermissionScope,
} from "@/lib/permissionLabels";
import { useCortexStore, type ChatMessage } from "@/store/useCortexStore";

describe("permissionLabels and ProposedActionBlock visual permissions", () => {
  it("translates programmatic tool, capability, reason, and scope identifiers to plain English", () => {
    expect(formatPermissionLabel("write_file")).toBe("Save workspace files");
    expect(formatPermissionLabel("file_output")).toBe("Save workspace files");
    expect(formatPermissionLabel("create_team")).toBe("Create a team");
    expect(formatPermissionLabel("publish_signal")).toBe("Send a team update");
    expect(formatPermissionScope("organizations:*")).toBe("Manage AI Organizations");
    expect(formatPermissionScope("triggers:auto_execute")).toBe("Run automatic triggers without approval");
    expect(formatApprovalReason("capability_risk")).toContain("Changes workspace or team state");
    expect(formatApprovalReason("external_data_use")).toBe("Uses an external service or data");
  });

  it("deduplicates overlapping tool and capability IDs into clean permission items", () => {
    const permissions = extractProposalPermissions({
      intent: "chat-action",
      teams: 1,
      agents: 1,
      tools: ["write_file", "create_team"],
      capability_ids: ["file_output"],
      external_data_use: true,
      risk_level: "medium",
      confirm_token: "ct-1",
      intent_proof_id: "ip-1",
    });

    expect(permissions.map((p) => p.label)).toEqual([
      "Save workspace files",
      "Create a team",
      "Use external service or data",
    ]);
  });

  it("renders a scannable plain-English permissions strip in Operator mode without raw codes or NATS jargon", () => {
    useCortexStore.setState({
      assistantName: "Soma",
      advancedMode: false,
      confirmProposal: vi.fn(),
      cancelProposal: vi.fn(),
    });

    const msg: ChatMessage = {
      role: "council",
      content: "Ready to proceed",
      mode: "proposal",
      source_node: "admin",
      proposal_status: "active",
      proposal: {
        intent: "chat-action",
        operator_summary: "Save the launch brief and set up the launch team.",
        expected_result: "Files will be saved and the team will be ready.",
        teams: 1,
        agents: 2,
        tools: ["write_file", "create_team"],
        capability_ids: ["file_output"],
        risk_level: "medium",
        confirm_token: "ct-2",
        intent_proof_id: "ip-2",
        approval_required: true,
        approval_reason: "capability_risk",
        bus_scope: "none",
      },
    };

    render(<ProposedActionBlock message={msg} simpleMode />);

    const strip = screen.getByTestId("proposal-permissions-list");
    expect(strip.textContent).toContain("Permissions requested");
    expect(strip.textContent).toContain("Save workspace files");
    expect(strip.textContent).toContain("Create a team");
    expect(strip.textContent).not.toContain("write_file");
    expect(strip.textContent).not.toContain("file_output");
    expect(screen.queryByText(/NATS connection/i)).toBeNull();
  });
});
