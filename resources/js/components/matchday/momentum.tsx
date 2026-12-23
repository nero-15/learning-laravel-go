import { useTranslate } from '@/hooks/use-translate';
import { eventLabels } from '@/lib/events';
import type { MatchEvent, Team } from '@/types/matchday';

const attacks = new Set(['goal', 'shot', 'save']);
const height = { goal: 40, shot: 18, save: 24 } as Record<string, number>;

/** Every attack by minute: the home side points up, the away side down, goals reach furthest. */
export function Momentum({ events, home, away }: { events: MatchEvent[]; home: Team; away: Team }) {
    const { t, name } = useTranslate();
    const shown = events.filter((event) => attacks.has(event.kind));

    return (
        <figure>
            <figcaption className="mb-2 text-sm text-muted-foreground">
                {t('Attacks by minute, home above and away below')}
            </figcaption>
            <div className="grid grid-cols-[auto_1fr] gap-x-3">
                <div className="flex flex-col justify-around text-xs">
                    <span>{name(home.name)}</span>
                    <span>{name(away.name)}</span>
                </div>
                <svg viewBox="0 0 720 100" preserveAspectRatio="none" className="h-28 w-full" role="img">
                    <title>{t('Attacks by minute, home above and away below')}</title>
                    <line x1="0" x2="720" y1="50" y2="50" stroke="var(--border)" vectorEffect="non-scaling-stroke" />
                    <line
                        x1="360"
                        x2="360"
                        y1="4"
                        y2="96"
                        stroke="var(--border)"
                        strokeDasharray="3 3"
                        vectorEffect="non-scaling-stroke"
                    />
                    {shown.map((event) => {
                        const side = event.team_id === home.id ? home : away;
                        const size = height[event.kind];
                        const counts = event.kind === 'goal' && !event.disallowed;

                        return (
                            <g key={event.seq}>
                                <rect
                                    x={(event.minute - 1) * 8 + 1}
                                    y={side === home ? 49 - size : 51}
                                    width="6"
                                    height={size}
                                    rx="2"
                                    fill={`var(--team-${side.color})`}
                                    opacity={counts ? 1 : 0.4}
                                />
                                <rect
                                    x={(event.minute - 1) * 8}
                                    y={side === home ? 0 : 50}
                                    width="8"
                                    height="50"
                                    fill="transparent"
                                >
                                    <title>
                                        {`${event.minute}′ ${t(eventLabels[event.kind])} ${name(event.player)}`}
                                    </title>
                                </rect>
                            </g>
                        );
                    })}
                </svg>
                <span />
                <div className="mt-1 flex justify-between text-xs text-muted-foreground tabular-nums">
                    <span>0′</span>
                    <span>45′</span>
                    <span>90′</span>
                </div>
            </div>
        </figure>
    );
}
