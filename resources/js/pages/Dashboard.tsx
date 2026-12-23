import { Head } from '@inertiajs/react';

import { Board } from '@/components/matchday/board';
import { StartTournament } from '@/components/matchday/start-tournament';
import { useTranslate } from '@/hooks/use-translate';
import type { BoardProps } from '@/types/matchday';

export default function Dashboard({ tournament, ...board }: BoardProps) {
    const { t } = useTranslate();

    return (
        <>
            <Head title={t('Dashboard')} />
            {tournament ? <Board key={tournament.id} tournament={tournament} {...board} /> : <Empty />}
        </>
    );
}

function Empty() {
    const { t } = useTranslate();

    return (
        <div className="mx-auto flex max-w-md flex-1 flex-col items-start justify-center gap-4 p-6">
            <h1 className="text-2xl font-semibold tracking-tight">{t('No tournament yet')}</h1>
            <p className="text-muted-foreground">
                {t(
                    'Eight invented teams, seven matches, about six minutes. Workflows play it, and every score arrives here live.',
                )}
            </p>
            <StartTournament />
        </div>
    );
}

Dashboard.layout = { breadcrumbs: [{ title: 'Dashboard', href: '/' }] };
