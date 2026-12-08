"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { Building2, Check, ChevronDown, Globe, Plus, X } from "lucide-react";
import { extractApiData } from "@/lib/apiContracts";
import {
  clearLastOrganization,
  readLastOrganization,
  rememberLastOrganization,
  subscribeLastOrganizationChange,
} from "@/lib/lastOrganization";
import type { OrganizationSummary } from "@/lib/organizations";
import CreateOrganizationEntry from "@/components/organizations/CreateOrganizationEntry";

function isDiagnosticOrg(org: OrganizationSummary): boolean {
  return /^(qa scenario|qa|testing setup)\b/i.test(org.name.trim())
    || /live governance verification|ui verification|qa_browser_/i.test(org.purpose.trim());
}

export function OrganizationContextSelector({
  activeOrganizationId,
  activeOrganizationName,
}: {
  activeOrganizationId?: string;
  activeOrganizationName?: string | null;
}) {
  const router = useRouter();
  const containerRef = useRef<HTMLDivElement>(null);
  const [menuOpen, setMenuOpen] = useState(false);
  const [setupOpen, setSetupOpen] = useState(false);
  const [lastOrg, setLastOrg] = useState<{ id: string; name: string } | null>(null);
  const [orgs, setOrgs] = useState<OrganizationSummary[]>([]);
  const [loadedOrgs, setLoadedOrgs] = useState(false);

  useEffect(() => {
    setLastOrg(readLastOrganization());
    return subscribeLastOrganizationChange((org) => setLastOrg(org));
  }, []);

  useEffect(() => {
    if (typeof window !== "undefined" && window.location.hash === "#dashboard-organization-setup") {
      setSetupOpen(true);
    }
  }, []);

  useEffect(() => {
    if (!menuOpen || loadedOrgs) return;
    let cancelled = false;
    Promise.resolve(fetch("/api/v1/organizations?view=summary", { cache: "no-store" }))
      .then((res) => (res && res.ok ? res.json() : null))
      .then((payload) => {
        if (cancelled || !payload) return;
        const list = extractApiData<OrganizationSummary[]>(payload) ?? [];
        setOrgs(list.filter((item) => !isDiagnosticOrg(item)));
        setLoadedOrgs(true);
      })
      .catch(() => {
        if (!cancelled) setLoadedOrgs(true);
      });
    return () => {
      cancelled = true;
    };
  }, [menuOpen, loadedOrgs]);

  useEffect(() => {
    if (!menuOpen) return;
    const onPointerDown = (event: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setMenuOpen(false);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setMenuOpen(false);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [menuOpen]);

  useEffect(() => {
    if (!setupOpen) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setSetupOpen(false);
    };
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [setupOpen]);

  const currentLabel = activeOrganizationName || lastOrg?.name || "Soma Workspace";
  const isGlobal = !activeOrganizationId && !lastOrg;

  const selectGlobal = () => {
    clearLastOrganization();
    setMenuOpen(false);
    router.push("/dashboard");
  };

  const selectOrg = (org: { id: string; name: string }) => {
    rememberLastOrganization({ id: org.id, name: org.name });
    setMenuOpen(false);
    router.push(`/organizations/${org.id}`);
  };

  const openSetup = () => {
    setMenuOpen(false);
    setSetupOpen(true);
  };

  const mergedOrgs: Array<{ id: string; name: string }> = [...orgs];
  if (lastOrg && !mergedOrgs.some((o) => o.id === lastOrg.id)) {
    mergedOrgs.unshift(lastOrg);
  }

  return (
    <>
      <div ref={containerRef} className="relative" data-testid="organization-context-selector">
        <button
          type="button"
          data-testid="organization-context-trigger"
          aria-haspopup="menu"
          aria-expanded={menuOpen}
          onClick={() => setMenuOpen((prev) => !prev)}
          className="inline-flex items-center gap-2 rounded-full border border-cortex-border/80 bg-cortex-bg/80 px-3 py-1.5 text-xs font-medium text-cortex-text-main transition-colors hover:border-cortex-primary/40 hover:bg-cortex-surface"
        >
          {isGlobal ? (
            <Globe className="h-3.5 w-3.5 text-cortex-primary" />
          ) : (
            <Building2 className="h-3.5 w-3.5 text-cortex-primary" />
          )}
          <span className="max-w-[180px] truncate">{currentLabel}</span>
          <ChevronDown className={`h-3.5 w-3.5 text-cortex-text-muted transition-transform ${menuOpen ? "rotate-180" : ""}`} />
        </button>

        {menuOpen ? (
          <div
            role="menu"
            data-testid="organization-context-menu"
            className="absolute left-0 top-full z-40 mt-2 w-72 rounded-2xl border border-cortex-border bg-cortex-surface p-2 shadow-xl"
          >
            <div className="px-2.5 py-1.5 text-[10px] font-mono uppercase tracking-[0.18em] text-cortex-text-muted">
              Context
            </div>
            <button
              type="button"
              role="menuitem"
              data-testid="org-context-global-option"
              onClick={selectGlobal}
              className="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-xs font-medium text-cortex-text-main transition-colors hover:bg-cortex-bg"
            >
              <span className="flex items-center gap-2">
                <Globe className="h-3.5 w-3.5 text-cortex-primary" />
                <span>Soma Workspace</span>
              </span>
              {isGlobal ? <Check className="h-3.5 w-3.5 text-cortex-primary" /> : null}
            </button>

            {mergedOrgs.length > 0 ? (
              <div className="mt-1.5 border-t border-cortex-border/70 pt-1.5">
                <div className="px-2.5 py-1 text-[10px] font-mono uppercase tracking-[0.18em] text-cortex-text-muted">
                  AI Organizations
                </div>
                <div className="max-h-48 space-y-0.5 overflow-y-auto">
                  {mergedOrgs.map((org) => {
                    const active = activeOrganizationId === org.id || (!activeOrganizationId && lastOrg?.id === org.id);
                    return (
                      <button
                        key={org.id}
                        type="button"
                        role="menuitem"
                        onClick={() => selectOrg(org)}
                        className="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-xs font-medium text-cortex-text-main transition-colors hover:bg-cortex-bg"
                      >
                        <span className="flex min-w-0 items-center gap-2">
                          <Building2 className="h-3.5 w-3.5 flex-shrink-0 text-cortex-text-muted" />
                          <span className="truncate">{org.name}</span>
                        </span>
                        {active ? <Check className="h-3.5 w-3.5 flex-shrink-0 text-cortex-primary" /> : null}
                      </button>
                    );
                  })}
                </div>
              </div>
            ) : null}

            <div className="mt-1.5 border-t border-cortex-border/70 pt-1.5">
              <button
                type="button"
                role="menuitem"
                data-testid="org-selector-create-btn"
                onClick={openSetup}
                className="flex w-full items-center gap-2 rounded-xl px-2.5 py-2 text-left text-xs font-medium text-cortex-primary transition-colors hover:bg-cortex-primary/10"
              >
                <Plus className="h-3.5 w-3.5" />
                <span>New AI Organization…</span>
              </button>
              <p className="px-2.5 pb-1 pt-1 text-[11px] leading-4 text-cortex-text-muted">
                Soma can also propose forming an organization naturally as your work grows.
              </p>
            </div>
          </div>
        ) : null}
      </div>

      {setupOpen ? (
        <div
          role="dialog"
          aria-modal="true"
          aria-label="AI Organization Setup"
          data-testid="organization-setup-modal"
          onClick={(event) => {
            if (event.target === event.currentTarget) {
              setSetupOpen(false);
            }
          }}
          className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/50 p-4 backdrop-blur-sm md:p-8"
        >
          <div className="relative w-full max-w-5xl rounded-3xl border border-cortex-border bg-cortex-bg p-5 shadow-2xl">
            <div className="mb-4 flex items-center justify-between gap-3 border-b border-cortex-border pb-3">
              <div>
                <p className="text-[11px] font-mono uppercase tracking-[0.18em] text-cortex-primary">
                  Organizational Context
                </p>
                <p className="text-sm text-cortex-text-muted">
                  Create or reopen a durable AI Organization context when needed.
                </p>
              </div>
              <button
                type="button"
                data-testid="organization-setup-close-btn"
                onClick={() => setSetupOpen(false)}
                className="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-cortex-border bg-cortex-surface text-cortex-text-muted transition-colors hover:text-cortex-text-main"
                aria-label="Close organization setup"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <CreateOrganizationEntry />
          </div>
        </div>
      ) : null}
    </>
  );
}
