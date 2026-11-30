import CentralSomaHome from "@/components/dashboard/CentralSomaHome";

export default function DashboardPage({
    searchParams,
}: {
    searchParams?: Promise<{ team_id?: string | string[] }>;
}) {
    const requestedTeamIdPromise = searchParams;
    return (
        <div className="h-full overflow-auto bg-cortex-bg px-4 py-4 lg:px-5 lg:py-5">
            <div className="mx-auto max-w-[1400px] space-y-4">
                <CentralSomaHome requestedTeamIdPromise={requestedTeamIdPromise} />
            </div>
        </div>
    );
}
