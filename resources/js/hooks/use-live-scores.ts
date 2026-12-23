import { useEchoPublic } from '@laravel/echo-react';
import { useState } from 'react';

import type { Match, MatchAdvanced, Score } from '@/types/matchday';

const progress = { scheduled: 0, live: 1, finished: 2 };

/** Keeps the newest score of every match, straight from the broadcasts. */
export function useLiveScores(onAdvance: (event: MatchAdvanced) => void) {
    const [scores, setScores] = useState<Record<number, Score>>({});

    useEchoPublic<MatchAdvanced>('matches', 'MatchAdvanced', (event) => {
        setScores((known) => ({ ...known, [event.match_id]: event.score }));
        onAdvance(event);
    });

    return {
        scoreOf: (match: Match) => newer(scoreIn(match), scores[match.id]),
        forget: () => setScores({}),
    };
}

export function scoreIn(match: Match): Score {
    return {
        home: match.home_score,
        away: match.away_score,
        home_penalties: match.home_penalties,
        away_penalties: match.away_penalties,
        minute: match.minute,
        status: match.status,
        review_seq: match.review_seq,
        review_closes_at: match.review_closes_at,
    };
}

function newer(loaded: Score, broadcast: Score | undefined): Score {
    if (!broadcast || progress[loaded.status] > progress[broadcast.status] || loaded.minute > broadcast.minute) {
        return loaded;
    }

    return broadcast;
}
