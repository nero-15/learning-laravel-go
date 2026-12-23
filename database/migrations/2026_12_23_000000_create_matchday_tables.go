package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMatchdayTables(ctx context.Context) error {
	for _, create := range []func(context.Context) error{
		createTournaments, createTeams, createMatches, createMatchEvents,
		createMatchReports, createPredictions, createViewCounts,
	} {
		if err := create(ctx); err != nil {
			return err
		}
	}

	return nil
}

func createTournaments(ctx context.Context) error {
	return schema.Create(ctx, "tournaments", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("seed")
		table.String("status").Index()
		table.Integer("segment_seconds")
		table.String("run_id").Length(36).Unique()
		table.ForeignID("champion_team_id").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()
	})
}

func createTeams(ctx context.Context) error {
	return schema.Create(ctx, "teams", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tournament_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("short").Length(3)
		table.SmallInteger("color")
		table.SmallInteger("strength")
		table.JSONB("squad")
		table.Timestamps()
		table.Unique("tournament_id", "name")
	})
}

func createMatches(ctx context.Context) error {
	return schema.Create(ctx, "matches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tournament_id").Constrained().CascadeOnDelete()
		table.SmallInteger("round")
		table.SmallInteger("slot")
		table.ForeignID("home_team_id").Nullable().References("teams").CascadeOnDelete()
		table.ForeignID("away_team_id").Nullable().References("teams").CascadeOnDelete()
		table.SmallInteger("home_score")
		table.SmallInteger("away_score")
		table.SmallInteger("home_penalties").Nullable()
		table.SmallInteger("away_penalties").Nullable()
		table.SmallInteger("minute")
		table.String("status")
		table.ForeignID("winner_team_id").Nullable().References("teams").CascadeOnDelete()
		table.String("run_id").Length(36).Nullable()
		table.Integer("review_seq").Nullable()
		table.Timestamp("review_closes_at").Nullable()
		table.String("review_decision").Nullable()
		table.Timestamps()
		table.Unique("tournament_id", "round", "slot")
	})
}

func createMatchEvents(ctx context.Context) error {
	return schema.Create(ctx, "match_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("match_id").Constrained().CascadeOnDelete()
		table.Integer("seq")
		table.SmallInteger("minute")
		table.String("kind")
		table.ForeignID("team_id").Nullable().References("teams").CascadeOnDelete()
		table.String("player")
		table.Boolean("disallowed").Default(false)
		table.Timestamps()
		table.Unique("match_id", "seq")
	})
}

func createMatchReports(ctx context.Context) error {
	return schema.Create(ctx, "match_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("match_id").Unique().Constrained().CascadeOnDelete()
		table.JSONB("stories")
		table.String("provider")
		table.String("model_name")
		table.Timestamps()
	})
}

func createPredictions(ctx context.Context) error {
	return schema.Create(ctx, "predictions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tournament_id").Constrained().CascadeOnDelete()
		table.String("visitor").Length(36)
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("tournament_id", "visitor")
	})
}

func createViewCounts(ctx context.Context) error {
	return schema.Create(ctx, "view_counts", func(table *schema.Blueprint) {
		table.ForeignID("match_id").Primary().Constrained().CascadeOnDelete()
		table.BigInteger("views")
	})
}
