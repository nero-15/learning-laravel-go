import { Deferred } from '@inertiajs/react';

import { Panel, Quiet } from '@/components/matchday/panel';
import { Shirt } from '@/components/matchday/team-mark';
import { Skeleton } from '@/components/ui/skeleton';
import { useTranslate } from '@/hooks/use-translate';
import type { Scorer, Team } from '@/types/matchday';

export function Scorers({ scorers, teams }: { scorers?: Scorer[] | null; teams: Team[] }) {
    const { t } = useTranslate();

    return (
        <Panel title={t('Top scorers')}>
            <Deferred
                data="scorers"
                fallback={<Skeleton className="h-24 w-full" />}
                rescue={<Quiet>{t('The scorers could not be loaded.')}</Quiet>}
            >
                <Ranking scorers={scorers ?? []} teams={teams} />
            </Deferred>
        </Panel>
    );
}

function Ranking({ scorers, teams }: { scorers: Scorer[]; teams: Team[] }) {
    const { t, name } = useTranslate();

    if (scorers.length === 0) {
        return <Quiet>{t('No goals yet.')}</Quiet>;
    }

    return (
        <ol className="space-y-2 text-sm">
            {scorers.map((scorer) => {
                const team = teams.find(({ id }) => id === scorer.team_id);

                return (
                    <li key={`${scorer.team_id}:${scorer.player}`} className="flex items-center gap-2">
                        {team && <Shirt team={team} className="size-4" />}
                        <span className="font-medium">{name(scorer.player)}</span>
                        <span className="truncate text-muted-foreground">{team && name(team.name)}</span>
                        <span className="ml-auto shrink-0 tabular-nums">
                            {t(scorer.goals === 1 ? ':count goal' : ':count goals', { count: scorer.goals })}
                        </span>
                    </li>
                );
            })}
        </ol>
    );
}
