import { useTranslate } from '@/hooks/use-translate';
import { cn } from '@/lib/utils';
import type { Team } from '@/types/matchday';

/** The team's shirt. Its name always stands beside it, so color is never the only clue. */
export function Shirt({ team, className }: { team: Team; className?: string }) {
    return (
        <svg viewBox="0 0 24 24" aria-hidden className={cn('size-5 shrink-0', className)}>
            <path
                d="M8 3 2 6.5 4.5 11 7 9.8V21h10V9.8l2.5 1.2L22 6.5 16 3a4 4 0 0 1-8 0Z"
                fill={`var(--team-${team.color})`}
            />
        </svg>
    );
}

export function TeamName({ team, className }: { team: Team; className?: string }) {
    const { name } = useTranslate();

    return (
        <span className={cn('flex min-w-0 items-center gap-2', className)}>
            <Shirt team={team} />
            <span className="truncate">{name(team.name)}</span>
        </span>
    );
}
