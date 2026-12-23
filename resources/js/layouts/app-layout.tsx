import { Link, router, usePage } from '@inertiajs/react';
import { type LucideIcon, MoonIcon, RadioIcon, SunIcon, TrophyIcon, WorkflowIcon } from 'lucide-react';
import { Fragment, type ReactNode, useEffect } from 'react';

import { Connection } from '@/components/matchday/connection';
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
import { useFlashToast } from '@/hooks/use-flash-toast';
import { useTranslate } from '@/hooks/use-translate';
import type { BreadcrumbItem as Crumb } from '@/types';

const nav: (Crumb & { icon: LucideIcon })[] = [
    { title: 'Dashboard', href: '/', icon: RadioIcon },
    { title: 'Tournaments', href: '/tournaments', icon: TrophyIcon },
    { title: 'Behind the scenes', href: '/runs', icon: WorkflowIcon },
];

export default function AppLayout({ breadcrumbs = [], children }: { breadcrumbs?: Crumb[]; children: ReactNode }) {
    const { locale } = useTranslate();
    useFlashToast();
    useEffect(() => {
        document.documentElement.lang = locale;
    }, [locale]);

    return (
        <SidebarProvider>
            <AppSidebar />
            <SidebarInset className="min-w-0 overflow-x-clip">
                <header className="flex h-16 shrink-0 items-center gap-2 border-b border-sidebar-border/50 px-4">
                    <SidebarTrigger className="-ml-1" />
                    <Breadcrumbs items={breadcrumbs} />
                    <div className="ml-auto flex items-center gap-2">
                        <Connection />
                        <LanguageToggle />
                        <AppearanceToggle />
                    </div>
                </header>
                {children}
            </SidebarInset>
        </SidebarProvider>
    );
}

function AppSidebar() {
    const { t } = useTranslate();
    const path = new URL(usePage().url, 'http://localhost').pathname;
    const isActive = (href: string) => (href === '/' ? path === href : path.startsWith(href));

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
                                    isActive={isActive(item.href)}
                                    tooltip={t(item.title)}
                                    render={<Link href={item.href} prefetch />}
                                >
                                    <item.icon />
                                    <span>{t(item.title)}</span>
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
    const { t } = useTranslate();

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
                                <BreadcrumbPage>{t(item.title)}</BreadcrumbPage>
                            ) : (
                                <BreadcrumbLink render={<Link href={item.href} />}>{t(item.title)}</BreadcrumbLink>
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
    const { t } = useTranslate();
    const { appearance, toggle } = useAppearance();
    const label = t(appearance === 'dark' ? 'Switch to light mode' : 'Switch to dark mode');

    return (
        <Button variant="ghost" size="icon" onClick={toggle} aria-label={label} title={label}>
            {appearance === 'dark' ? <SunIcon /> : <MoonIcon />}
        </Button>
    );
}

function LanguageToggle() {
    const { t, locale } = useTranslate();
    const other = locale === 'ja' ? 'en' : 'ja';

    return (
        <Button
            variant="ghost"
            size="sm"
            aria-label={t('Language')}
            onClick={() => router.put('/locale', { locale: other }, { preserveScroll: true })}
        >
            {other === 'ja' ? '日本語' : 'English'}
        </Button>
    );
}
