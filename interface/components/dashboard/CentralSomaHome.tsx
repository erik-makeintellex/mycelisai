"use client";

import { use, useEffect, useMemo, useState } from "react";
import dynamic from "next/dynamic";
import { readLastOrganization, subscribeLastOrganizationChange } from "@/lib/lastOrganization";
import { ActiveProjectBanner } from "@/components/projects/ActiveProjectBanner";
import { OrganizationContextSelector } from "@/components/soma/OrganizationContextSelector";
import { SomaOperatingSurface } from "@/components/soma/SomaOperatingSurface";
import { DEFAULT_SOMA_SUGGESTIONS } from "@/components/soma/somaCatalog";
import { useCortexStore } from "@/store/useCortexStore";

const QUIET_HOME_SUGGESTIONS = DEFAULT_SOMA_SUGGESTIONS.slice(0, 3);

const CentralActivityStream = dynamic(
    () => import("@/components/dashboard/CentralActivityStream"),
    { ssr: false },
);

type LastOrganization = {
    id: string;
    name: string;
};

export default function CentralSomaHome({
    requestedTeamIdPromise,
}: {
    requestedTeamIdPromise?: Promise<{ team_id?: string | string[] }>;
}) {
    const [lastOrganization, setLastOrganization] = useState<LastOrganization | null>(null);
    const fetchTeamsDetail = useCortexStore((s) => s.fetchTeamsDetail);
    const selectTeam = useCortexStore((s) => s.selectTeam);
    const teamsDetail = useCortexStore((s) => s.teamsDetail);
    const advancedMode = useCortexStore((s) => s.advancedMode);
    const resolvedSearchParams = requestedTeamIdPromise ? use(requestedTeamIdPromise) : undefined;
    const requestedTeamIdValue = resolvedSearchParams?.team_id;
    const requestedTeamId = Array.isArray(requestedTeamIdValue)
        ? requestedTeamIdValue[0]?.trim() ?? ""
        : requestedTeamIdValue?.trim() ?? "";

    useEffect(() => {
        setLastOrganization(readLastOrganization());
        return subscribeLastOrganizationChange((organization) => {
            setLastOrganization(organization);
        });
    }, []);

    useEffect(() => {
        if (!requestedTeamId) {
            return;
        }
        void fetchTeamsDetail().finally(() => {
            selectTeam(requestedTeamId);
        });
    }, [fetchTeamsDetail, requestedTeamId, selectTeam]);

    const focusedTeam = useMemo(
        () => (requestedTeamId ? teamsDetail.find((team) => team.id === requestedTeamId) ?? null : null),
        [requestedTeamId, teamsDetail],
    );

    return (
        <section className="space-y-4">
            <ActiveProjectBanner />
            <SomaOperatingSurface
                organizationName={lastOrganization?.name}
                activeMode={focusedTeam ? `Focused team: ${focusedTeam.name}` : null}
                focusedTeam={focusedTeam}
                suggestions={QUIET_HOME_SUGGESTIONS}
                contextSelector={
                    <OrganizationContextSelector
                        activeOrganizationId={lastOrganization?.id}
                        activeOrganizationName={lastOrganization?.name}
                    />
                }
            />

            {advancedMode ? <CentralActivityStream /> : null}
        </section>
    );
}
