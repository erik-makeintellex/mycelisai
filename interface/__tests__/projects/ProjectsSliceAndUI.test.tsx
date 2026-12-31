import { describe, it, expect, vi, beforeEach } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';

const mockPush = vi.fn();
vi.mock('next/navigation', () => ({
    useRouter: () => ({ push: mockPush }),
}));

const mockFetchProjects = vi.fn();
const mockCreateProject = vi.fn();
const mockUpdateProject = vi.fn();
const mockArchiveProject = vi.fn();
const mockSelectProject = vi.fn();

const sampleProjects = [
    {
        id: 'proj-alpha',
        tenant_id: 'default',
        name: 'Home Intelligence Infrastructure',
        purpose: 'Local compute & sensor orchestration',
        instructions: 'Prefer local-first inference.',
        status: 'active' as const,
        created_by: 'admin',
        created_at: '2026-12-31T00:00:00Z',
        updated_at: '2026-12-31T00:00:00Z',
    },
];

let storeSnapshot: any = {};

vi.mock('@/store/useCortexStore', () => ({
    useCortexStore: (selector: any) => selector(storeSnapshot),
}));

import { ActiveProjectBanner } from '@/components/projects/ActiveProjectBanner';
import ProjectsPage from '@/app/(app)/projects/page';

describe('Slice P1 Projects UI & Honest P1/P2 Boundary', () => {
    beforeEach(() => {
        mockPush.mockClear();
        mockFetchProjects.mockClear();
        mockCreateProject.mockClear();
        mockUpdateProject.mockClear();
        mockArchiveProject.mockClear();
        mockSelectProject.mockClear();
        storeSnapshot = {
            projects: sampleProjects,
            activeProjectId: 'proj-alpha',
            isFetchingProjects: false,
            projectsError: null,
            assistantName: 'Aletheia',
            fetchProjects: mockFetchProjects,
            createProject: mockCreateProject,
            updateProject: mockUpdateProject,
            archiveProject: mockArchiveProject,
            selectProject: mockSelectProject,
        };
    });

    it('shows active project context, preserves configured assistantName, and states honest P1/P2 boundary', () => {
        const { container } = render(<ActiveProjectBanner />);
        expect(screen.getByTestId('active-project-name').textContent).toBe('Home Intelligence Infrastructure');
        expect(screen.getByText(/Working with Aletheia/i)).toBeDefined();
        expect(screen.getByTestId('project-continuity-notice').textContent).toContain('Slice P2');
        expect(container.innerHTML).not.toContain('bg-white');

        fireEvent.click(screen.getByTestId('return-universal-workspace'));
        expect(mockSelectProject).toHaveBeenCalledWith(null);
    });

    it('renders projects list, opens project in workspace, and triggers non-destructive archive', () => {
        const { container } = render(<ProjectsPage />);
        expect(screen.getByTestId('projects-page')).toBeDefined();
        expect(screen.getByText('Home Intelligence Infrastructure')).toBeDefined();
        expect(container.innerHTML).not.toContain('bg-white');

        fireEvent.click(screen.getByTestId('project-open-proj-alpha'));
        expect(mockSelectProject).toHaveBeenCalledWith('proj-alpha');
        expect(mockPush).toHaveBeenCalledWith('/dashboard');

        fireEvent.click(screen.getByTestId('project-archive-proj-alpha'));
        expect(mockArchiveProject).toHaveBeenCalledWith('proj-alpha');
    });
});
