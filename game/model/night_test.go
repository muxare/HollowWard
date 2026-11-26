package model

import (
	"strings"
	"testing"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

func checkChip(t *testing.T, what string, c Chip) {
	t.Helper()
	if c.ID == "" || c.Text == "" || !c.District.Valid() || !strings.HasPrefix(c.Go.ID, "chip:"+c.District.Slug()) {
		t.Fatalf("%s has no cause that leads back to the city: %+v", what, c)
	}
}

func checkRows(t *testing.T, what string, rows []Row) {
	t.Helper()
	for _, r := range rows {
		if r.Chip != nil {
			checkChip(t, what, *r.Chip)
		} else if !strings.HasPrefix(r.Text, "Nothing") {
			t.Fatalf("%s: a generated line without a cause: %q", what, r.Text)
		}
	}
}

// Every generated room, enemy, boss and preview line in every night view
// model carries a cause, at every step of three tenures.
func TestEveryGeneratedThingCarriesACause(t *testing.T) {
	for _, seed := range []uint64{1, 2, 3} {
		l := sim.Ledger{}
		ch := NewChoices()
		dusks, maps, fights, reports, bosses := 0, 0, 0, 0, 0
		var recent []sim.Event
		duskAt := 0
		play(t, seed, func(g *sim.Game, next sim.Command) {
			s := &g.State
			switch {
			case s.Phase == sim.PhaseDusk:
				dusks++
				d := NewDusk(g, &l, ch)
				if d.Quiet == d.Turned.Valid() || d.After <= d.Before || len(d.Parts) == 0 {
					t.Fatalf("dusk %+v", d)
				}
				for _, c := range d.Chips {
					checkChip(t, "the turning", c)
				}
				open := 0
				for _, h := range s.Hollows {
					if h != nil {
						open++
					}
				}
				if len(d.Hollows) != open {
					t.Fatalf("dusk shows %d hollows of %d", len(d.Hollows), open)
				}
				for _, h := range d.Hollows {
					checkRows(t, "the preview of the "+h.District.String(), h.Lines)
				}
				if len(d.Cards) != s.Living() {
					t.Fatalf("%d cards for %d living citizens", len(d.Cards), s.Living())
				}
				for _, c := range d.Cards {
					if c.Tomorrow == "" || !strings.HasPrefix(c.Tomorrow, "Works") {
						t.Fatalf("card %s says nothing of tomorrow: %q", c.Name, c.Tomorrow)
					}
				}
				bar := NewDuskBar(g, ch, d)
				if open == 0 && bar.Primary.ID != "stay-home" {
					t.Fatalf("a quiet night's bar: %+v", bar)
				}
				if open > 0 {
					if bar.Primary.ID != "send-party" || bar.Primary.Enabled || len(bar.Actions) != 1 || bar.Actions[0].ID != "ask:stay-home" {
						t.Fatalf("the dusk bar with nobody picked: %+v", bar)
					}
					asked := ch
					asked.AskStay = true
					confirm := NewDuskBar(g, asked, d)
					if len(confirm.Second) != 2 || confirm.Second[1].ID != "stay-home" || !strings.Contains(confirm.Forecast, "Dreamer at every dusk until cleared") {
						t.Fatalf("Send nobody must be confirmed with its cost: %+v", confirm)
					}
				}
				in := NewDuskInspector(d)
				for _, sec := range in.Sections {
					if strings.Contains(sec.Title, "Ledger says") {
						checkRows(t, sec.Title, sec.Rows)
					}
				}
			case s.Phase == sim.PhaseNight && s.Expedition.Fight == nil:
				maps++
				m := NewHollowMap(g)
				h := s.Hollows[s.Expedition.District]
				if len(m.Rooms) != len(h.Rooms) {
					t.Fatalf("the map shows %d rooms of %d", len(m.Rooms), len(h.Rooms))
				}
				hearts, here := 0, 0
				for _, r := range m.Rooms {
					checkChip(t, "the room "+r.Name, r.Chip)
					if r.Kind == sim.RoomHeart {
						hearts++
						if r.Depth != m.MaxDepth {
							t.Fatalf("the heart is at depth %d of %d", r.Depth, m.MaxDepth)
						}
					}
					if r.Here {
						here++
					}
					if r.Reachable != strings.HasPrefix(r.Press.ID, "advance:") || (r.Reachable && !r.Press.Enabled) {
						t.Fatalf("room %s reachable=%v press=%+v", r.Name, r.Reachable, r.Press)
					}
				}
				if hearts != 1 || here != 1 {
					t.Fatalf("%d hearts, %d party tokens", hearts, here)
				}
				bar := NewMapBar(g)
				if bar.Actions[0].ID != "go-home" || !strings.Contains(bar.Forecast, "Dreamer each dusk") {
					t.Fatalf("Go home must state its cost: %+v", bar)
				}
				in := NewMapInspector(g, ch, recent)
				checkRows(t, "why the room exists", in.Sections[0].Rows)
			case s.Phase == sim.PhaseNight:
				fights++
				c := NewCombat(g, ch, recent)
				room := &s.Hollows[s.Expedition.District].Rooms[s.Expedition.Room]
				if len(c.Enemies) != len(room.Enemies) || len(c.Order) == 0 || c.Acting == "" || len(c.Actions) != 3 {
					t.Fatalf("combat %+v", c)
				}
				now := 0
				for _, o := range c.Order {
					if o.Now {
						now++
						if o.Enemy || o.Name != c.Acting {
							t.Fatalf("the track says %s acts now; it is %s's turn", o.Name, c.Acting)
						}
					}
				}
				if now != 1 {
					t.Fatalf("%d slots act now", now)
				}
				for _, e := range c.Enemies {
					checkChip(t, e.Name, e.Chip)
					if e.Boss {
						bosses++
					}
					if e.Dead {
						continue
					}
					if len(e.Intents) != 2 {
						t.Fatalf("%s shows %d intents, want its next action and the one after", e.Name, len(e.Intents))
					}
					for _, it := range e.Intents {
						if it.Class == "" || it.Label == "" || it.Text == "" {
							t.Fatalf("%s: intent %+v", e.Name, it)
						}
					}
				}
				// With an action armed, every living enemy is a target and says what would happen.
				for _, kind := range []sim.ActionKind{sim.ActAttack, sim.ActAbility} {
					armed := ch
					armed.Act = kind
					ca := NewCombat(g, armed, recent)
					for _, e := range ca.Enemies {
						if kind == sim.ActAttack && !e.Dead && (e.Press.ID != ActionID(sim.Act(kind, e.Index)) || !e.Press.Enabled || !strings.HasPrefix(e.Aim, "Strike: ")) {
							t.Fatalf("armed Strike on %s: %+v %q", e.Name, e.Press, e.Aim)
						}
					}
				}
				// The command the careful warden wants must be reachable: directly, or by arming first.
				want := ActionID(next)
				reach := false
				for _, a := range c.Actions {
					reach = reach || a.ID == want
				}
				if !reach {
					armed := ch
					armed.Act = next.Action
					ca := NewCombat(g, armed, recent)
					for _, e := range ca.Enemies {
						reach = reach || (e.Press.ID == want && e.Press.Enabled)
					}
					for _, m := range ca.Party {
						reach = reach || (m.Target.ID == want && m.Target.Enabled)
					}
				}
				if !reach {
					t.Fatalf("seed %d: the fight screen offers no way to %s", seed, want)
				}
			}
			after, events, err := sim.Apply(*s, next)
			if err != nil {
				t.Fatal(err)
			}
			recent = events
			l = l.Record(events)
			ch = ch.After(&after, events)
			for _, e := range events {
				switch e.Kind {
				case sim.EvDayEnded:
					duskAt = len(l.Entries)
				case sim.EvNightEnded:
					reports++
					// The report is built after the command lands, from the game as it then stands.
					g2 := &sim.Game{State: after, Log: append(append([]sim.Event(nil), g.Log...), events...)}
					r := NewReport(g2, &l, g2.Tonight(), duskAt)
					if r.Night != e.Day || r.After <= r.Before || len(r.Parts) == 0 || r.Line == "" {
						t.Fatalf("report %+v", r)
					}
					sum := 0
					for _, p := range r.Parts {
						sum += p.Tenths
					}
					if sum != r.After-r.Before && r.After != content.T.DreamerMax {
						t.Fatalf("night %d: the parts add to %d, the Dreamer rose %d", r.Night, sum, r.After-r.Before)
					}
					for _, c := range r.Chips {
						checkChip(t, "the report's turning", c)
					}
					for _, st := range r.Path {
						checkChip(t, "the path's "+st.Name, st.Chip)
					}
					for _, ln := range r.LedgerNew {
						checkChip(t, "the Ledger's "+ln.Text, ln.Chip)
					}
					if len(r.LedgerNew) != len(l.Entries)-duskAt {
						t.Fatalf("the report lists %d new entries of %d", len(r.LedgerNew), len(l.Entries)-duskAt)
					}
					if !r.Stayed && (len(r.Party) == 0 || len(r.Path) == 0 || r.Outcome == "") {
						t.Fatalf("a party went in and the report says: %+v", r)
					}
					ch.Overlay = ""
				}
			}
		})
		if dusks < 5 || maps < 5 || fights < 20 || reports < 5 {
			t.Fatalf("seed %d: %d dusks, %d maps, %d fights, %d reports", seed, dusks, maps, fights, reports)
		}
		_ = bosses
		// The Ledger always shows every slot there is.
		all := AllCodexEntries(&l)
		known := 0
		for _, e := range all {
			if e.Known {
				known++
				if e.Chip == nil || e.Seen < 1 || e.Tenure < 1 || e.Name == "?" {
					t.Fatalf("a known entry: %+v", e)
				}
				checkChip(t, "the Ledger's "+e.Name, *e.Chip)
			} else if e.Name != "?" || e.Slot == "" {
				t.Fatalf("an unknown entry must be a silhouette in a named slot: %+v", e)
			}
		}
		if len(all) != 42 || LedgerTotal() != 42 || known != len(l.Entries) {
			t.Fatalf("the Ledger shows %d slots (want 42), %d known of %d recorded", len(all), known, len(l.Entries))
		}
	}
}

func TestEveryMoveHasAnIntentClass(t *testing.T) {
	seen := map[string]bool{}
	for m := content.MoveID(0); m < content.NumMoves; m++ {
		c := IntentClass(m)
		if c == "" {
			t.Errorf("%s has no intent class", content.Moves[m].Name)
		}
		seen[c] = true
	}
	for _, c := range []string{IntentStrike, IntentGuard, IntentBuff, IntentSpecial} {
		if !seen[c] {
			t.Errorf("no move is a %s", c)
		}
	}
}

func TestMetaScreens(t *testing.T) {
	l := &sim.Ledger{}
	title := NewTitle(l, false, "")
	if len(title.Actions) != 3 || title.Actions[1].Enabled || title.Actions[0].ID != "new-tenure" {
		t.Fatalf("title %+v", title)
	}
	if !NewTitle(l, true, "").Actions[1].Enabled {
		t.Fatal("with a save, Continue is on offer")
	}
	if len(NewLetter().Lines) < 5 {
		t.Fatal("the letter is 5 to 8 lines")
	}
	g := play(t, 4, nil)
	sum := NewSummary(g)
	if len(sum.Track) != content.T.Nights || len(sum.Series) < 3 || len(sum.Chronicle) < 3 || len(sum.Stats) != 3 {
		t.Fatalf("summary: %d pips, %d points, %d paragraphs", len(sum.Track), len(sum.Series), len(sum.Chronicle))
	}
	for i := 1; i < len(sum.Series); i++ {
		if sum.Series[i] < sum.Series[i-1] {
			t.Fatal("the Dreamer only rises")
		}
	}
	ch := NewChoices()
	for _, screen := range []string{"city", "dusk", "map", "combat", "report"} {
		h := NewHint(screen, l, ch)
		if h == nil || h.Anchor == "" || len(h.Text) > 170 || h.Dismiss.ID != "dismiss-hint:"+screen {
			t.Fatalf("hint for %s: %+v", screen, h)
		}
		next, ok := ch.Press(h.Dismiss.ID, nil)
		if !ok || NewHint(screen, l, next) != nil {
			t.Fatalf("the %s hint cannot be dismissed", screen)
		}
	}
	if NewHint("city", &sim.Ledger{Tenures: 1}, ch) != nil {
		t.Fatal("hints are for the first tenure only")
	}
	for _, tab := range []string{"enemies", "hazards", "hearts", "notes"} {
		c2 := ch
		c2.Tab = tab
		cx := NewCodex(l, c2)
		if len(cx.Tabs) != 4 || cx.Total != 42 || (tab != "notes" && len(cx.Groups) == 0) {
			t.Fatalf("codex tab %s: %+v", tab, cx.Tabs)
		}
	}
}

// The keyboard's target: with an action armed, the arrow keys walk the
// targets and Space sends the armed action at the one they rest on.
func TestKeyboardTargeting(t *testing.T) {
	done := false
	play(t, 2, func(g *sim.Game, next sim.Command) {
		s := &g.State
		if done || s.Phase != sim.PhaseNight || s.Expedition.Fight == nil {
			return
		}
		ch := NewChoices()
		if c := NewCombat(g, ch, nil); c.AimID != "" {
			t.Fatalf("nothing is armed, yet Space would send %q", c.AimID)
		}
		ch, _ = ch.Press("arm:attack", s)
		seen := map[string]bool{}
		living := 0
		for _, e := range NewCombat(g, ch, nil).Enemies {
			if !e.Dead {
				living++
			}
		}
		for i := 0; i < living; i++ {
			c := NewCombat(g, ch, nil)
			aimed := 0
			for _, e := range c.Enemies {
				if e.Aimed {
					aimed++
					if e.Press.ID != c.AimID {
						t.Fatalf("the ring is on %s, Space sends %s", e.Press.ID, c.AimID)
					}
				}
			}
			if aimed != 1 || !strings.HasPrefix(c.AimID, "act:attack:") {
				t.Fatalf("%d targets ringed, Space sends %q", aimed, c.AimID)
			}
			seen[c.AimID] = true
			ch, _ = ch.Press("aim:+1", s)
		}
		if len(seen) != living {
			t.Fatalf("the arrow keys reached %d of %d living enemies", len(seen), living)
		}
		back, _ := ch.Press("aim:-1", s)
		if NewCombat(g, back, nil).AimID == "" {
			t.Fatal("stepping back lost the target")
		}
		done = true
	})
	if !done {
		t.Fatal("no fight was reached")
	}
}
