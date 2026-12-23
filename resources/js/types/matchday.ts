export type MatchStatus = 'scheduled' | 'live' | 'finished';

export type EventKind =
    | 'kick_off'
    | 'shot'
    | 'save'
    | 'card'
    | 'goal'
    | 'disallowed'
    | 'half_time'
    | 'full_time'
    | 'shootout';

export type Team = {
    id: number;
    name: string;
    short: string;
    color: number;
    strength: number;
};

/** The part of a match that changes while it's played, as `events.Score` sends it. */
export type Score = {
    home: number;
    away: number;
    home_penalties: number | null;
    away_penalties: number | null;
    minute: number;
    status: MatchStatus;
    review_seq: number | null;
    review_closes_at: string | null;
};

export type Match = {
    id: number;
    tournament_id: number;
    round: number;
    slot: number;
    home_team_id: number | null;
    away_team_id: number | null;
    home_score: number;
    away_score: number;
    home_penalties: number | null;
    away_penalties: number | null;
    minute: number;
    status: MatchStatus;
    winner_team_id: number | null;
    review_seq: number | null;
    review_closes_at: string | null;
    home?: Team;
    away?: Team;
};

export type MatchEvent = {
    match_id: number;
    seq: number;
    minute: number;
    kind: EventKind;
    team_id: number | null;
    player: string;
    disallowed: boolean;
};

export type Tournament = {
    id: number;
    seed: number;
    status: 'live' | 'finished' | 'abandoned';
    champion_team_id: number | null;
    created_at: string;
    teams?: Team[];
    matches?: Match[];
    champion?: Team | null;
};

export type Predictions = {
    open: boolean;
    mine: number | null;
    votes: Record<string, number>;
};

export type Scorer = { player: string; team_id: number; goals: number };

export type Story = { headline: string; body: string };

export type Report = {
    stories: { ja: Story; en: Story };
    provider: string;
    model: string;
};

export type MatchAdvanced = { match_id: number; score: Score; events: MatchEvent[] };

export type Run = {
    id: string;
    workflow: string;
    status: 'pending' | 'running' | 'waiting' | 'completed' | 'failed' | 'cancelled';
    created_at: string;
    finished_at?: string;
    match_id: string;
    steps: RunStep[];
};

export type RunStep = {
    kind: 'step' | 'sleep' | 'wait' | 'inbox';
    name: string;
    status: string;
    tries: number;
    wake_at?: string;
    started_at: string;
    finished_at?: string;
};

export type BoardProps = {
    tournament: Tournament | null;
    predictions: Predictions | null;
    feed: MatchEvent[];
    scorers?: Scorer[] | null;
};
