export const AGENT_ROLE_LABELS: Record<string, string> = {
    cognitive: 'Reasoning',
    sensory: 'Inputs',
    actuation: 'Actions',
    ledger: 'Memory',
};

export function formatAgentRoleLabel(role: string): string {
    return AGENT_ROLE_LABELS[role] ?? role;
}
