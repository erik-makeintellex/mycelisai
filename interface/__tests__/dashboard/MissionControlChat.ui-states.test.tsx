import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { mockFetch } from '../setup';

vi.mock('reactflow', async () => {
    const mock = await import('../mocks/reactflow');
    return mock;
});

import MissionControlChat from '@/components/dashboard/MissionControlChat';
import { useCortexStore } from '@/store/useCortexStore';
import {
    COUNCIL_MEMBERS,
    resetMissionControlChatStore,
    settleMissionControlChat,
} from './support/missionControlChatTestUtils';

describe('MissionControlChat UI states', () => {
    beforeEach(() => {
        localStorage.clear();
        resetMissionControlChatStore();
        mockFetch.mockResolvedValue({
            ok: true,
            json: async () => ({ ok: true, data: COUNCIL_MEMBERS }),
        });
    });

    it('shows "Ask Soma..." when admin is selected', async () => {
        useCortexStore.setState({
            councilMembers: COUNCIL_MEMBERS,
            councilTarget: 'admin',
        });

        render(<MissionControlChat />);
        await settleMissionControlChat();

        expect(screen.getByPlaceholderText(/Ask Soma/i)).toBeDefined();
    });

    it('keeps the message history in the bounded scroll region during active conversation', async () => {
        useCortexStore.setState({
            missionChat: [
                { role: 'user', content: 'Outline our Q3 priorities' },
                { role: 'council', content: 'Here are the key options to consider.', source_node: 'admin' },
            ],
        });
        render(<MissionControlChat simpleMode />);
        await settleMissionControlChat();

        expect(screen.getByTestId('mission-chat').className).toContain('min-h-0');
        expect(screen.getByTestId('soma-conversation-thread').className).toContain('min-h-0');
        expect(screen.getByTestId('soma-conversation-thread').className).toContain('overflow-y-auto');
        expect(screen.getByTestId('soma-contextual-activity')).toBeDefined();
    });

    it('shows a selected team placeholder in simple Soma mode', async () => {
        useCortexStore.setState({
            selectedTeamId: 'marketing-team',
            teamsDetail: [
                {
                    id: 'marketing-team',
                    name: 'Marketing',
                    role: 'campaigns',
                    type: 'standing',
                    mission_id: null,
                    mission_intent: null,
                    inputs: [],
                    deliveries: [],
                    agents: [],
                },
            ],
        });

        render(<MissionControlChat simpleMode />);
        await settleMissionControlChat();

        expect(screen.getByPlaceholderText(/Ask Soma about Marketing/i)).toBeDefined();
    });

    it('shows broadcast placeholder in broadcast mode', async () => {
        render(<MissionControlChat />);
        await settleMissionControlChat();

        const broadcastBtn = screen.getByTitle(/Broadcast mode/);
        fireEvent.click(broadcastBtn);

        expect(screen.getByPlaceholderText(/Broadcast to all teams/i)).toBeDefined();
    });

    it('clears messages when trash button is clicked', async () => {
        useCortexStore.setState({
            missionChat: [
                { role: 'user', content: 'Hello' },
                { role: 'council', content: 'Hi there', source_node: 'admin' },
            ],
        });

        render(<MissionControlChat />);
        await settleMissionControlChat();
        expect(screen.getByText('Hello')).toBeDefined();

        const clearBtn = screen.getByTitle('Clear chat');
        fireEvent.click(clearBtn);

        expect(useCortexStore.getState().missionChat).toHaveLength(0);
    });

    it('hides trash button when chat is empty', async () => {
        render(<MissionControlChat />);
        await settleMissionControlChat();

        expect(screen.queryByTitle('Clear chat')).toBeNull();
    });

    it('shows bouncing dots while chatting', async () => {
        useCortexStore.setState({ isMissionChatting: true });

        const { container } = render(<MissionControlChat />);
        await settleMissionControlChat();

        const dots = container.querySelectorAll('.animate-bounce');
        expect(dots.length).toBe(3);
    });

    it('keeps input unlocked for stackable work queueing while loading', async () => {
        useCortexStore.setState({ isMissionChatting: true });

        render(<MissionControlChat />);
        await settleMissionControlChat();

        const input = screen.getByRole('textbox');
        expect(input.hasAttribute('disabled')).toBe(false);
    });

    it('shows prompt about asking Soma in normal mode', async () => {
        render(<MissionControlChat />);
        await settleMissionControlChat();

        expect(screen.getByText(/Tell Soma what you want to plan, review, create, or execute/i)).toBeDefined();
    });

    it('turns optional contextual directions beneath the central composer into clickable prompts', async () => {
        render(<MissionControlChat simpleMode />);
        await settleMissionControlChat();

        expect(screen.getByTestId('soma-intent-formation')).toBeDefined();
        expect(screen.getByRole('heading', { name: 'What do you want to accomplish?' })).toBeDefined();
        expect(screen.getByText('Optional directions')).toBeDefined();
        expect(screen.queryByTestId('soma-queue-prompt-btn')).toBeNull();
        fireEvent.click(screen.getByRole('button', { name: /Research something.*Look up options/i }));
        expect(screen.getByDisplayValue('Research this topic and give me a simple summary of the best options.')).toBeDefined();
    });

    it('shows team-specific starter prompts in simple mode when a team is selected', async () => {
        useCortexStore.setState({
            selectedTeamId: 'marketing-team',
            teamsDetail: [
                {
                    id: 'marketing-team',
                    name: 'Marketing',
                    role: 'campaigns',
                    type: 'standing',
                    mission_id: null,
                    mission_intent: null,
                    inputs: [],
                    deliveries: [],
                    agents: [],
                },
            ],
        });

        render(<MissionControlChat simpleMode />);
        await settleMissionControlChat();

        expect(screen.getByRole('button', { name: /Plan & Execute Next Steps.*Marketing/i })).toBeDefined();
        fireEvent.click(screen.getByRole('button', { name: /Review state.*current risk/i }));
        expect(screen.getByDisplayValue('Review the current state of Marketing')).toBeDefined();
    });

    it('shows broadcast directive text in broadcast mode', async () => {
        render(<MissionControlChat />);
        await settleMissionControlChat();

        const broadcastBtn = screen.getByTitle(/Broadcast mode/);
        fireEvent.click(broadcastBtn);

        expect(screen.getByText(/Broadcast directives/i)).toBeDefined();
    });
});
