import { useForm } from '@inertiajs/react';
import { CheckIcon } from 'lucide-react';

import { Panel, Quiet } from '@/components/matchday/panel';
import { TeamName } from '@/components/matchday/team-mark';
import { useTranslate } from '@/hooks/use-translate';
import { cn } from '@/lib/utils';
import type { Predictions as Data, Team, Tournament } from '@/types/matchday';

export function Predictions({ tournament, predictions }: { tournament: Tournament; predictions: Data }) {
    const { t } = useTranslate();
    const form = useForm({ team_id: 0 });
    const most = Math.max(1, ...Object.values(predictions.votes));

    const pick = (team: Team) => {
        form.transform(() => ({ team_id: team.id }));
        form.post(`/tournaments/${tournament.id}/predictions`, { preserveScroll: true });
    };

    return (
        <Panel title={t('Who will win?')}>
            <Quiet>
                {predictions.open
                    ? t('Pick a team before the semi-finals. You can change your mind until then.')
                    : t('Predictions are closed.')}
            </Quiet>
            <ul className="mt-3 space-y-1">
                {(tournament.teams ?? []).map((team) => {
                    const votes = predictions.votes[team.id] ?? 0;
                    const mine = predictions.mine === team.id;

                    return (
                        <li key={team.id}>
                            <button
                                type="button"
                                disabled={!predictions.open || form.processing}
                                aria-pressed={mine}
                                onClick={() => pick(team)}
                                className={cn(
                                    'relative flex h-9 w-full items-center justify-between overflow-hidden rounded-md border px-2.5 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring',
                                    predictions.open && 'hover:border-foreground/40',
                                    mine && 'border-foreground font-medium',
                                )}
                            >
                                <span
                                    aria-hidden
                                    className="absolute inset-y-0 left-0 bg-muted transition-[width]"
                                    style={{ width: `${(votes / most) * 100}%` }}
                                />
                                <TeamName team={team} className="relative" />
                                <span className="relative flex items-center gap-1.5 text-xs tabular-nums">
                                    {mine && <CheckIcon className="size-3.5" aria-label={t('Your pick')} />}
                                    {t(votes === 1 ? ':count vote' : ':count votes', { count: votes })}
                                </span>
                            </button>
                        </li>
                    );
                })}
            </ul>
            {form.errors.team_id && <p className="mt-2 text-sm text-destructive">{form.errors.team_id}</p>}
        </Panel>
    );
}
