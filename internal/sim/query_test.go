package sim_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"hollowward/internal/content"
	"hollowward/internal/policy"
	"hollowward/internal/sim"
)

func snapshot(t *testing.T, s sim.State) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The queries are asked at every step of whole tenures. Each must leave the
// state exactly as it was, streams included, and each must agree with what
// the rules then do.
func TestQueriesAreReadOnlyAndTrue(t *testing.T) {
	for _, seed := range []uint64{1, 2, 3} {
		g, err := sim.NewGame(seed)
		if err != nil {
			t.Fatal(err)
		}
		forecasts, costs, previews, orders := 0, 0, 0, 0
		promised := map[int]int{} // citizen: the work rate FightCost promised for tomorrow
		for steps := 0; g.State.Phase != sim.PhaseOver; steps++ {
			if steps > 20000 {
				t.Fatalf("seed %d: no end", seed)
			}
			s := g.State
			before := snapshot(t, s)
			c := policy.RepairWorst{}.Next(&s)

			f := sim.Forecast(s)
			var cost sim.WorkCost
			if c.Kind == sim.CmdSendParty {
				for _, id := range c.Citizens {
					cost = sim.FightCost(s, id)
					promised[id] = cost.WorkPct
					costs++
					for r := range cost.Lost {
						if cost.Lost[r] < 0 {
							t.Fatalf("seed %d: sending citizen %d makes the city richer: %v", seed, id, cost.Lost)
						}
					}
				}
			}
			var pre sim.ActPreview
			if c.Kind == sim.CmdAct {
				if pre, err = sim.PreviewAct(s, c.Action, c.Target); err != nil {
					t.Fatalf("seed %d: preview of a legal move: %v", seed, err)
				}
				previews++
			}
			order := s.Initiative()
			if snapshot(t, s) != before || snapshot(t, g.State) != before {
				t.Fatalf("seed %d day %d: a query changed the state", seed, s.Day)
			}

			if s.Phase == sim.PhaseNight && s.Expedition.Fight != nil {
				orders++
				done := 0
				for _, turn := range order {
					if turn.Done {
						done++
					}
					if turn.Now && (turn.Enemy || turn.Index != s.Acting()) {
						t.Fatalf("seed %d: Initiative says %+v acts now, the rules say slot %d", seed, turn, s.Acting())
					}
				}
				if done != s.Expedition.Fight.Turn || len(order) != len(s.Expedition.Fight.Order) {
					t.Fatalf("seed %d: Initiative has %d done of %d, the fight is at turn %d of %d", seed, done, len(order), s.Expedition.Fight.Turn, len(s.Expedition.Fight.Order))
				}
			} else if s.Phase != sim.PhaseNight && order != nil {
				t.Fatalf("seed %d: an order of play with no fight", seed)
			}

			events, err := g.Do(c)
			if err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			switch c.Kind {
			case sim.CmdEndDay:
				forecasts++
				checkForecast(t, seed, f, &g.State, events)
			case sim.CmdAct:
				for _, e := range events {
					if e.Kind != sim.EvCitizenActed {
						continue
					}
					total := pre.Healed
					for _, b := range pre.Blows {
						total += b.Damage
					}
					if total != e.V {
						t.Fatalf("seed %d: preview of %s said %d (%+v), the move did %d", seed, e.ID, total, pre, e.V)
					}
					break
				}
				fell := map[int]bool{}
				for _, e := range events {
					if e.Kind == sim.EvEnemyActed || e.Kind == sim.EvRound {
						break
					}
					if e.Kind == sim.EvEnemyFell {
						fell[e.N] = true
					}
				}
				for _, b := range pre.Blows {
					if b.Falls != fell[b.Enemy] {
						t.Fatalf("seed %d: preview says enemy %d falls=%v, the log says %v", seed, b.Enemy, b.Falls, fell[b.Enemy])
					}
				}
			}
			// The morning after: those who came home unmarked work at the rate promised.
			for _, e := range events {
				if e.Kind == sim.EvNightEnded && g.State.Phase == sim.PhaseDay {
					scarred := map[int]bool{}
					for _, x := range events {
						if x.Kind == sim.EvScarred {
							scarred[x.Citizen] = true
						}
					}
					for id, want := range promised {
						cz := &g.State.Citizens[id]
						if cz.Alive && cz.Exhausted && !scarred[id] && cz.WorkPct() != want {
							t.Fatalf("seed %d: FightCost promised citizen %d would work at %d%%, they work at %d%%", seed, id, want, cz.WorkPct())
						}
					}
					promised = map[int]int{}
				}
			}
		}
		if forecasts < 3 || previews < 10 || orders < 10 || costs < 1 {
			t.Fatalf("seed %d: the tenure asked too little: %d forecasts, %d costs, %d previews, %d orders", seed, forecasts, costs, previews, orders)
		}
	}
}

