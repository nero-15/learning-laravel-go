import { Link } from '@inertiajs/react';

import { Panel, Quiet } from '@/components/matchday/panel';
import { Shirt } from '@/components/matchday/team-mark';
import { useTranslate } from '@/hooks/use-translate';
import { eventLabels } from '@/lib/events';
import { cn } from '@/lib/utils';
import type { MatchEvent, Team } from '@/types/matchday';

const LENGTH = 8;

export function Feed({ events, teams }: { events: MatchEvent[]; teams: Team[] }) {
    const { t, name } = useTranslate();
    const teamOf = (event: MatchEvent) => teams.find((team) => team.id === event.team_id);
    const shown = events.filter((event) => event.team_id !== null).slice(0, LENGTH);

    return (
        <Panel title={t('As it happens')}>
            {shown.length === 0 && <Quiet>{t('Nothing has happened yet.')}</Quiet>}
            <ol className="-mx-2" aria-live="polite">
                {shown.map((event) => {
                    const team = teamOf(event);

                    return (
                        <li key={`${event.match_id}:${event.seq}`} className="feed-in">
                            <Link
                                href={`/matches/${event.match_id}`}
                                className={cn(
                                    'flex items-center gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-accent',
                                    event.kind === 'goal' && !event.disallowed && 'font-semibold',
                                )}
                            >
                                <span className="w-7 shrink-0 text-right text-xs text-muted-foreground tabular-nums">
                                    {event.minute}′
                                </span>
                                {team && <Shirt team={team} className="size-4" />}
                                <span className={cn('shrink-0', event.disallowed && 'line-through')}>
                                    {t(eventLabels[event.kind])}
                                </span>
                                <span className="truncate text-muted-foreground">
                                    {name(event.player)}
                                    {team && ` · ${name(team.name)}`}
                                </span>
                            </Link>
                        </li>
                    );
                })}
            </ol>
        </Panel>
    );
}
