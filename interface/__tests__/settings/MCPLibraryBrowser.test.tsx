import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';

import MCPLibraryBrowser from '@/components/settings/MCPLibraryBrowser';
import { useCortexStore, type MCPLibraryCategory } from '@/store/useCortexStore';

const mockLibrary: MCPLibraryCategory[] = [
    {
        name: 'Development',
        servers: [
            {
                name: 'filesystem',
                title: 'Filesystem',
                description: 'Read and write workspace files',
                version: 'latest',
                transport: 'stdio',
                command: 'npx',
                args: ['-y', '@modelcontextprotocol/server-filesystem', './workspace'],
                packages: [
                    {
                        registry_type: 'npm',
                        identifier: '@modelcontextprotocol/server-filesystem',
                        version: 'latest',
                        transport: { type: 'stdio' },
                    },
                ],
                repository: 'https://github.com/modelcontextprotocol/servers',
                homepage: 'https://modelcontextprotocol.io',
                tags: ['files', 'local'],
            },
        ],
    },
];

describe('MCPLibraryBrowser', () => {
    beforeEach(() => {
        useCortexStore.setState({
            mcpLibrary: mockLibrary,
            mcpServers: [],
            isFetchingMCPLibrary: false,
            fetchMCPLibrary: vi.fn(),
            installFromLibrary: vi.fn().mockResolvedValue({ ok: true, message: 'Installed into your current MCP group without an extra approval step.' }),
        });
    });

    it('explains the current-group auto-install posture', () => {
        render(<MCPLibraryBrowser />);

        expect(screen.getByText(/Current Group MCP Config/i)).toBeDefined();
        expect(screen.getByText(/Local-first curated entries install directly without another approval step/i)).toBeDefined();
        expect(screen.getByText(/@modelcontextprotocol\/server-filesystem/i)).toBeDefined();
        expect(screen.getByText(/Version policy: latest \(curated upstream tracking\)/i)).toBeDefined();
        expect((screen.getByRole('link', { name: 'Repository' }) as HTMLAnchorElement).href).toBe('https://github.com/modelcontextprotocol/servers');
        expect((screen.getByRole('link', { name: 'Homepage' }) as HTMLAnchorElement).href).toBe('https://modelcontextprotocol.io/');
    });

    it('surfaces install status instead of a follow-up approval prompt', async () => {
        const installFromLibrary = vi.fn().mockResolvedValue({
            ok: false,
            message: 'This MCP entry still needs an explicit approval boundary before it can be installed.',
        });

        useCortexStore.setState({ installFromLibrary });

        render(<MCPLibraryBrowser />);

        fireEvent.click(screen.getByRole('button', { name: /install/i }));

        await waitFor(() => {
            expect(installFromLibrary).toHaveBeenCalledWith('filesystem', undefined);
        });
        expect(screen.getByText(/still needs an explicit approval boundary/i)).toBeDefined();
    });

    it('renders typed environment variable guidance when present', async () => {
        useCortexStore.setState({
            mcpLibrary: [
                {
                    name: 'Development',
                    servers: [
                        {
                            name: 'github',
                            title: 'GitHub',
                            description: 'GitHub API integration',
                            version: 'latest',
                            transport: 'stdio',
                            command: 'npx',
                            args: ['-y', '@modelcontextprotocol/server-github'],
                            packages: [
                                {
                                    registry_type: 'npm',
                                    identifier: '@modelcontextprotocol/server-github',
                                    version: 'latest',
                                    transport: { type: 'stdio' },
                                },
                            ],
                            environment_variables: [
                                {
                                    name: 'GITHUB_PERSONAL_ACCESS_TOKEN',
                                    description: 'GitHub personal access token used for repository access.',
                                    required: true,
                                    secret: true,
                                },
                            ],
                            tags: ['git'],
                        },
                    ],
                },
            ],
        });

        render(<MCPLibraryBrowser />);

        fireEvent.click(screen.getByRole('button', { name: /install/i }));

        expect(await screen.findByText(/GitHub personal access token used for repository access/i)).toBeDefined();
        expect((screen.getByLabelText(/GITHUB_PERSONAL_ACCESS_TOKEN \*/i) as HTMLInputElement).type).toBe('password');
    });

    it('enables retry for library entries whose previous install failed', async () => {
        const installFromLibrary = vi.fn().mockResolvedValue({ ok: true, message: 'Retrying install.' });
        useCortexStore.setState({
            installFromLibrary,
            mcpServers: [
                {
                    id: 'srv-err-1',
                    name: 'filesystem',
                    transport: 'stdio',
                    status: 'error',
                    error: 'initialize: transport closed',
                    created_at: '2026-12-28T00:00:00Z',
                    tools: [],
                },
            ],
        });

        render(<MCPLibraryBrowser />);

        const retryButton = screen.getByRole('button', { name: /retry/i });
        expect((retryButton as HTMLButtonElement).disabled).toBe(false);
        fireEvent.click(retryButton);

        await waitFor(() => {
            expect(installFromLibrary).toHaveBeenCalledWith('filesystem', undefined);
        });
    });
});
