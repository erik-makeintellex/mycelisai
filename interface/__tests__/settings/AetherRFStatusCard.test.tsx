import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import AetherRFStatusCard from '@/components/settings/AetherRFStatusCard';
import type { AetherRFStatus } from '@/store/useCortexStore';

describe('AetherRFStatusCard', () => {
    it('prominently labels simulation mode, scopes, receiver state, and no-model posture', () => {
        const status: AetherRFStatus = {
            configured: true,
            reachable: true,
            receive_only: true,
            station_id: 'sim-station-1',
            mode: 'simulation',
            simulated: true,
            receiver_state: 'ok',
            emergency_stop: false,
            kind: 'broker',
            scopes: ['observe', 'submit', 'cancel', 'discuss'],
            profiles: ['fm_baseline'],
            model_available: false,
            models: [],
            mcp_available: true,
            active_grants: 1,
            cursor: 'cur_2',
            event_gaps: 0,
        };

        render(<AetherRFStatusCard statusOverride={status} loadingOverride={false} errorOverride={null} onRefreshOverride={vi.fn()} />);

        expect(screen.getByTestId('aetherrf-mode-badge').textContent).toBe('SIMULATED');
        expect(screen.getByText(/Simulation mode: data is synthetic/i)).toBeDefined();
        expect(screen.getByText(/observe, submit, cancel, discuss/i)).toBeDefined();
        expect(screen.getByText(/No station model connected/i)).toBeDefined();
        expect(screen.getByText(/MCP: enabled/i)).toBeDefined();
    });

    it('renders emergency stop hold warning and offline status gracefully', () => {
        const status: AetherRFStatus = {
            configured: true,
            reachable: true,
            receive_only: true,
            mode: 'hackrf',
            simulated: false,
            receiver_state: 'ok',
            emergency_stop: true,
            kind: 'broker',
            scopes: ['observe'],
            profiles: [],
            model_available: true,
            models: [{ name: 'local-ollama', model: 'qwen2.5:7b' }],
            active_grants: 0,
            event_gaps: 1,
        };

        render(<AetherRFStatusCard statusOverride={status} loadingOverride={false} errorOverride={null} onRefreshOverride={vi.fn()} />);

        expect(screen.getByTestId('aetherrf-mode-badge').textContent).toBe('LIVE');
        expect(screen.getByText(/Owner emergency stop is active/i)).toBeDefined();
        expect(screen.getByText(/local-ollama \(qwen2.5:7b\)/i)).toBeDefined();
        expect(screen.getByText(/Event gaps: 1/i)).toBeDefined();
    });

    it('shows a calm unconfigured state when AetherRF is not set', () => {
        const status: AetherRFStatus = {
            configured: false,
            reachable: false,
            receive_only: true,
            mode: 'unknown',
            simulated: false,
            receiver_state: 'unknown',
            emergency_stop: false,
            scopes: [],
            profiles: [],
            model_available: false,
            models: [],
            active_grants: 0,
            event_gaps: 0,
        };

        render(<AetherRFStatusCard statusOverride={status} loadingOverride={false} errorOverride={null} onRefreshOverride={vi.fn()} />);

        expect(screen.getByText(/AetherRF station not configured/i)).toBeDefined();
        expect(screen.getByText(/Optional client connector/i)).toBeDefined();
    });
});
