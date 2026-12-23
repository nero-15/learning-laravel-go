import { router } from '@inertiajs/react';
import { DownloadIcon, TrophyIcon } from 'lucide-react';
import { useState } from 'react';

import { Bracket } from '@/components/matchday/bracket';
import { Feed } from '@/components/matchday/feed';
import { Predictions } from '@/components/matchday/predictions';
import { Scorers } from '@/components/matchday/scorers';
import { StartTournament } from '@/components/matchday/start-tournament';
import { Shirt } from '@/components/matchday/team-mark';
import { Button } from '@/components/ui/button';
import { toast } from '@ui-sdk/react/toast';
import { useLiveScores } from '@/hooks/use-live-scores';
import { useReconnect } from '@/hooks/use-reconnect';
import { type Text, useTranslate } from '@/hooks/use-translate';
import { mergeEvents } from '@/lib/events';
import type { BoardProps, MatchAdvanced, MatchEvent, Tournament } from '@/types/matchday';

const statuses: Record<Tournament['status'], Text> = {
    live: 'In play',
    finished: 'Finished',
    abandoned: 'Abandoned',
};

export function Board({ tournament, predictions, feed, scorers }: BoardProps & { tournament: Tournament }) {
    const { t, name } = useTranslate();
    const [arrived, setArrived] = useState<MatchEvent[]>([]);
    const teams = tournament.teams ?? [];
    const matches = new Set((tournament.matches ?? []).map((match) => match.id));

    const announce = ({ match_id, events }: MatchAdvanced) => {
        if (!matches.has(match_id)) {
            return;
        }
        setArrived((known) => mergeEvents(known, events).slice(0, 30));
        for (const goal of events.filter((event) => event.kind === 'goal' && !event.disallowed)) {
            const team = teams.find(({ id }) => id === goal.team_id);
            if (team) {
                toast.success(t('Goal for :team!', { team: name(team.name) }), {
                    description: t(':player, minute :minute', { player: name(goal.player), minute: goal.minute }),
                });
            }
        }
    };
    const { scoreOf, forget } = useLiveScores(announce);

    useReconnect(() => {
        forget();
        router.reload({ only: ['tournament', 'predictions', 'feed'] });
    });

    return (
        <div className="flex flex-col gap-6 p-4 lg:p-6">
            <header className="flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">
                        {t('Matchday :number', { number: tournament.id })}
                    </h1>
                    <p className="mt-1 text-sm text-muted-foreground">
                        {t(statuses[tournament.status])} · {t('Seed :seed', { seed: tournament.seed })}
                    </p>
                </div>
                <div className="flex gap-2">
                    <Button variant="outline" render={<a href={`/tournaments/${tournament.id}/events.csv`} download />}>
                        <DownloadIcon />
                        {t('Download events')}
                    </Button>
                    {tournament.status !== 'live' && <StartTournament />}
                </div>
            </header>

            {tournament.champion && (
                <p className="flex items-center gap-3 rounded-lg border bg-card p-4 text-lg font-semibold">
                    <TrophyIcon className="size-6 text-(--review)" />
                    <Shirt team={tournament.champion} className="size-6" />
                    {t(':team win the cup', { team: name(tournament.champion.name) })}
                </p>
            )}

            <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_20rem]">
                <div className="flex flex-col gap-6">
                    <Bracket tournament={tournament} scoreOf={scoreOf} />
                    <Feed events={mergeEvents(feed, arrived)} teams={teams} />
                </div>
                <aside className="grid content-start gap-6 md:grid-cols-2 xl:grid-cols-1">
                    {predictions && <Predictions tournament={tournament} predictions={predictions} />}
                    <Scorers scorers={scorers} teams={teams} />
                </aside>
            </div>
        </div>
    );
}
