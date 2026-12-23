import { useForm } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { secondsUntil, useNow } from '@/hooks/use-now';
import { useTranslate } from '@/hooks/use-translate';
import type { Match, MatchEvent, Score, Team } from '@/types/matchday';

type Props = { match: Match; score: Score; goal?: MatchEvent; teams: Team[] };

/** Asks whoever is watching to rule on a tight goal while the match waits. */
export function Review({ match, score, goal, teams }: Props) {
    const { t, name } = useTranslate();
    const now = useNow(true, 250);
    const form = useForm({ decision: '' });
    const left = secondsUntil(score.review_closes_at, now);
    const team = teams.find(({ id }) => id === goal?.team_id);

    const decide = (decision: 'stand' | 'overturn') => {
        form.transform(() => ({ decision }));
        form.post(`/matches/${match.id}/reviews/${score.review_seq}`, { preserveScroll: true });
    };

    return (
        <section role="alert" className="rounded-lg border-2 border-(--review) bg-card p-5">
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div>
                    <h2 className="font-semibold">{t('The video referee is asking you')}</h2>
                    {goal && team && (
                        <p className="mt-1 text-sm text-muted-foreground">
                            {t('Minute :minute, :player of :team. If nobody decides, the goal stands.', {
                                minute: goal.minute,
                                player: name(goal.player),
                                team: name(team.name),
                            })}
                        </p>
                    )}
                </div>
                <div className="flex items-center gap-2">
                    <span className="mr-2 text-sm tabular-nums">{t(':seconds seconds left', { seconds: left })}</span>
                    <Button disabled={form.processing || left === 0} onClick={() => decide('stand')}>
                        {t('Let it stand')}
                    </Button>
                    <Button
                        variant="outline"
                        disabled={form.processing || left === 0}
                        onClick={() => decide('overturn')}
                    >
                        {t('Take it back')}
                    </Button>
                </div>
            </div>
            {form.errors.decision && <p className="mt-3 text-sm text-destructive">{form.errors.decision}</p>}
        </section>
    );
}
