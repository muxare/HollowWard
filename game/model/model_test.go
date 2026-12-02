package model

import (
	"reflect"
	"testing"

	"hollowward/internal/content"
	"hollowward/internal/policy"
	"hollowward/internal/sim"
)

// play runs a tenure with the careful warden and calls visit before every
// command.
func play(t *testing.T, seed uint64, visit func(g *sim.Game, next sim.Command)) *sim.Game {
	t.Helper()
	g, err := sim.NewGame(seed)
	if err != nil {
		t.Fatal(err)
	}
	for steps := 0; g.State.Phase != sim.PhaseOver; steps++ {
		if steps > 20000 {
			t.Fatal("no end")
		}
		c := policy.RepairWorst{}.Next(&g.State)
		if visit != nil {
			visit(g, c)
		}
		if _, err := g.Do(c); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func TestOfferAsksTheRules(t *testing.T) {
	g, _ := sim.NewGame(5)
	s := &g.State
	end := Offer(s, "End the day", "", sim.EndDay())
	if end.Enabled || end.Reason != "End-day: today's event is not answered." {
		t.Errorf("End Day with the card unanswered: %+v", end)
	}
	if end.ID != "end-day" || end.Cmd == nil {
		t.Errorf("End Day's action: %+v", end)
	}
	ok := Offer(s, "", "", sim.AssignSteward(0, content.Docks, content.NoNeed, -1))
	if !ok.Enabled || ok.ID != "assign:0:docks:-1:-1" {
		t.Errorf("assign: %+v", ok)
	}
	if tip := (Action{Hint: "Do it.", Key: "E", Enabled: true}).Tip(); tip != "Do it.\nKey: E" {
		t.Errorf("tip %q", tip)
	}
	if tip := (Action{Hint: "Do it.", Reason: "Cannot."}).Tip(); tip != "Cannot." {
		t.Errorf("a refused action explains itself: %q", tip)
	}
}

func TestChoicesPress(t *testing.T) {
	g, _ := sim.NewGame(5)
	c := NewChoices()
	press := func(id string) {
		t.Helper()
		n, ok := c.Press(id, &g.State)
		if !ok {
			t.Fatalf("%q is not a view choice", id)
		}
		c = n
	}
	press("select:docks")
	press("lens:upkeep")
	press("steward:2")
	if c.Selected != content.Docks || c.Lens != LensUpkeep || c.Armed != 2 {
		t.Errorf("%+v", c)
	}
	press("steward:2")
	if c.Armed != -1 {
		t.Error("pressing an armed steward again disarms it")
	}
	press("chip:mills/grain-store")
	if c.Selected != content.Mills || c.Focus != "mills/grain-store" {
		t.Errorf("a chip leads to its source: %+v", c)
	}
	press("pick:3")
	press("pick:7")
	press("pick:3")
	if !reflect.DeepEqual(c.Party, []int{7}) {
		t.Errorf("party %v", c.Party)
	}
	press("workshop")
	press("ledger")
	press("tab:hearts")
	if !c.Drawer || c.Overlay != "ledger" || c.Tab != "hearts" {
		t.Errorf("%+v", c)
	}
	if _, ok := c.Press("end-day", &g.State); ok {
		t.Error("a command is not a view choice")
	}
	if _, ok := c.Press("select:nowhere", &g.State); ok {
		t.Error("an unknown district is refused")
	}
	// Press never changes the choices it was called on.
	before := NewChoices()
	before.Party = []int{1, 2}
	if _, _ = before.Press("pick:1", &g.State); !reflect.DeepEqual(before.Party, []int{1, 2}) {
		t.Error("Press changed its receiver")
	}
}

func TestTrackAndTopBar(t *testing.T) {
	for _, seed := range []uint64{1, 2, 3} {
		ch := NewChoices()
		ghosts := 0
		g := play(t, seed, func(g *sim.Game, next sim.Command) {
			s := &g.State
			b := NewTopBar(g, ch)
			if len(b.Track) != content.T.Nights || b.Dreamer != s.Dreamer {
				t.Fatalf("top bar %+v", b)
			}
			current := 0
			for _, p := range b.Track {
				if p.Current {
					current++
					if p.Night != s.Day {
						t.Fatalf("the current pip is night %d on day %d", p.Night, s.Day)
					}
				}
				if p.Past && p.Night >= s.Day {
					t.Fatalf("night %d is past on day %d", p.Night, s.Day)
				}
			}
			if current != 1 {
				t.Fatalf("%d current pips", current)
			}
			wantLoop := map[sim.Phase]int{sim.PhaseDay: LoopDay, sim.PhaseDusk: LoopDusk, sim.PhaseNight: LoopNight}[s.Phase]
			if b.Loop != wantLoop {
				t.Fatalf("phase %s shows loop step %d", s.Phase, b.Loop)
			}
			if s.Phase == sim.PhaseDay {
				// The ghost segment is tonight's rise: check it against the dusk that follows.
				if next.Kind == sim.CmdEndDay {
					after, _, err := sim.Apply(*s, next)
					if err != nil {
						t.Fatal(err)
					}
					if b.Ghost != after.Dusk.After-after.Dusk.Before {
						t.Fatalf("ghost %d, the Dreamer then rose %d", b.Ghost, after.Dusk.After-after.Dusk.Before)
					}
					ghosts++
				}
			} else if b.Ghost != 0 {
				t.Fatalf("a ghost segment outside the day")
			}
		})
		if ghosts == 0 {
			t.Fatal("no day was checked")
		}
		// The finished track agrees with the log, night by night.
		pips := Track(g.Log, &g.State)
		turned, quiet := 0, 0
		for _, e := range g.Log {
			switch e.Kind {
			case sim.EvTurned:
				turned++
				if pips[e.Day-1].Turned != e.District {
					t.Fatalf("night %d: pip %v, log %v", e.Day, pips[e.Day-1].Turned, e.District)
				}
			case sim.EvQuietNight:
				quiet++
				if pips[e.Day-1].Turned.Valid() {
					t.Fatalf("night %d was quiet", e.Day)
				}
			}
		}
		past := 0
		for _, p := range pips {
			if p.Past {
				past++
				if p.Tip == "" || p.Dreamer == 0 {
					t.Fatalf("pip %+v", p)
				}
			}
			if p.Current {
				t.Fatal("a finished tenure has no current night")
			}
		}
		if past != g.State.Nights && past != g.State.Nights+1 && past != turned+quiet {
			t.Fatalf("seed %d: %d past pips, %d nights survived, %d dusks", seed, past, g.State.Nights, turned+quiet)
		}
		dawn := ch
		dawn.Overlay = "report"
		if b := NewTopBar(g, dawn); b.Loop != LoopDawn {
			t.Fatal("the report is dawn")
		}
	}
}

func TestChoicesAfter(t *testing.T) {
	ch := NewChoices()
	sawReport, sawTarget := false, false
	play(t, 2, func(g *sim.Game, next sim.Command) {
		s := &g.State
		if s.Phase == sim.PhaseDusk {
			open := false
			for _, h := range s.Hollows {
				open = open || h != nil
			}
			if open {
				if !ch.Target.Valid() || s.Hollows[ch.Target] == nil {
					t.Fatalf("day %d: an open hollow and the target is %v", s.Day, ch.Target)
				}
				sawTarget = true
			}
		}
		after, events, err := sim.Apply(*s, next)
		if err != nil {
			t.Fatal(err)
		}
		ch.Party = append(ch.Party, 0, 0, 1, 2, 3, 4, 99)
		ch = ch.After(&after, events)
		if len(ch.Party) > content.T.MaxParty {
			t.Fatalf("party %v", ch.Party)
		}
		if ch.Overlay == "report" {
			sawReport = true
			ch.Overlay = ""
		}
	})
	if !sawReport || !sawTarget {
		t.Fatalf("report %v, target %v", sawReport, sawTarget)
	}
}
