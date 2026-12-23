import { Link } from '@inertiajs/react';

import { TeamName } from '@/components/matchday/team-mark';
import { Badge } from '@/components/ui/badge';
import { useTranslate } from '@/hooks/use-translate';
import { rounds } from '@/lib/events';
import { cn } from '@/lib/utils';
import type { Match, Score, Team, Tournament } from '@/types/matchday';

type Props = { tournament: Tournament; scoreOf: (match: Match) => Score };

export function Bracket({ tournament, scoreOf }: Props) {
    const { t } = useTranslate();
    const teams = new Map((tournament.teams ?? []).map((team) => [team.id, team]));

    return (
        <div className="grid gap-6 lg:grid-cols-3 lg:gap-8">
            {rounds.map((round, index) => (
                <section key={round} className="flex flex-col">
                    <h2 className="mb-3 text-sm font-semibold">{t(round)}</h2>
                    <ol className="flex flex-1 flex-col justify-around gap-3">
                        {(tournament.matches ?? [])
                            .filter((match) => match.round === index + 1)
                            .map((match) => (
                                <li key={match.id}>
                                    <MatchCard match={match} score={scoreOf(match)} teams={teams} />
                                </li>
                            ))}
                    </ol>
                </section>
            ))}
        </div>
    );
}

function MatchCard({ match, score, teams }: { match: Match; score: Score; teams: Map<number, Team> }) {
    const home = teams.get(match.home_team_id ?? 0);
    const away = teams.get(match.away_team_id ?? 0);
    const played = score.status !== 'scheduled';
    const side = (goals: number, penalties: number | null) => ({ goals, penalties, played });
    const decided = score.status === 'finished';
    const homeWon = decided && beats(score.home, score.away, score.home_penalties, score.away_penalties);

    const card = (
        <article
            className={cn(
                'relative overflow-hidden rounded-lg border bg-card p-3 transition-colors',
                played && 'hover:bg-accent',
                score.review_seq !== null && 'border-(--review)',
            )}
        >
            <Side team={home} {...side(score.home, score.home_penalties)} lost={decided && !homeWon} />
            <Side team={away} {...side(score.away, score.away_penalties)} lost={decided && homeWon} />
            <Progress score={score} />
        </article>
    );

    return played ? (
        <Link href={`/matches/${match.id}`} prefetch className="block rounded-lg">
            {card}
        </Link>
    ) : (
        card
    );
}

function beats(own: number, other: number, ownPenalties: number | null, otherPenalties: number | null) {
    return own === other ? (ownPenalties ?? 0) > (otherPenalties ?? 0) : own > other;
}

type SideProps = { team?: Team; goals: number; penalties: number | null; played: boolean; lost: boolean };

function Side({ team, goals, penalties, played, lost }: SideProps) {
    const { t } = useTranslate();

    return (
        <div className={cn('flex h-8 items-center justify-between gap-3', lost && 'text-muted-foreground')}>
            {team ? (
                <TeamName team={team} className={cn('text-sm', !lost && 'font-medium')} />
            ) : (
                <span className="text-sm text-muted-foreground">{t('Waiting for a winner')}</span>
            )}
            {played && (
                <span className="flex items-baseline gap-1.5 tabular-nums">
                    {penalties !== null && <span className="text-xs text-muted-foreground">({penalties})</span>}
                    <span key={goals} className="score-pop text-xl leading-none font-semibold">
                        {goals}
                    </span>
                </span>
            )}
        </div>
    );
}

function Progress({ score }: { score: Score }) {
    const { t } = useTranslate();

    if (score.review_seq !== null) {
        return <Badge className="mt-2 bg-(--review) text-black">{t('Goal under review')}</Badge>;
    }
    if (score.status !== 'live') {
        const text = score.status === 'finished' ? 'Full time' : 'Not started';

        return <p className="mt-2 text-xs text-muted-foreground">{t(text)}</p>;
    }

    return (
        <div className="mt-2 flex items-center gap-2 text-xs tabular-nums">
            <span className="h-1 flex-1 overflow-hidden rounded-full bg-muted">
                <span
                    className="block h-full rounded-full bg-(--live) transition-[width] duration-700"
                    style={{ width: `${(score.minute / 90) * 100}%` }}
                />
            </span>
            {t(':minute min', { minute: score.minute })}
        </div>
    );
}