func checkForecast(t *testing.T, seed uint64, f sim.DayForecast, s *sim.State, events []sim.Event) {
	t.Helper()
	rep := s.Dusk
	if rep == nil {
		t.Fatalf("seed %d: no dusk report after End Day", seed)
	}
	if f.Turned != rep.Turned || f.Neglect != rep.Neglect || f.Before != rep.Before || f.After != rep.After {
		t.Fatalf("seed %d day %d: forecast %v at %d, Dreamer %d to %d; dusk %v at %d, %d to %d",
			seed, s.Day, f.Turned, f.Neglect, f.Before, f.After, rep.Turned, rep.Neglect, rep.Before, rep.After)
	}
	if !reflect.DeepEqual(f.Causes, rep.Causes) || !reflect.DeepEqual(f.Rise, rep.Rise) {
		t.Fatalf("seed %d day %d: forecast causes or rise differ from the dusk report", seed, s.Day)
	}
	if f.LidBreaks != (s.Outcome == sim.LostLid) {
		t.Fatalf("seed %d day %d: forecast LidBreaks=%v, outcome %q", seed, s.Day, f.LidBreaks, s.Outcome)
	}
	var made [content.NumDistricts]content.Cost
	worked := 0
	for _, e := range events {
		switch e.Kind {
		case sim.EvProduced:
			for r := content.Resource(0); r < content.NumResources; r++ {
				if r.String() == e.ID {
					made[e.District][r] = e.N
				}
			}
		case sim.EvStewardWorked:
			worked++
			p := f.Stewards[e.V]
			if !p.Posted || p.District != e.District || p.Need.Slug() != e.ID || p.NeedGain != e.N {
				t.Fatalf("seed %d day %d: steward %d forecast %+v, did %s +%d in the %s", seed, s.Day, e.V, p, e.ID, e.N, e.District)
			}
		case sim.EvRepaired:
			p := f.Stewards[e.V]
			if p.Building < 0 || content.Districts[e.District].Buildings[p.Building].Slug != e.ID || p.BuildingGain != e.N {
				t.Fatalf("seed %d day %d: steward %d forecast %+v, repaired %s +%d", seed, s.Day, e.V, p, e.ID, e.N)
			}
		}
	}
	posted := 0
	for _, p := range f.Stewards {
		if p.Posted {
			posted++
		}
	}
	if posted != worked {
		t.Fatalf("seed %d day %d: forecast has %d stewards at work, %d worked", seed, s.Day, posted, worked)
	}
	if made != f.Output {
		t.Fatalf("seed %d day %d: forecast output %v, made %v", seed, s.Day, f.Output, made)
	}
}

// A tie for the most neglected district is broken by a seeded draw. The
// forecast makes the same draw on its copy, so it names the same district.
func TestForecastBreaksTiesAsDuskWill(t *testing.T) {
	for seed := uint64(1); seed <= 40; seed++ {
		g, err := sim.NewGame(seed)
		if err != nil {
			t.Fatal(err)
		}
		s := g.State
		for d := range s.Districts {
			s.Districts[d].Needs = [content.NumNeeds]int{30, 30, 30}
		}
		s.Card.Resolved = true
		f := sim.Forecast(s)
		next, _, err := sim.Apply(s, sim.EndDay())
		if err != nil {
			t.Fatal(err)
		}
		if !f.Turned.Valid() || f.Turned != next.Dusk.Turned {
			t.Fatalf("seed %d: forecast %v, dusk %v", seed, f.Turned, next.Dusk.Turned)
		}
	}
}

// With the day's card unanswered End Day is refused, and the forecast still
// answers: as things stand.
func TestForecastWithTheCardUnanswered(t *testing.T) {
	g, err := sim.NewGame(7)
	if err != nil {
		t.Fatal(err)
	}
	s := g.State
	if s.Card == nil || s.Card.Resolved {
		t.Fatal("day 1 should open with an unanswered card")
	}
	if _, _, err := sim.Apply(s, sim.EndDay()); err == nil {
		t.Fatal("End Day should be refused")
	}
	before := snapshot(t, s)
	f := sim.Forecast(s)
	if snapshot(t, s) != before {
		t.Fatal("the forecast changed the state")
	}
	if f.After <= f.Before || len(f.Rise) == 0 {
		t.Fatalf("the Dreamer always rises at dusk: %+v", f)
	}
	s.Card.Resolved = true
	if got := sim.Forecast(s); !reflect.DeepEqual(got, f) {
		t.Fatal("answering a card without effects should not change the forecast")
	}
}

func TestQueriesOutsideTheirPhase(t *testing.T) {
	g, _ := sim.NewGame(3)
	if _, err := sim.PreviewAct(g.State, sim.ActAttack, 0); err == nil {
		t.Error("a preview by day should be refused")
	}
	if c := sim.FightCost(g.State, -1); c != (sim.WorkCost{}) {
		t.Errorf("no such citizen costs %+v", c)
	}
	var none sim.State
	if f := sim.Forecast(none); f.Turned != content.NoDistrict || f.Rise != nil {
		t.Errorf("no tenure, no forecast: %+v", f)
	}
}
