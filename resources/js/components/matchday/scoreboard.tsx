import { Shirt } from '@/components/matchday/team-mark';
import { useTranslate } from '@/hooks/use-translate';
import type { Score, Team } from '@/types/matchday';

/** A stadium board: dark in both themes, with the digits doing the talking. */
export function Scoreboard({ home, away, score }: { home: Team; away: Team; score: Score }) {
    const { t } = useTranslate();
    const clock =
        score.status === 'live'
            ? t(':minute min', { minute: score.minute })
            : t(score.status === 'finished' ? 'Full time' : 'Not started');

    return (
        <section className="grid grid-cols-[1fr_auto_1fr] items-center gap-3 rounded-lg bg-neutral-950 px-4 py-8 text-neutral-50 sm:gap-8 sm:px-8">
            <Side team={home} />
            <div className="text-center">
                <p className="flex items-center gap-3 text-6xl leading-none font-semibold tabular-nums sm:gap-5 sm:text-8xl">
                    <span key={`home${score.home}`} className="score-pop">
                        {score.home}
                    </span>
                    <span className="text-3xl text-neutral-500 sm:text-5xl">–</span>
                    <span key={`away${score.away}`} className="score-pop">
                        {score.away}
                    </span>
                </p>
                {score.home_penalties !== null && (
                    <p className="mt-3 text-sm text-neutral-300 tabular-nums">
                        {t('Penalties :score', { score: `${score.home_penalties}–${score.away_penalties}` })}
                    </p>
                )}
                <p className="mt-4 text-sm font-medium text-(--clock) tabular-nums">{clock}</p>
            </div>
            <Side team={away} />
        </section>
    );
}

function Side({ team }: { team: Team }) {
    const { name } = useTranslate();

    return (
        <div className="flex min-w-0 flex-col items-center gap-3">
            <Shirt team={team} className="size-12 sm:size-16" />
            <p className="max-w-full truncate text-base font-semibold sm:text-xl">{name(team.name)}</p>
        </div>
    );
}
