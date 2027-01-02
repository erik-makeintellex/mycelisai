"use client";

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import {
    Network, Settings, Home, FolderCog, Brain, Activity, HeartPulse, Eye, EyeOff, BookOpen,
    Building2, Users, MessagesSquare, Radio, Boxes, Workflow, Zap, Compass, ChevronDown, ChevronRight,
    SlidersHorizontal, PanelLeftClose, PanelLeftOpen,
} from 'lucide-react';
import { readLastOrganization, subscribeLastOrganizationChange } from '@/lib/lastOrganization';
import { ZoneAProjectsSection } from '@/components/shell/ZoneAProjectsSection';
import { useCortexStore } from '@/store/useCortexStore';

const SIDEBAR_COLLAPSED_KEY = 'mycelis-sidebar-collapsed';

export function ZoneA() {
    const pathname = usePathname();
    const router = useRouter();
    const advancedMode = useCortexStore((s) => s.advancedMode);
    const toggleAdvancedMode = useCortexStore((s) => s.toggleAdvancedMode);
    const setStatusDrawerOpen = useCortexStore((s) => s.setStatusDrawerOpen);
    const activeProjectId = useCortexStore((s) => s.activeProjectId);
    const selectProject = useCortexStore((s) => s.selectProject);
    const [isHydrated, setIsHydrated] = useState(false);
    const [lastOrganization, setLastOrganization] = useState<{ id: string; name: string } | null>(null);
    const [manageExpanded, setManageExpanded] = useState(false);
    const [sidebarCollapsed, setSidebarCollapsed] = useState(false);

    useEffect(() => {
        const syncLastOrganization = () => {
            setLastOrganization(readLastOrganization());
        };

        setIsHydrated(true);
        syncLastOrganization();

        const storedCollapse = window.localStorage.getItem(SIDEBAR_COLLAPSED_KEY);
        if (storedCollapse === 'true') {
            setSidebarCollapsed(true);
        } else if (storedCollapse === null && window.innerWidth < 1024) {
            setSidebarCollapsed(true);
        }

        const handleResize = () => {
            if (window.localStorage.getItem(SIDEBAR_COLLAPSED_KEY) !== null) return;
            setSidebarCollapsed(window.innerWidth < 1024);
        };
        window.addEventListener('resize', handleResize);
        const unsub = subscribeLastOrganizationChange((organization) => {
            setLastOrganization(organization);
        });
        return () => {
            window.removeEventListener('resize', handleResize);
            unsub();
        };
    }, [pathname]);

    const toggleSidebarCollapsed = () => {
        setSidebarCollapsed((prev) => {
            const next = !prev;
            window.localStorage.setItem(SIDEBAR_COLLAPSED_KEY, String(next));
            return next;
        });
    };

    const effectiveAdvancedMode = isHydrated ? advancedMode : false;

    useEffect(() => {
        if (!isHydrated) return;
        setManageExpanded(effectiveAdvancedMode);
    }, [effectiveAdvancedMode, isHydrated]);

    const currentOrganizationHref = lastOrganization ? `/organizations/${lastOrganization.id}` : null;
    const isCurrentOrganizationRoute =
        !!currentOrganizationHref &&
        (pathname === currentOrganizationHref || pathname?.startsWith(currentOrganizationHref + '/') === true);

    const manageNav = [
        { href: '/playbooks', icon: Compass, label: 'Playbooks', description: 'Workflows & starters', testId: 'nav-playbooks' },
        { href: '/teams', icon: Users, label: 'Teams', description: 'Active teams', testId: 'nav-teams' },
        { href: '/runs', icon: Zap, label: 'Runs', description: 'Execution history', testId: 'nav-runs' },
        { href: '/memory', icon: Brain, label: 'Memory', description: 'Saved context', testId: 'nav-memory' },
        { href: '/groups', icon: MessagesSquare, label: 'Groups', description: 'Operations', testId: 'nav-groups' },
        { href: '/deployments', icon: Boxes, label: 'Deployments', description: 'Runtime inventory', testId: 'nav-deployments' },
        { href: '/automations', icon: Workflow, label: 'Automations', description: 'Triggers & approvals', testId: 'nav-automations' },
        { href: '/system', icon: Activity, label: 'System', description: 'Health & diagnostics', testId: 'nav-system' },
        { href: '/docs', icon: BookOpen, label: 'Docs', description: 'Reference', testId: 'nav-docs' },
    ];

    const isManageRoute = manageNav.some(
        (item) => pathname === item.href || pathname?.startsWith(item.href + '/') === true,
    );
    const showManageItems = manageExpanded || isManageRoute;

    const collapsed = isHydrated && sidebarCollapsed;

    return (
        <aside
            aria-label="Primary navigation"
            data-testid="nav-sidebar"
            data-collapsed={collapsed ? 'true' : 'false'}
            className={`${collapsed ? 'w-16' : 'w-16 md:w-64'} bg-cortex-surface text-cortex-text-main flex flex-col border-r border-cortex-border z-50 flex-shrink-0 transition-all duration-200`}
        >
            <div className={`h-14 flex items-center ${collapsed ? 'justify-center px-2' : 'justify-center md:justify-between md:px-4'} border-b border-cortex-border`}>
                {!collapsed ? (
                    <Link href="/" className="flex items-center min-w-0 hover:opacity-90 transition-opacity">
                        <div className="w-8 h-8 bg-cortex-primary rounded-lg flex items-center justify-center flex-shrink-0 shadow-[0_4px_14px_0_rgba(75,78,109,0.28)]">
                            <Network className="w-5 h-5 text-cortex-bg" />
                        </div>
                        <span className="hidden md:block ml-3 font-bold text-sm tracking-widest uppercase text-cortex-text-muted truncate">
                            Mycelis
                        </span>
                    </Link>
                ) : null}
                <button
                    type="button"
                    data-testid="nav-sidebar-toggle"
                    aria-label={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                    aria-expanded={!collapsed}
                    title={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                    onClick={toggleSidebarCollapsed}
                    className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-cortex-border/70 bg-cortex-bg/60 text-cortex-text-muted transition-colors hover:border-cortex-primary/40 hover:text-cortex-text-main"
                >
                    {collapsed ? <PanelLeftOpen className="w-4 h-4" /> : <PanelLeftClose className="w-4 h-4" />}
                </button>
            </div>

            <div className="flex-1 flex flex-col py-4 gap-1 px-2 overflow-y-auto">
                <NavItem
                    href="/dashboard"
                    icon={Home}
                    label="Workspace"
                    description="Universal Soma"
                    testId="nav-dashboard"
                    collapsed={collapsed}
                    disableActive={Boolean(activeProjectId) && pathname === '/dashboard'}
                    onClick={activeProjectId ? () => {
                        selectProject?.(null);
                        if (pathname !== '/dashboard') router.push('/dashboard');
                    } : undefined}
                />

                <ZoneAProjectsSection collapsed={collapsed} />

                <NavItem
                    href="/resources"
                    icon={FolderCog}
                    label="Library"
                    description="Files & outputs"
                    testId="nav-resources"
                    collapsed={collapsed}
                />

                <NavItem
                    href="/activity"
                    icon={Radio}
                    label="Activity"
                    description="Approvals & work"
                    testId="nav-activity"
                    collapsed={collapsed}
                />

                {lastOrganization ? (
                    <NavItem
                        href={currentOrganizationHref!}
                        icon={Building2}
                        label={isCurrentOrganizationRoute ? 'Current Organization' : 'Return to Organization'}
                        title={lastOrganization.name}
                        description={lastOrganization.name}
                        showDescription
                        testId="current-organization-nav"
                        collapsed={collapsed}
                        onClick={() => router.push(currentOrganizationHref!)}
                    />
                ) : null}

                <div className="mt-3 pt-2 border-t border-cortex-border/60 space-y-1" data-testid="nav-builder-workspace">
                    <button
                        type="button"
                        data-testid="nav-builder-workspace-toggle"
                        aria-expanded={showManageItems}
                        onClick={() => setManageExpanded((prev) => !prev)}
                        className={`flex w-full items-center ${collapsed ? 'justify-center' : 'justify-center md:justify-between'} rounded-lg px-2 py-2 text-cortex-text-muted transition-colors hover:bg-cortex-bg hover:text-cortex-text-main`}
                        title={showManageItems ? 'Collapse Manage' : 'Expand Manage'}
                    >
                        <span className="flex items-center gap-2.5 min-w-0">
                            <SlidersHorizontal className="w-4 h-4 flex-shrink-0" />
                            {!collapsed ? (
                                <span className="hidden md:block truncate text-[11px] font-mono uppercase tracking-[0.16em]">
                                    Manage
                                </span>
                            ) : null}
                        </span>
                        {!collapsed ? (
                            <span className="hidden md:block">
                                {showManageItems ? <ChevronDown className="w-3.5 h-3.5" /> : <ChevronRight className="w-3.5 h-3.5" />}
                            </span>
                        ) : null}
                    </button>

                    {showManageItems ? (
                        <div className="space-y-1" data-testid="nav-builder-workspace-links">
                            {manageNav.map((item) => (
                                <NavItem
                                    key={item.href}
                                    href={item.href}
                                    icon={item.icon}
                                    label={item.label}
                                    description={item.description}
                                    testId={item.testId}
                                    collapsed={collapsed}
                                />
                            ))}
                        </div>
                    ) : null}
                </div>
            </div>

            <div className="p-2 border-t border-cortex-border space-y-1">
                <button
                    onClick={toggleAdvancedMode}
                    aria-label={effectiveAdvancedMode ? 'Advanced: On' : 'Advanced: Off'}
                    className={`flex items-center ${collapsed ? 'justify-center' : 'justify-center md:justify-start'} w-full p-2.5 rounded-lg transition-all duration-200 text-cortex-text-muted hover:text-cortex-text-main hover:bg-cortex-bg`}
                    title={effectiveAdvancedMode ? 'Hide advanced panels' : 'Show advanced panels'}
                >
                    {effectiveAdvancedMode ? (
                        <EyeOff className="w-5 h-5 flex-shrink-0" />
                    ) : (
                        <Eye className="w-5 h-5 flex-shrink-0" />
                    )}
                    {!collapsed ? (
                        <span className="hidden md:block ml-3 text-sm font-medium">
                            {effectiveAdvancedMode ? 'Advanced: On' : 'Advanced: Off'}
                        </span>
                    ) : null}
                </button>
                <button
                    type="button"
                    aria-label="Status"
                    onClick={() => setStatusDrawerOpen(true)}
                    className={`flex items-center ${collapsed ? 'justify-center' : 'justify-center md:justify-start'} w-full p-2.5 rounded-lg transition-all duration-200 text-cortex-text-muted hover:text-cortex-text-main hover:bg-cortex-bg`}
                    title="Open status drawer"
                >
                    <HeartPulse className="w-5 h-5 flex-shrink-0" />
                    {!collapsed ? (
                        <span className="hidden md:block ml-3 text-sm font-medium">Status</span>
                    ) : null}
                </button>
                <NavItem href="/settings" icon={Settings} label="Settings" testId="nav-settings" collapsed={collapsed} />
            </div>
        </aside>
    );
}

function NavItem({ icon: Icon, label, href, title, description, showDescription, onClick, testId, disableActive, collapsed }: { icon: any; label: string; href: string; title?: string; description?: string; showDescription?: boolean; onClick?: () => void; testId?: string; disableActive?: boolean; collapsed?: boolean }) {
    const pathname = usePathname();
    const isActive = !disableActive && (pathname === href || pathname?.startsWith(href + '/') === true);
    const tooltip = title ?? (description ? `${label} — ${description}` : label);
    const classes = `
        flex items-center ${collapsed ? 'justify-center' : 'justify-center md:justify-start'} w-full px-2.5 py-2 rounded-lg text-left transition-all duration-200
        ${isActive
            ? 'bg-cortex-primary text-cortex-bg shadow-[0_4px_14px_0_rgba(75,78,109,0.28)]'
            : 'text-cortex-text-muted hover:text-cortex-text-main hover:bg-cortex-bg'
        }
    `;

    const content = (
        <>
            <Icon className="w-4 h-4 flex-shrink-0" />
            {!collapsed ? (
                <span className="hidden md:block ml-3 min-w-0">
                    <span className="block truncate text-sm font-medium">{label}</span>
                    {showDescription && description ? (
                        <span className={`block truncate text-xs ${isActive ? 'text-cortex-bg/80' : 'text-cortex-text-muted/80'}`}>{description}</span>
                    ) : null}
                </span>
            ) : null}
        </>
    );

    if (onClick) {
        return (
            <button type="button" title={tooltip} aria-label={title ?? label} className={classes} onClick={onClick} data-testid={testId}>
                {content}
            </button>
        );
    }

    return (
        <Link href={href} title={tooltip} aria-label={title ?? label} className={classes} data-testid={testId}>
            {content}
        </Link>
    );
}
