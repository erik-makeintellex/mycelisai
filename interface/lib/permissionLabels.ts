import type { ProposalData } from "@/store/useCortexStore";

export interface HumanPermission {
  id: string;
  label: string;
  description: string;
}

const PERMISSION_MAP: Record<string, { label: string; description: string }> = {
  write_file: {
    label: "Save workspace files",
    description: "Create or update files inside your workspace folder.",
  },
  file_output: {
    label: "Save workspace files",
    description: "Create or update files inside your workspace folder.",
  },
  read_file: {
    label: "Read workspace files",
    description: "Inspect existing files in your workspace.",
  },
  create_organization: {
    label: "Create an AI Organization",
    description: "Form a persistent workspace context with its own teams and defaults.",
  },
  create_team: {
    label: "Create a team",
    description: "Set up a specialist team for this goal.",
  },
  delegate: {
    label: "Assign work to a team",
    description: "Hand off and coordinate work with an active team.",
  },
  delegate_task: {
    label: "Assign work to a team",
    description: "Hand off and coordinate work with an active team.",
  },
  review: {
    label: "Coordinate team review",
    description: "Share work with a team or reviewer for verification.",
  },
  generate_blueprint: {
    label: "Draft a workflow plan",
    description: "Prepare a reusable multi-step plan before running.",
  },
  planning: {
    label: "Draft a workflow plan",
    description: "Prepare a structured plan for review.",
  },
  publish_signal: {
    label: "Send a team update",
    description: "Deliver a status update or result to connected teams.",
  },
  tool_execution: {
    label: "Send a team update",
    description: "Run a connected action or share an update with teams.",
  },
  broadcast: {
    label: "Message all active teams",
    description: "Send an announcement across all active teams.",
  },
  load_deployment_context: {
    label: "Update shared knowledge",
    description: "Store reference context for future conversations.",
  },
  promote_deployment_context: {
    label: "Promote approved knowledge",
    description: "Save verified context as shared company knowledge.",
  },
  learning: {
    label: "Update shared knowledge",
    description: "Record lessons or knowledge for future sessions.",
  },
  browser_research: {
    label: "Search the web",
    description: "Look up external information through configured search.",
  },
  web_search: {
    label: "Search the web",
    description: "Look up external information through configured search.",
  },
  api_data_access: {
    label: "Connect to an external service",
    description: "Access an external integration or API.",
  },
  media_output: {
    label: "Generate or save media",
    description: "Create images or save media to your workspace.",
  },
  media_generation: {
    label: "Generate or save media",
    description: "Create images or save media to your workspace.",
  },
  generate_image: {
    label: "Generate an image",
    description: "Create a new image using the configured media engine.",
  },
  save_cached_image: {
    label: "Save generated media",
    description: "Save a generated image into your workspace folder.",
  },
  local_command: {
    label: "Run an approved local check",
    description: "Run an allowlisted local diagnostic command.",
  },
  remote_node_execution: {
    label: "Run on a remote worker",
    description: "Dispatch work to a remote execution node.",
  },
  external_data_use: {
    label: "Use external service or data",
    description: "This action reaches an external system or data source.",
  },
};

const SCOPE_MAP: Record<string, string> = {
  "*": "Full workspace administration",
  "organizations:*": "Manage AI Organizations",
  "organizations:read": "View AI Organizations",
  "teams:*": "Manage teams",
  "teams:read": "View teams",
  "groups:*": "Manage collaboration groups",
  "groups:read": "View collaboration groups",
  "groups:write": "Manage collaboration groups",
  "chat:*": "Chat and coordinate with Soma",
  "artifacts:*": "Create and manage workspace files",
  "artifacts:read": "View workspace files",
  "memory:*": "Update saved memory",
  "memory:read": "Read saved memory",
  "runs:*": "Run and inspect workflows",
  "runs:read": "View workflow runs",
  "settings:read": "View workspace settings",
  "settings:write": "Update personal settings",
  "triggers:auto_execute": "Run automatic triggers without approval",
  "config:write": "Apply configuration changes",
};

const APPROVAL_REASON_MAP: Record<string, string> = {
  capability_risk: "Changes workspace or team state (capability risk)",
  external_data_use: "Uses an external service or data",
  cost: "May incur additional usage cost",
  cost_threshold: "May incur additional usage cost",
  escalation_preference: "Your review setting asks to confirm first",
  auto_approve: "Allowed automatically by your settings",
};

function fallbackHumanize(raw: string): string {
  const cleaned = raw.replace(/[:._-]+/g, " ").replace(/\s+/g, " ").trim();
  if (!cleaned) return "";
  return cleaned.charAt(0).toUpperCase() + cleaned.slice(1);
}

export function formatPermissionLabel(raw: string): string {
  const key = raw.trim().toLowerCase();
  if (!key) return "";
  return PERMISSION_MAP[key]?.label ?? SCOPE_MAP[key] ?? fallbackHumanize(key);
}

export function formatPermissionDescription(raw: string): string {
  const key = raw.trim().toLowerCase();
  return PERMISSION_MAP[key]?.description ?? formatPermissionLabel(key);
}

export function formatPermissionScope(scope: string): string {
  const key = scope.trim().toLowerCase();
  return SCOPE_MAP[key] ?? formatPermissionLabel(key);
}

export function formatApprovalReason(reason?: string): string {
  if (!reason?.trim()) return "";
  const key = reason.trim().toLowerCase();
  return APPROVAL_REASON_MAP[key] ?? fallbackHumanize(key);
}

export function extractProposalPermissions(proposal: ProposalData): HumanPermission[] {
  const rawKeys = [
    ...(proposal.capability_ids ?? []),
    ...(proposal.tools ?? []),
    ...(proposal.external_data_use ? ["external_data_use"] : []),
  ];
  const seenLabels = new Set<string>();
  const permissions: HumanPermission[] = [];

  for (const raw of rawKeys) {
    const key = raw.trim().toLowerCase();
    if (!key) continue;
    const label = formatPermissionLabel(key);
    if (!label || seenLabels.has(label)) continue;
    seenLabels.add(label);
    permissions.push({
      id: key,
      label,
      description: formatPermissionDescription(key),
    });
  }
  return permissions;
}
