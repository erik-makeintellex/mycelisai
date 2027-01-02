"use client";

import React, { useEffect } from "react";
import dynamic from "next/dynamic";
import { ZoneA } from "./ZoneA_Rail";
import { ZoneB } from "./ZoneB_Workspace";
import DegradedModeBanner from "@/components/dashboard/DegradedModeBanner";
import SignalDetailDrawer from "@/components/stream/SignalDetailDrawer";
import { useCortexStore } from "@/store/useCortexStore";
import { ThemeSync } from "@/components/shell/ThemeSync";
import {
    MYCELIS_COPYRIGHT,
    MYCELIS_LICENSE_SPDX,
    MYCELIS_LICENSE_URL,
    getMycelisSourceUrl,
} from "@/lib/license";

const StatusDrawer = dynamic(() => import("@/components/dashboard/StatusDrawer"), { ssr: false });

interface ShellLayoutProps {
    children?: React.ReactNode;
}

export function ShellLayout({ children }: ShellLayoutProps) {
    const fetchServicesStatus = useCortexStore((s) => s.fetchServicesStatus);
    const fetchUserSettings = useCortexStore((s) => s.fetchUserSettings);
    const initializeStream = useCortexStore((s) => s.initializeStream);
    const restorePersistedClientState = useCortexStore((s) => s.restorePersistedClientState);
    const isStatusDrawerOpen = useCortexStore((s) => s.isStatusDrawerOpen);

    useEffect(() => {
        restorePersistedClientState();
    }, [restorePersistedClientState]);

    useEffect(() => {
        fetchUserSettings();
        fetchServicesStatus();
        initializeStream();
        const interval = setInterval(() => {
            if (typeof document !== "undefined" && document.visibilityState === "hidden") {
                return;
            }
            fetchServicesStatus();
        }, 20000);
        return () => clearInterval(interval);
    }, [fetchServicesStatus, fetchUserSettings, initializeStream]);

    return (
        <div className="flex h-screen w-screen overflow-hidden bg-cortex-bg text-cortex-text-main font-sans selection:bg-cortex-primary/30 selection:text-white">
            <ThemeSync />

            {/* ZONE A: Rail (Navigation & Vitals) */}
            <ZoneA />

            {/* CENTER STAGE */}
            <div className="flex-1 flex flex-col min-w-0 bg-cortex-bg relative">
                <DegradedModeBanner />

                {/* ZONE B: Workspace (The Canvas) */}
                <ZoneB>
                    {children}
                </ZoneB>

                <footer
                    data-testid="shell-license-footer"
                    className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 border-t border-cortex-border/50 bg-cortex-bg px-4 py-1.5 text-[11px] text-cortex-text-muted/80"
                >
                    <span>{MYCELIS_COPYRIGHT} · Free software without warranty</span>
                    <span className="flex items-center gap-2">
                        <a
                            href={MYCELIS_LICENSE_URL}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="hover:text-cortex-primary hover:underline"
                        >
                            {MYCELIS_LICENSE_SPDX}
                        </a>
                        <span aria-hidden="true">·</span>
                        <a
                            href={getMycelisSourceUrl()}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="hover:text-cortex-primary hover:underline"
                        >
                            Source code
                        </a>
                    </span>
                </footer>

                <SignalDetailDrawer />
            </div>

            {isStatusDrawerOpen ? <StatusDrawer /> : null}

        </div>
    );
}
