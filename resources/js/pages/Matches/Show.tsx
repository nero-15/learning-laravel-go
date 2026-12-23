import { Deferred, Head, Link, router } from '@inertiajs/react';
import { useEchoPublic } from '@laravel/echo-react';
import { ArrowLeftIcon } from 'lucide-react';
import { useState } from 'react';

import { Momentum } from '@/components/matchday/momentum';
import { Panel, Quiet } from '@/components/matchday/panel';
import { Review } from '@/components/matchday/review';
import { Scoreboard } from '@/components/matchday/scoreboard';
import { Shirt } from '@/components/matchday/team-mark';
import { useReconnect } from '@/hooks/use-reconnect';
import { useTranslate } from '@/hooks/use-translate';
import { eventLabels, mergeEvents, rounds } from '@/lib/events';
import { cn } from '@/lib/utils';
import type { Match, MatchAdvanced, MatchEvent, Report, Score, Team } from '@/types/matchday';

type Props = {
    match: Match & { home: Team; away: Team };
    score: Score;
    events: MatchEvent[];
    report: Report | null;
    views?: number;
};

export default function Show({ match, score, events, report, views }: Props) {
    const { t, name } = useTranslate();
    const [arrived, setArrived] = useState<MatchEvent[]>([]);
    const teams = [match.home, match.away];
    const timeline = mergeEvents(events, arrived);

    useEchoPublic<MatchAdvanced>(`matches.${match.id}`, 'MatchAdvanced', (event) => {
        setArrived((known) => mergeEvents(known, event.events));
    });
    useReconnect(() => router.reload({ only: ['score', 'events', 'report'] }));

    return (
        <>
            <Head title={`${name(match.home.name)} – ${name(match.away.name)}`} />
            <div className="mx-auto flex w-full max-w-5xl flex-col gap-6 p-4 lg:p-6">
                <div className="flex items-center justify-between text-sm">
                    <Link
                        href={`/tournaments/${match.tournament_id}`}
                        className="flex items-center gap-1.5 text-muted-foreground hover:text-foreground"
                    >
                        <ArrowLeftIcon className="size-4" />
                        {t('Back to the tournament')}
                    </Link>
                    <h1 className="font-semibold">{t(rounds[match.round - 1])}</h1>
                    <span className="text-muted-foreground tabular-nums">
                        <Deferred data="views" fallback={<span />}>
                            <>{t(views === 1 ? ':count view' : ':count views', { count: views ?? 0 })}</>
                        </Deferred>
                    </span>
                </div>

                <Scoreboard home={match.home} away={match.away} score={score} />
                {score.review_seq !== null && (
                    <Review
                        key={score.review_seq}
                        match={match}
                        score={score}
                        goal={timeline.find((event) => event.seq === score.review_seq)}
                        teams={teams}
                    />
                )}
                <MatchReport report={report} finished={score.status === 'finished'} />
                <Panel title={t('How it went')}>
                    <Momentum events={timeline} home={match.home} away={match.away} />
                </Panel>
                <Panel title={t('All events')}>
                    <Timeline events={timeline} teams={teams} />
                </Panel>
            </div>
        </>
    );
}

function MatchReport({ report, finished }: { report: Report | null; finished: boolean }) {
    const { t, locale } = useTranslate();

    if (!report) {
        return (
            <Panel title={t('Match report')}>
                <Quiet>{t(finished ? 'The newsroom is writing.' : 'The report arrives after full time.')}</Quiet>
            </Panel>
        );
    }
    const story = report.stories[locale];

    return (
        <Panel title={t('Match report')}>
            <h3 className="text-xl font-semibold">{story.headline}</h3>
            <p className="mt-2 leading-relaxed">{story.body}</p>
            <p className="mt-3 text-xs text-muted-foreground">
                {report.provider === 'template'
                    ? t('Written from a template, without AI')
                    : t('Written by AI (:model)', { model: report.model })}
            </p>
        </Panel>
    );
}

function Timeline({ events, teams }: { events: MatchEvent[]; teams: Team[] }) {
    const { t, name } = useTranslate();

    if (events.length === 0) {
        return <Quiet>{t('Nothing has happened yet.')}</Quiet>;
    }

    return (
        <ol className="divide-y text-sm">
            {events.map((event) => {
                const team = teams.find(({ id }) => id === event.team_id);

                return (
                    <li key={event.seq} className="flex items-center gap-3 py-2">
                        <span className="w-8 text-right text-muted-foreground tabular-nums">{event.minute}′</span>
                        {team ? <Shirt team={team} className="size-4" /> : <span className="size-4" />}
                        <span
                            className={cn(
                                event.kind === 'goal' && 'font-semibold',
                                event.disallowed && 'text-muted-foreground line-through',
                            )}
                        >
                            {t(eventLabels[event.kind])}
                        </span>
                        {team && (
                            <span className="text-muted-foreground">
                                {name(event.player)} · {name(team.name)}
                            </span>
                        )}
                    </li>
                );
            })}
        </ol>
    );
}

Show.layout = {
    breadcrumbs: [
        { title: 'Tournaments', href: '/tournaments' },
        { title: 'Match', href: '#' },
    ],
};
