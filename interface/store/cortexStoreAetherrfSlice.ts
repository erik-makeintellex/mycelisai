import { extractApiData } from '@/lib/apiContracts';
import type { CortexSet, CortexSlice } from '@/store/cortexStoreSliceTypes';
import type { AetherRFStatus } from '@/store/cortexStoreTypes';

function isAetherRFStatus(value: unknown): value is AetherRFStatus {
    return typeof value === 'object'
        && value !== null
        && typeof (value as AetherRFStatus).configured === 'boolean'
        && typeof (value as AetherRFStatus).reachable === 'boolean'
        && typeof (value as AetherRFStatus).mode === 'string';
}

export function createCortexAetherrfSlice(
    set: CortexSet,
): CortexSlice<'fetchAetherRFStatus'> {
    return {
        fetchAetherRFStatus: async () => {
            set({ isFetchingAetherRFStatus: true, aetherrfStatusError: null });
            try {
                const res = await fetch('/api/v1/aetherrf/status');
                if (res.ok) {
                    const payload = await res.json();
                    const data = extractApiData<AetherRFStatus | unknown>(payload);
                    const valid = isAetherRFStatus(data);
                    set({
                        aetherrfStatus: valid ? data : null,
                        isFetchingAetherRFStatus: false,
                        aetherrfStatusError: valid ? null : 'AetherRF station status was not readable.',
                    });
                } else {
                    set({
                        aetherrfStatus: null,
                        isFetchingAetherRFStatus: false,
                        aetherrfStatusError: `AetherRF status unreachable (HTTP ${res.status})`,
                    });
                }
            } catch (err) {
                const message = err instanceof Error ? err.message : 'network error';
                set({
                    aetherrfStatus: null,
                    isFetchingAetherRFStatus: false,
                    aetherrfStatusError: `AetherRF status unreachable (${message})`,
                });
            }
        },
    };
}
