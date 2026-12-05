import { Link, usePage } from '@inertiajs/react';
import { LayoutGrid, MoonIcon, SunIcon, TrophyIcon } from 'lucide-react';
import { Fragment, type ReactNode } from 'react';

import {
    Breadcrumb,
    BreadcrumbItem,
    BreadcrumbLink,
    BreadcrumbList,
    BreadcrumbPage,
    BreadcrumbSeparator,
} from '@/components/ui/breadcrumb';
import { Button } from '@/components/ui/button';
import {
    Sidebar,
    SidebarContent,
    SidebarGroup,
    SidebarHeader,
    SidebarInset,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarProvider,
    SidebarTrigger,
} from '@/components/ui/sidebar';
import { useAppearance } from '@/hooks/use-appearance';
import type { BreadcrumbItem as Crumb } from '@/types';

const nav = [{ title: 'Dashboard', href: '/', icon: LayoutGrid }];

export default function AppLayout({ breadcrumbs = [], children }: { breadcrumbs?: Crumb[]; children: ReactNode }) {
    return (
        <SidebarProvider>
            <AppSidebar />
            <SidebarInset className="min-w-0 overflow-x-clip">
                <header className="flex h-16 shrink-0 items-center gap-2 border-b border-sidebar-border/50 px-4">
                    <SidebarTrigger className="-ml-1" />
                    <Breadcrumbs items={breadcrumbs} />
                    <div className="ml-auto flex items-center gap-2">
                        <AppearanceToggle />
                    </div>
                </header>
                {children}
            </SidebarInset>
        </SidebarProvider>
    );
}

function AppSidebar() {
    const path = new URL(usePage().url, 'http://localhost').pathname;

    return (
        <Sidebar collapsible="icon" variant="inset">
            <SidebarHeader>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton size="lg" render={<Link href="/" />}>
                            <TrophyIcon />
                            <span className="font-semibold">Matchday</span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarHeader>
            <SidebarContent>
                <SidebarGroup className="px-2 py-0">
                    <SidebarMenu>
                        {nav.map((item) => (
                            <SidebarMenuItem key={item.href}>
                                <SidebarMenuButton
                                    isActive={path === item.href}
                                    tooltip={item.title}
                                    render={<Link href={item.href} prefetch />}
                                >
                                    <item.icon />
                                    <span>{item.title}</span>
                                </SidebarMenuButton>
                            </SidebarMenuItem>
                        ))}
                    </SidebarMenu>
                </SidebarGroup>
            </SidebarContent>
        </Sidebar>
    );
}

function Breadcrumbs({ items }: { items: Crumb[] }) {
    if (items.length === 0) {
        return null;
    }

    return (
        <Breadcrumb>
            <BreadcrumbList>
                {items.map((item, index) => (
                    <Fragment key={item.href}>
                        <BreadcrumbItem>
                            {index === items.length - 1 ? (
                                <BreadcrumbPage>{item.title}</BreadcrumbPage>
                            ) : (
                                <BreadcrumbLink render={<Link href={item.href} />}>{item.title}</BreadcrumbLink>
                            )}
                        </BreadcrumbItem>
                        {index < items.length - 1 && <BreadcrumbSeparator />}
                    </Fragment>
                ))}
            </BreadcrumbList>
        </Breadcrumb>
    );
}

function AppearanceToggle() {
    const { appearance, toggle } = useAppearance();
    const label = appearance === 'dark' ? '明るい表示にする' : '暗い表示にする';

    return (
        <Button variant="ghost" size="icon" onClick={toggle} aria-label={label} title={label}>
            {appearance === 'dark' ? <SunIcon /> : <MoonIcon />}
        </Button>
    );
}
