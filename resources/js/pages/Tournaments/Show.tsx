import { Head } from '@inertiajs/react';

import { Board } from '@/components/matchday/board';
import { useTranslate } from '@/hooks/use-translate';
import type { BoardProps, Tournament } from '@/types/matchday';

export default function Show({ tournament, ...board }: BoardProps & { tournament: Tournament }) {
    const { t } = useTranslate();

    return (
        <>
            <Head title={t('Matchday :number', { number: tournament.id })} />
            <Board key={tournament.id} tournament={tournament} {...board} />
        </>
    );
}

Show.layout = {
    breadcrumbs: [
        { title: 'Tournaments', href: '/tournaments' },
        { title: 'Bracket', href: '#' },
    ],
};
