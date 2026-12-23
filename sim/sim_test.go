package sim

import (
	"reflect"
	"slices"
	"testing"
)

func final(seed int64) Fixture {
	teams := Draw(seed)

	return Fixture{Seed: seed, Round: 3, Slot: 0, Home: teams[0], Away: teams[7]}
}

func TestTheSameSeedGivesTheSameTournament(t *testing.T) {
	t.Parallel()
	if !reflect.DeepEqual(Draw(42), Draw(42)) {
		t.Error("two draws of seed 42 differ")
	}
	if reflect.DeepEqual(Draw(42), Draw(43)) {
		t.Error("seeds 42 and 43 drew the same teams")
	}
	for n := range Segments {
		if !reflect.DeepEqual(final(42).Segment(n), final(42).Segment(n)) {
			t.Errorf("segment %d of seed 42 differs between calls", n)
		}
	}
}

func TestADrawHasEightDistinctTeams(t *testing.T) {
	t.Parallel()
	for seed := range int64(200) {
		names, colors := map[string]bool{}, map[int]bool{}
		for _, team := range Draw(seed) {
			names[team.Name], colors[team.Color] = true, true
		}
		if len(names) != Teams || len(colors) != Teams {
			t.Fatalf("seed %d drew %d names and %d colors", seed, len(names), len(colors))
		}
	}
}

func TestInventedNamesDoNotRepeat(t *testing.T) {
	t.Parallel()
	if unique := slices.Compact(slices.Sorted(slices.Values(surnames))); len(unique) != len(surnames) {
		t.Error("a surname repeats")
	}
}

func TestEventsStayInOrderAndInsideTheirSegment(t *testing.T) {
	t.Parallel()
	for seed := range int64(200) {
		last := 0
		for n := range Segments {
			for _, event := range final(seed).Segment(n) {
				if event.Seq <= last || event.Minute <= n*SegmentMinutes || event.Minute > (n+1)*SegmentMinutes {
					t.Fatalf("seed %d segment %d has a misplaced event: %+v", seed, n, event)
				}
				last = event.Seq
			}
		}
	}
}

func TestShootoutsAlwaysHaveAWinner(t *testing.T) {
	t.Parallel()
	for seed := range int64(500) {
		if home, away := final(seed).Shootout(); home == away {
			t.Fatalf("seed %d ended level at %d", seed, home)
		}
	}
}

func TestScoresLookLikeFootball(t *testing.T) {
	t.Parallel()
	goals := 0
	for seed := range int64(1000) {
		goals += len(final(seed).Goals())
	}
	if goals < 2500 || goals > 3600 {
		t.Errorf("1,000 matches had %d goals, want 2.5 to 3.6 each", goals)
	}
}
