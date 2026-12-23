import type { Text } from '@/hooks/use-translate';
import type { EventKind, MatchEvent } from '@/types/matchday';

export const eventLabels: Record<EventKind, Text> = {
    kick_off: 'Kick-off',
    shot: 'Shot',
    save: 'Save',
    card: 'Card',
    goal: 'Goal',
    disallowed: 'Goal disallowed',
    half_time: 'Half time',
    full_time: 'Full time',
    shootout: 'Shootout',
};

export const rounds: Text[] = ['Quarter-finals', 'Semi-finals', 'Final'];

const keyOf = (event: MatchEvent) => `${event.match_id}:${event.seq}`;

/** Adds arriving events in front; an event that arrives again replaces itself. */
export function mergeEvents(known: MatchEvent[], arrived: MatchEvent[]): MatchEvent[] {
    const fresh = new Map(arrived.map((event) => [keyOf(event), event]));
    const kept = known.map((event) => fresh.get(keyOf(event)) ?? event);
    const existing = new Set(known.map(keyOf));

    return [...arrived.filter((event) => !existing.has(keyOf(event))).toReversed(), ...kept];
}
