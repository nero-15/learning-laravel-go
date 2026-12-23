// Package sim decides every tournament from its seed. It performs no I/O: the
// same arguments always give the same teams, events, and shootouts.
package sim

import (
	"hash/fnv"
	"math/rand/v2"
)

const (
	Teams          = 8
	Rounds         = 3
	Segments       = 18
	SegmentMinutes = 5
	squadSize      = 11
)

type Team struct {
	Name     string
	Short    string
	Color    int
	Strength int
	Squad    []string
}

type Kind string

const (
	KickOff    Kind = "kick_off"
	Shot       Kind = "shot"
	Save       Kind = "save"
	Card       Kind = "card"
	Goal       Kind = "goal"
	Disallowed Kind = "disallowed"
	HalfTime   Kind = "half_time"
	FullTime   Kind = "full_time"
	Shootout   Kind = "shootout"
)

type Side int

const (
	Neither Side = iota
	Home
	Away
)

type Event struct {
	Seq    int
	Minute int
	Kind   Kind
	Side   Side
	Player string
	// Tight marks a goal close enough to send to the video referee.
	Tight bool
}

// Fixture is one match of a seeded tournament.
type Fixture struct {
	Seed  int64
	Round int
	Slot  int
	Home  Team
	Away  Team
}

// SeqAt numbers an event by its minute, leaving room for the ones that follow
// from it, such as a goal the video referee disallows.
func SeqAt(minute, offset int) int {
	return minute*10 + offset
}

// Draw returns the eight teams of a tournament in bracket order.
func Draw(seed int64) []Team {
	random := source(seed, "draw")
	order := random.Perm(len(towns))
	colors := random.Perm(Teams)

	teams := make([]Team, Teams)
	for i := range teams {
		town := towns[order[i]]
		teams[i] = Team{
			Name:     town.name,
			Short:    town.short,
			Color:    colors[i],
			Strength: 60 + random.IntN(31),
			Squad:    squad(random),
		}
	}

	return teams
}

// Segment returns what happens in the nth five minutes of the match, from 0.
func (f Fixture) Segment(n int) []Event {
	random := source(f.Seed, "segment", f.Round, f.Slot, n)
	events := []Event{}

	for minute := n*SegmentMinutes + 1; minute <= (n+1)*SegmentMinutes; minute++ {
		if event, happened := f.minute(random, minute); happened {
			events = append(events, event)
		}
	}
	if n == Segments/2-1 {
		events = append(events, Event{Seq: SeqAt(45, 5), Minute: 45, Kind: HalfTime})
	}

	return events
}

// Shootout returns the penalties each side scores. It never ends level.
func (f Fixture) Shootout() (home, away int) {
	random := source(f.Seed, "shootout", f.Round, f.Slot)

	for kick := 1; ; kick++ {
		if random.Float64() < 0.75 {
			home++
		}
		if random.Float64() < 0.75 {
			away++
		}
		if kick >= 5 && home != away {
			return home, away
		}
	}
}

// Goals returns every goal of the match, before any video review.
func (f Fixture) Goals() []Event {
	goals := []Event{}
	for n := range Segments {
		for _, event := range f.Segment(n) {
			if event.Kind == Goal {
				goals = append(goals, event)
			}
		}
	}

	return goals
}

func (f Fixture) minute(random *rand.Rand, minute int) (Event, bool) {
	side, team := Home, f.Home
	if random.Float64() > f.homeShare() {
		side, team = Away, f.Away
	}

	event := Event{
		Seq:    SeqAt(minute, 0),
		Minute: minute,
		Side:   side,
		Player: team.Squad[random.IntN(len(team.Squad))],
	}

	switch roll := random.Float64(); {
	case roll < 0.034:
		event.Kind = Goal
		event.Tight = random.Float64() < 0.4
	case roll < 0.12:
		event.Kind = Shot
	case roll < 0.18:
		event.Kind = Save
	case roll < 0.20:
		event.Kind = Card
	default:
		return Event{}, false
	}

	return event, true
}

// homeShare is the chance that a given minute belongs to the home side.
func (f Fixture) homeShare() float64 {
	home := float64(f.Home.Strength * f.Home.Strength)
	away := float64(f.Away.Strength * f.Away.Strength)

	return home / (home + away)
}

func squad(random *rand.Rand) []string {
	players := make([]string, squadSize)
	for i, n := range random.Perm(len(surnames))[:squadSize] {
		players[i] = surnames[n]
	}

	return players
}

func source(seed int64, scope string, parts ...int) *rand.Rand {
	hash := fnv.New64a()
	hash.Write([]byte(scope))
	for _, part := range parts {
		hash.Write([]byte{byte(part)})
	}

	return rand.New(rand.NewPCG(uint64(seed), hash.Sum64()))
}
