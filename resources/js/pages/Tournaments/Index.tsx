import { Head, Link } from '@inertiajs/react';

import { Quiet } from '@/components/matchday/panel';
import { TeamName } from '@/components/matchday/team-mark';
import { Button } from '@/components/ui/button';
import { type Text, useTranslate } from '@/hooks/use-translate';
import type { Tournament } from '@/types/matchday';

type Page = {
    data: Tournament[];
    current_page: number;
    last_page: number;
    prev_page_url: string | null;
    next_page_url: string | null;
};

const statuses: Record<Tournament['status'], Text> = { live: 'In play', finished: 'Finished', abandoned: 'Abandoned' };

export default function Index({ tournaments }: { tournaments: Page }) {
    const { t, locale } = useTranslate();
    const time = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' });

    return (
        <>
            <Head title={t('Tournaments')} />
            <div className="flex max-w-4xl flex-col gap-6 p-4 lg:p-6">
                <h1 className="text-2xl font-semibold tracking-tight">{t('Every tournament so far')}</h1>
                {tournaments.data.length === 0 && <Quiet>{t('No tournament yet')}</Quiet>}
                <ul className="divide-y rounded-lg border bg-card">
                    {tournaments.data.map((tournament) => (
                        <li key={tournament.id}>
                            <Link
                                href={`/tournaments/${tournament.id}`}
                                prefetch
                                className="grid grid-cols-[1fr_auto] items-center gap-x-4 gap-y-1 px-4 py-3 text-sm hover:bg-accent sm:grid-cols-[8rem_1fr_7rem_10rem]"
                            >
                                <span className="font-medium">{t('Matchday :number', { number: tournament.id })}</span>
                                {tournament.champion ? (
                                    <TeamName team={tournament.champion} />
                                ) : (
                                    <span className="text-muted-foreground">{t(statuses[tournament.status])}</span>
                                )}
                                <span className="text-muted-foreground tabular-nums">
                                    {t('Seed :seed', { seed: tournament.seed })}
                                </span>
                                <time className="text-right text-muted-foreground" dateTime={tournament.created_at}>
                                    {time.format(new Date(tournament.created_at))}
                                </time>
                            </Link>
                        </li>
                    ))}
                </ul>
                {tournaments.last_page > 1 && <Pages page={tournaments} />}
            </div>
        </>
    );
}

function Pages({ page }: { page: Page }) {
    const { t } = useTranslate();

    return (
        <nav className="flex items-center justify-between text-sm">
            {page.prev_page_url ? (
                <Button variant="outline" size="sm" render={<Link href={page.prev_page_url} />}>
                    {t('Newer')}
                </Button>
            ) : (
                <span />
            )}
            <span className="tabular-nums">
                {t('Page :page of :last', { page: page.current_page, last: page.last_page })}
            </span>
            {page.next_page_url ? (
                <Button variant="outline" size="sm" render={<Link href={page.next_page_url} />}>
                    {t('Older')}
                </Button>
            ) : (
                <span />
            )}
        </nav>
    );
}

Index.layout = { breadcrumbs: [{ title: 'Tournaments', href: '/tournaments' }] };
