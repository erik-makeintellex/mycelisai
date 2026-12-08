import { councilLabel } from "@/lib/labels";
import type { SomaSuggestion } from "@/components/soma/SomaSuggestionBar";

export function teamSuggestions(teamName: string, _teamId?: string): SomaSuggestion[] {
    return [
        {
            label: "Plan & Execute Next Steps",
            detail: `Shape the execution plan and action matrix for ${teamName}.`,
            prompt: `Plan for team ${teamName} and execute next steps to produce its execution plan, action matrix, and handoff deliverable package.`,
        },
        {
            label: "Build Interacting Companion App",
            detail: `Have another team build an app that interacts with ${teamName}.`,
            prompt: `Have a second team build a companion application that interacts with ${teamName} and connect their live outputs.`,
        },
        {
            label: "Review state",
            detail: `Check ${teamName} progress and current risk.`,
            prompt: `Review the current state of ${teamName}`,
        },
        {
            label: "Create deliverable",
            detail: `Draft an output with ${teamName} and store it visibly.`,
            prompt: `Work with ${teamName} to produce a concise brief we can review and keep in the workspace.`,
        },
        {
            label: "Check readiness",
            detail: `Verify ${teamName} agents, tools, and inputs.`,
            prompt: `Check whether ${teamName} has the agents, tools, and inputs needed for its next run.`,
        },
    ];
}

export function buildTeamActionPrefillPrompt(searchParams: URLSearchParams): string {
    const directPrompt = searchParams.get("prompt")?.trim();
    if (directPrompt) {
        return directPrompt;
    }
    const chainChannel = searchParams.get("chain_channel")?.trim();
    if (chainChannel) {
        const subjectMatch = /^swarm\.team\.([^.]+)\./i.exec(chainChannel);
        const sourceLabel = subjectMatch
            ? subjectMatch[1]
                .split(/[-_]+/)
                .filter(Boolean)
                .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
                .join(" ")
            : chainChannel;
        return `Chain the verified output from ${sourceLabel} into a downstream team to generate the next deliverable package.`;
    }
    const teamAction = searchParams.get("team_action")?.trim();
    if (teamAction === "add_mcp") {
        const teamId = searchParams.get("team_id")?.trim() || "mission-delivery-team";
        const teamName = searchParams.get("team_name")?.trim() || teamId;
        const mcpId = searchParams.get("mcp_id")?.trim() || "filesystem";
        const mcpTitle = searchParams.get("mcp_title")?.trim() || mcpId;
        const mcpGroup = searchParams.get("mcp_group")?.trim() === "custom" ? "custom" : "standard";
        const groupLabel = mcpGroup === "custom" ? "Custom Developed MCP" : "Standard Deployment MCP";
        return `Add ${groupLabel} ${mcpTitle} to team ${teamName} as an MCP addition and generate its deployment binding manifest.`;
    }
    if (teamAction === "companion_app") {
        const teamId = searchParams.get("team_id")?.trim() || "primary-core-app-team";
        const teamName = searchParams.get("team_name")?.trim() || teamId;
        return `Have a second team build a companion application that interacts with ${teamName} and connect their live outputs.`;
    }
    if (teamAction === "start_team") {
        const goal = searchParams.get("goal")?.trim() || "research current market priorities and produce a team execution plan, action matrix, and handoff package";
        return `Put a team together to ${goal}.`;
    }
    if (teamAction === "plan_execute" || (teamAction && searchParams.get("team_id")?.trim())) {
        const teamId = searchParams.get("team_id")?.trim() || "mission-delivery-team";
        const teamName = searchParams.get("team_name")?.trim() || teamId;
        return `Plan for team ${teamName} and execute next steps to produce its execution plan, action matrix, and handoff deliverable package.`;
    }
    return "";
}

export function somaPlaceholder({
    assistantName,
    broadcastMode,
    currentTeamName,
    directTarget,
    showAdvancedRouting,
    simpleMode,
}: {
    assistantName: string;
    broadcastMode: boolean;
    currentTeamName?: string;
    directTarget: string | null;
    showAdvancedRouting: boolean;
    simpleMode: boolean;
}): string {
    if (showAdvancedRouting && broadcastMode) {
        return "Broadcast to all teams...";
    }
    if (showAdvancedRouting && directTarget) {
        return `Direct to ${councilLabel(directTarget, assistantName).name}...`;
    }
    if (currentTeamName?.trim()) {
        return `Direct the ${currentTeamName} workspace — Ask ${assistantName} about ${currentTeamName}...`;
    }
    if (simpleMode) {
        return `Describe the outcome you need from ${assistantName} — or tell ${assistantName} what you want to plan, review, create, or execute`;
    }
    return `Describe the outcome you need from ${assistantName} — Ask ${assistantName}... (or /all to broadcast)`;
}
