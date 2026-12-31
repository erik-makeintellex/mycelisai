import { describe, it, expect, vi, beforeEach } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';

const mockPathname = vi.fn(() => '/dashboard');
const mockPush = vi.fn();
vi.mock('next/navigation', () => ({
    useRouter: () => ({
        push: mockPush,
        replace: vi.fn(),
        back: vi.fn(),
        prefetch: vi.fn(),
    }),
    usePathname: () => mockPathname(),
}));

const mockAdvancedMode = vi.fn(() => false);
const mockToggleAdvancedMode = vi.fn();
const mockSetStatusDrawerOpen = vi.fn();
const mockFetchProjects = vi.fn();
const mockCreateProject = vi.fn();
const mockSelectProject = vi.fn();
const mockProjects = vi.fn(() => [
    {
        id: 'proj-1',
        tenant_id: 'default',
        name: 'Mycelis Development',
        purpose: 'Platform engineering',
        instructions: '',
        status: 'active',
        created_by: 'admin',
        created_at: '2026-12-31T00:00:00Z',
        updated_at: '2026-12-31T00:00:00Z',
    },
]);
const mockActiveProjectId = vi.fn<() => string | null>(() => null);

vi.mock('@/store/useCortexStore', () => ({
    useCortexStore: (selector: any) => {
        const state = {
            advancedMode: mockAdvancedMode(),
            toggleAdvancedMode: mockToggleAdvancedMode,
            setStatusDrawerOpen: mockSetStatusDrawerOpen,
            projects: mockProjects(),
            activeProjectId: mockActiveProjectId(),
            projectsError: null,
            fetchProjects: mockFetchProjects,
            createProject: mockCreateProject,
            selectProject: mockSelectProject,
        };
        return selector(state);
    },
}));

import { ZoneA } from '@/components/shell/ZoneA_Rail';

const DEFAULT_NAV_ENTRIES = [
    { href: '/dashboard', label: 'Workspace' },
    { href: '/projects', label: 'Projects' },
    { href: '/resources', label: 'Library' },
    { href: '/activity', label: 'Activity' },
];

describe('ZoneA_Rail (Slice P1 Intent-First Navigation)', () => {
    beforeEach(() => {
        mockPathname.mockReturnValue('/dashboard');
        mockAdvancedMode.mockReturnValue(false);
        mockActiveProjectId.mockReturnValue(null);
        mockPush.mockClear();
        mockSetStatusDrawerOpen.mockClear();
        mockFetchProjects.mockClear();
        mockSelectProject.mockClear();
        window.localStorage.clear();
    });

    it('renders the Mycelis brand identity and quiet primary navigation entries', () => {
        render(<ZoneA />);
        expect(screen.getByText('Mycelis')).toBeDefined();
        for (const entry of DEFAULT_NAV_ENTRIES) {
            expect(screen.getByText(entry.label)).toBeDefined();
        }
        expect(screen.getByText('Manage')).toBeDefined();
    });

    it('renders recent projects in the rail and switches context on click', () => {
        render(<ZoneA />);
        const projButton = screen.getByTestId('nav-project-item-proj-1');
        expect(projButton.textContent).toContain('Mycelis Development');
        fireEvent.click(projButton);
        expect(mockSelectProject).toHaveBeenCalledWith('proj-1');
    });

    it('clears active project when clicking Workspace to return to universal Soma', () => {
        mockActiveProjectId.mockReturnValue('proj-1');
        render(<ZoneA />);
        fireEvent.click(screen.getByTestId('nav-dashboard'));
        expect(mockSelectProject).toHaveBeenCalledWith(null);
    });

    it('renders Settings and Status drawer trigger in footer', () => {
        render(<ZoneA />);
        expect(screen.getByText('Settings')).toBeDefined();
        expect(screen.getByRole('button', { name: /Status/i })).toBeDefined();
    });

    it('renders a return link for the remembered organization', async () => {
        window.localStorage.setItem('mycelis-last-organization-id', 'org-123');
        window.localStorage.setItem('mycelis-last-organization-name', 'Northstar Labs');

        render(<ZoneA />);

        await waitFor(() => {
            expect(screen.getByTestId('current-organization-nav')).toBeDefined();
        });
        expect(screen.getByText('Return to Organization')).toBeDefined();
        expect(screen.getByText('Northstar Labs')).toBeDefined();
    });

    it('hides Manage links when collapsed and reveals all management surfaces when expanded', () => {
        mockAdvancedMode.mockReturnValue(false);
        render(<ZoneA />);

        const toggle = screen.getByTestId('nav-builder-workspace-toggle');
        expect(toggle.getAttribute('aria-expanded')).toBe('false');
        expect(screen.queryByTestId('nav-builder-workspace-links')).toBeNull();

        fireEvent.click(toggle);
        expect(toggle.getAttribute('aria-expanded')).toBe('true');
        expect(screen.getByTestId('nav-builder-workspace-links')).toBeDefined();
        for (const label of ['Playbooks', 'Teams', 'Runs', 'Memory', 'Groups', 'Deployments', 'Automations', 'System', 'Docs']) {
            expect(screen.getByText(label)).toBeDefined();
        }
    });

    it('does not use bg-white', () => {
        const { container } = render(<ZoneA />);
        expect(container.innerHTML).not.toContain('bg-white');
    });

    it('collapses and expands the left sidebar and persists the preference', () => {
        render(<ZoneA />);

        const sidebar = screen.getByTestId('nav-sidebar');
        const toggle = screen.getByTestId('nav-sidebar-toggle');
        expect(sidebar.getAttribute('data-collapsed')).toBe('false');
        expect(screen.getByText('Workspace')).toBeDefined();

        fireEvent.click(toggle);
        expect(sidebar.getAttribute('data-collapsed')).toBe('true');
        expect(sidebar.className).toContain('w-16');
        expect(screen.queryByText('Workspace')).toBeNull();
        expect(window.localStorage.getItem('mycelis-sidebar-collapsed')).toBe('true');
    });
});
