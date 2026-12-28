import type { RunStatus } from "@/types/events";

/**
 * Normalizes backend or legacy spelling variants into a canonical V8.3 RunStatus.
 */
export function normalizeRunStatus(status?: string | null): RunStatus {
  switch ((status ?? "").trim().toLowerCase()) {
    case "pending":
      return "pending";
    case "running":
      return "running";
    case "input_required":
      return "input_required";
    case "auth_required":
      return "auth_required";
    case "completed":
      return "completed";
    case "failed":
      return "failed";
    case "canceled":
    case "cancelled":
      return "canceled";
    case "rejected":
      return "rejected";
    default:
      return "running";
  }
}

export function isPausedRunStatus(status?: string | null): boolean {
  const normalized = normalizeRunStatus(status);
  return normalized === "input_required" || normalized === "auth_required";
}

export function isActiveOrPausedRunStatus(status?: string | null): boolean {
  const normalized = normalizeRunStatus(status);
  return (
    normalized === "running" ||
    normalized === "input_required" ||
    normalized === "auth_required"
  );
}

export function formatRunStatusLabel(status?: string | null): string {
  switch (normalizeRunStatus(status)) {
    case "pending":
      return "Queued";
    case "running":
      return "Running";
    case "input_required":
      return "Needs decision";
    case "auth_required":
      return "Access required";
    case "completed":
      return "Completed";
    case "failed":
      return "Failed";
    case "canceled":
      return "Canceled";
    case "rejected":
      return "Declined";
  }
}

export function runStatusBadgeClass(status?: string | null): string {
  switch (normalizeRunStatus(status)) {
    case "completed":
      return "bg-cortex-success/15 text-cortex-success border-cortex-success/30";
    case "failed":
    case "rejected":
      return "bg-cortex-danger/15 text-cortex-danger border-cortex-danger/30";
    case "input_required":
    case "auth_required":
    case "canceled":
      return "bg-cortex-warning/15 text-cortex-warning border-cortex-warning/30";
    case "running":
      return "bg-cortex-primary/15 text-cortex-primary border-cortex-primary/30";
    default:
      return "bg-cortex-border/40 text-cortex-text-muted border-cortex-border";
  }
}

export function runStatusDotClass(status?: string | null): string {
  switch (normalizeRunStatus(status)) {
    case "completed":
      return "bg-cortex-success";
    case "failed":
    case "rejected":
      return "bg-cortex-danger";
    case "input_required":
    case "auth_required":
    case "canceled":
      return "bg-cortex-warning";
    case "running":
      return "bg-cortex-primary animate-pulse";
    default:
      return "bg-cortex-text-muted/40";
  }
}

export function runStatusTextClass(status?: string | null): string {
  switch (normalizeRunStatus(status)) {
    case "completed":
      return "text-cortex-success";
    case "failed":
    case "rejected":
      return "text-cortex-danger";
    case "input_required":
    case "auth_required":
    case "canceled":
      return "text-cortex-warning";
    case "running":
      return "text-cortex-primary";
    default:
      return "text-cortex-text-muted";
  }
}

/**
 * Infers the latest canonical RunStatus from chronological mission_events.
 */
export function inferRunStatusFromEvents(
  events: Array<{ event_type?: string }>,
): RunStatus {
  let lastHibernatedIdx = -1;
  let lastHydratedIdx = -1;
  let hasCompleted = false;
  let hasFailed = false;
  let hasCanceled = false;
  let hasRejected = false;

  events.forEach((ev, idx) => {
    switch (ev.event_type) {
      case "mission.completed":
        hasCompleted = true;
        break;
      case "mission.failed":
        hasFailed = true;
        break;
      case "mission.cancelled":
        hasCanceled = true;
        break;
      case "approval.denied":
        hasRejected = true;
        break;
      case "run.hibernated":
        lastHibernatedIdx = idx;
        break;
      case "run.hydrated":
        lastHydratedIdx = idx;
        break;
    }
  });

  if (hasCompleted) return "completed";
  if (hasFailed) return "failed";
  if (hasCanceled) return "canceled";
  if (hasRejected) return "rejected";
  if (lastHibernatedIdx > lastHydratedIdx) return "input_required";
  return "running";
}
