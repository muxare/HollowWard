package model

import (
	"strings"
	"testing"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// The glance test: from the city view model alone, with nothing hovered or
// opened, the player can tell which district turns tonight and why, how far
// the Dreamer rises, what each steward is doing, which buildings are ruined
// or kept, who is exhausted or dead, and what the city makes today. Each fact
// is checked against the sim at five points in each of three tenures.
func TestCityPassesTheGlanceTest(t *testing.T) {
	for _, seed := range []uint64{1, 2, 3} {
		points := map[int]bool{}
		l := &sim.Ledger{}
		play(t, seed, func(g *sim.Game, next sim.Command) {
			s := &g.State
			if s.Phase != sim.PhaseDay || next.Kind != sim.CmdEndDay {
				return
			}
			ch := NewChoices()
			city := NewCity(g, ch)
			after, events, err := sim.Apply(*s, next)
			if err != nil {
				t.Fatal(err)
			}
			rep := after.Dusk

			// Which district turns tonight, and why.
			if city.Forecast.Turns != rep.Turned || city.Forecast.Quiet != !rep.Turned.Valid() {
				t.Fatalf("seed %d day %d: forecast %v, dusk %v", seed, s.Day, city.Forecast.Turns, rep.Turned)
			}
			marked := 0
			for _, d := range city.Districts {
				if d.TurnsTonight {
					marked++
					if d.ID != rep.Turned {
						t.Fatalf("the banner is on the %s; the %s turned", d.ID, rep.Turned)
					}
				}
			}
			if rep.Turned.Valid() {
				if marked != 1 || len(city.Forecast.Chips) != len(rep.Causes) || len(rep.Causes) == 0 {
					t.Fatalf("seed %d day %d: %d banners, %d chips for %d causes", seed, s.Day, marked, len(city.Forecast.Chips), len(rep.Causes))
				}
				for i, c := range rep.Causes {
					if city.Forecast.Chips[i].ID != c.ID || city.Forecast.Chips[i].Value != c.ValueAtGeneration {
						t.Fatalf("chip %d is %+v, the cause was %+v", i, city.Forecast.Chips[i], c)
					}
				}
				if !strings.Contains(city.Forecast.Text, rep.Turned.String()) {
					t.Fatalf("forecast text %q does not name the %s", city.Forecast.Text, rep.Turned)
				}
			} else if marked != 0 || city.Forecast.Headline != "A quiet night" {
				t.Fatalf("a quiet night with %d banners and headline %q", marked, city.Forecast.Headline)
			}

			// How far the Dreamer rises, in parts.
			if city.Forecast.Total != rep.After-rep.Before || len(city.Forecast.Parts) != len(rep.Rise) {
				t.Fatalf("forecast rise %d in %d parts; it rose %d in %d", city.Forecast.Total, len(city.Forecast.Parts), rep.After-rep.Before, len(rep.Rise))
			}
			if !strings.Contains(city.Forecast.Text, "+"+Tenths(rep.After-rep.Before)) {
				t.Fatalf("forecast text %q", city.Forecast.Text)
			}

			// What each steward is doing.
			worked := map[int]string{}
			for _, e := range events {
				if e.Kind == sim.EvStewardWorked {
					worked[e.V] = e.ID
				}
			}
			for i, st := range city.Stewards {
				post := s.Stewards[i]
				if st.Idle != !post.District.Valid() || st.Where != post.District {
					t.Fatalf("steward %d: %+v, post %+v", i, st, post)
				}
				if need, ok := worked[i]; ok {
					if !strings.Contains(strings.ToLower(st.Plan), need) || !strings.HasPrefix(st.Plan, "+") {
						t.Fatalf("steward %d's label %q; it worked on %s", i, st.Plan, need)
					}
					found := false
					for _, p := range city.Districts[post.District].Posted {
						found = found || (p.Steward == i && p.Plan == st.Plan)
					}
					if !found {
						t.Fatalf("steward %d is not standing in the %s", i, post.District)
					}
				} else if st.Plan != "" {
					t.Fatalf("steward %d did nothing and is labelled %q", i, st.Plan)
				}
			}

			// Which buildings are ruined and which are kept.
			var total content.Cost
			for _, d := range city.Districts {
				sd := &s.Districts[d.ID]
				if d.Turned != sd.Turned || d.Neglect != sim.Neglect(sd).Neglect || d.CanTurn != (d.Neglect >= content.T.TurnThreshold) {
					t.Fatalf("the %s: %+v", d.ID, d)
				}
				if len(d.Buildings) != len(sd.Buildings) {
					t.Fatalf("the %s shows %d buildings of %d", d.ID, len(d.Buildings), len(sd.Buildings))
				}
				for b, bv := range d.Buildings {
					c := sd.Buildings[b].Condition
					if bv.Condition != c || bv.Ruined != (c < content.T.RuinThreshold) || bv.Kept != (c >= content.T.HavenThreshold) || bv.Warded != sd.Buildings[b].Warded {
						t.Fatalf("the %s's %s at %d: %+v", d.ID, bv.Name, c, bv)
					}
					if (bv.Ruined || bv.Kept) == (bv.Becomes == "") {
						t.Fatalf("the %s's %s (%s) becomes %q", d.ID, bv.Name, bv.State(), bv.Becomes)
					}
				}
				// Who is exhausted or dead.
				seen := 0
				for _, r := range d.Residents {
					c := &s.Citizens[r.ID]
					seen++
					if c.Home != d.ID || r.Dead != !c.Alive || r.Exhausted != (c.Exhausted && c.Alive) || r.Scarred != (len(c.Scars) > 0) || r.WorkPct != c.WorkPct() {
						t.Fatalf("resident %+v, citizen %+v", r, *c)
					}
				}
				homes := 0
				for c := range s.Citizens {
					if s.Citizens[c].Home == d.ID {
						homes++
					}
				}
				if seen != homes {
					t.Fatalf("the %s shows %d residents of %d", d.ID, seen, homes)
				}
				for r := range d.Output {
					total[r] += d.Output[r]
				}
				if d.OutputText == "" || d.LensText == "" || d.Press.ID != "select:"+d.ID.Slug() {
					t.Fatalf("the %s: output %q, lens %q, press %q", d.ID, d.OutputText, d.LensText, d.Press.ID)
				}
			}

			// What the city makes today.
			var made content.Cost
			for _, e := range events {
				if e.Kind == sim.EvProduced {
					for r := content.Resource(0); r < content.NumResources; r++ {
						if r.String() == e.ID {
							made[r] += e.N
						}
					}
				}
			}
			if city.Total != made || total != made || city.TotalText == "" {
				t.Fatalf("seed %d day %d: the map says the city makes %v, it made %v", seed, s.Day, city.Total, made)
			}
			points[s.Day] = true

			// Everything generated in the inspector carries a cause.
			in := NewInspector(g, l, ch)
			if len(in.Sections) < 2 || in.Title == "" {
				t.Fatalf("inspector %q has %d sections", in.Title, len(in.Sections))
			}
			for _, sec := range in.Sections {
				if sec.Title != "If it turned tonight" && !strings.HasPrefix(sec.Title, "In there") {
					continue
				}
				for _, r := range sec.Rows {
					if r.Chip == nil && !strings.HasPrefix(r.Text, "Nothing") {
						t.Fatalf("a preview line without a cause: %+v", r)
					}
					if r.Chip != nil && (r.Chip.Text == "" || !r.Chip.District.Valid() || !strings.HasPrefix(r.Chip.Go.ID, "chip:")) {
						t.Fatalf("a chip that leads nowhere: %+v", r.Chip)
					}
				}
			}
			for _, sec := range in.Sections {
				for _, r := range sec.Rows {
					if len(r.Text) > 110 || len(r.Note) > 80 {
						t.Fatalf("a row longer than two lines: %+v", r)
					}
				}
			}
		})
		if len(points) < 5 {
			t.Fatalf("seed %d: the glance test ran at %d points, want at least 5", seed, len(points))
		}
	}
}

func TestCityArmedStewardAndLenses(t *testing.T) {
	g, _ := sim.NewGame(4)
	ch := NewChoices()
	ch.Armed = 1
	city := NewCity(g, ch)
	if !city.Stewards[1].Armed || city.Stewards[0].Armed {
		t.Fatal("steward 1 should be armed")
	}
	for _, d := range city.Districts {
		if d.Press.ID != "assign:1:"+d.ID.Slug()+":-1:-1" || !d.Press.Enabled || d.Press.Cmd == nil {
			t.Fatalf("with a steward armed a click posts it: %+v", d.Press)
		}
		for i, drop := range d.Drops {
			if drop.ID != ActionID(sim.AssignSteward(i, d.ID, content.NoNeed, -1)) || !drop.Enabled {
				t.Fatalf("drop %d on the %s: %+v", i, d.ID, drop)
			}
		}
	}
	if len(city.Lenses) != int(NumLenses) || !city.Lenses[0].On {
		t.Fatalf("lenses %+v", city.Lenses)
	}
	before, _ := sim.EncodeSave(g)
	for l := Lens(0); l < NumLenses; l++ {
		ch.Lens = l
		c := NewCity(g, ch)
		for _, d := range c.Districts {
			if d.LensText == "" {
				t.Fatalf("lens %s says nothing about the %s", l, d.ID)
			}
		}
	}
	if after, _ := sim.EncodeSave(g); string(after) != string(before) {
		t.Fatal("a lens changed the game")
	}
	if city.Event == nil || len(city.Event.Choices) < 2 || !city.Forecast.Pending {
		t.Fatalf("day 1 opens with an unanswered card: %+v", city.Event)
	}
	bar := NewCityBar(g, ch, city.Forecast)
	if bar.Primary.ID != "end-day" || bar.Primary.Enabled || bar.Primary.Reason == "" || len(bar.Actions) != int(content.NumDecrees) {
		t.Fatalf("the action bar: %+v", bar)
	}
}

func TestWorkshopChains(t *testing.T) {
	g, _ := sim.NewGame(4)
	w := NewWorkshop(g)
	n := 0
	for _, c := range w.Chains {
		if len(c.Needs) == 0 || len(c.Held) != len(c.Needs) {
			t.Fatalf("chain %+v", c)
		}
		for _, u := range c.Upgrades {
			n++
			for f := content.Family(0); f < content.NumFamilies; f++ {
				inChain := false
				for _, need := range c.Needs {
					inChain = inChain || content.FamilyOf(need) == f
				}
				if (u.Cost[f] > 0) != inChain {
					t.Fatalf("%s costs %v but sits in the chain of %v", u.Name, u.Cost, c.Needs)
				}
			}
			if !u.Ward && (u.Make.Cmd == nil || u.Make.Enabled) {
				t.Fatalf("%s with empty stores: %+v", u.Name, u.Make)
			}
		}
	}
	if n != int(content.NumUpgrades) {
		t.Fatalf("the Workshop shows %d upgrades of %d", n, content.NumUpgrades)
	}
	if len(w.Chains[0].Needs) != 1 || w.Chains[0].Needs[0] != content.Supply {
		t.Fatalf("the first chain should be Supply's: %+v", w.Chains[0])
	}
}
