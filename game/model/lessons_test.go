package model

import (
	"fmt"
	"strings"
	"testing"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// The anchors the screens offer a note to point at.
var knownAnchors = map[string]bool{"stewards": true, "tonight": true, "decrees": true, "workshop": true, "ledger": true, "dreamer": true,
	"rise": true, "inspector": true, "party": true, "room": true, "intent": true, "downed": true, "chips": true}

func screenOf(s *sim.State, ch Choices) string {
	switch {
	case ch.Overlay == "report":
		return "report"
	case s.Phase == sim.PhaseDay:
		return "city"
	case s.Phase == sim.PhaseDusk:
		return "dusk"
	case s.Phase == sim.PhaseNight && s.Expedition.Fight != nil:
		return "combat"
	case s.Phase == sim.PhaseNight:
		return "map"
	}
	return "summary"
}

func TestEveryLessonHasARule(t *testing.T) {
	for _, ls := range content.Lessons {
		rule, ok := lessonRules[ls.Slug]
		if !ok || len(rule.screens) == 0 || rule.when == nil {
			t.Errorf("the note %q is never shown: it has no rule", ls.Slug)
		}
	}
	if len(lessonRules) != len(content.Lessons) {
		t.Errorf("%d rules for %d notes", len(lessonRules), len(content.Lessons))
	}
}

// A warden who reads each note as it comes is played through whole tenures.
// Each note must come when what it teaches is true, point at something the
// screen has, come once, and leave room for play between notes.
func TestLessonsComeWhenTheyMatter(t *testing.T) {
	everSeen := map[string]bool{}
	for _, seed := range []uint64{1, 2, 3, 4, 5} {
		ch := NewChoices()
		l := sim.Ledger{}
		var order []string
		firstDay := map[string]int{}
		perVisit := map[string]int{}
		look := func(g *sim.Game) {
			s := &g.State
			screen := screenOf(s, ch)
			h := NewHint(screen, g, &l, ch)
			if h == nil {
				return
			}
			if ch.Read[h.Slug] {
				t.Fatalf("seed %d: the note %q came back after it was read", seed, h.Slug)
			}
			if !knownAnchors[h.Anchor] && !strings.HasPrefix(h.Anchor, "district:") {
				t.Fatalf("the note %q points at %q, which no screen has", h.Slug, h.Anchor)
			}
			if h.Voice == "" || h.Do == "" || h.Dismiss.ID != "dismiss-hint:"+h.Slug || h.Stop.ID != "dismiss-hint:all" {
				t.Fatalf("note %+v", h)
			}
			// What the note teaches is true now.
			switch h.Slug {
			case "stewards":
				if s.Day != 1 || posted(s) != 0 {
					t.Fatalf("the stewards note on day %d with %d posted", s.Day, posted(s))
				}
			case "neglect", "open", "buildings":
				d := DistrictBySlug(strings.TrimPrefix(h.Anchor, "district:"))
				if !d.Valid() {
					t.Fatalf("%s points at %q", h.Slug, h.Anchor)
				}
				dist := &s.Districts[d]
				if f := sim.Forecast(*s); h.Slug == "neglect" && (f.Turned != d || f.Neglect < content.T.TurnThreshold) {
					t.Fatalf("the neglect note points at the %s; the forecast says the %s at %d", d, f.Turned, f.Neglect)
				}
				if h.Slug == "open" && !dist.Turned {
					t.Fatalf("the open-hollow note points at the %s, which has not turned", d)
				}
				if h.Slug == "buildings" {
					found := false
					for _, b := range dist.Buildings {
						found = found || b.Condition < content.T.RuinThreshold || b.Condition >= content.T.HavenThreshold
					}
					if !found || dist.Turned {
						t.Fatalf("the buildings note points at the %s, which has neither a ruin nor a kept building", d)
					}
				}
			case "downed":
				if !anyDowned(s) {
					t.Fatal("the Downed note with everyone standing")
				}
			case "workshop":
				if s.Materials == (content.Materials{}) {
					t.Fatal("the Workshop note with no materials")
				}
			case "ledger":
				if len(l.Entries) == 0 {
					t.Fatal("the Ledger note with an empty Ledger")
				}
			case "half":
				if s.Dreamer < content.T.DreamerMax/2 {
					t.Fatalf("the half-way note at %d", s.Dreamer)
				}
			case "quiet":
				if s.Dusk.Turned.Valid() || openHollows(s) > 0 {
					t.Fatal("the quiet-night note on a night that is not quiet")
				}
			case "turning":
				if !s.Dusk.Turned.Valid() {
					t.Fatal("the turning note with nothing turned")
				}
			}
			order = append(order, h.Slug)
			firstDay[h.Slug] = s.Day
			perVisit[fmt.Sprintf("day %d, %s", s.Day, screen)]++
			everSeen[h.Slug] = true
			// The warden reads it. No other note follows until they do something.
			next, ok := ch.Press(h.Dismiss.ID, s)
			if !ok || !next.Read[h.Slug] {
				t.Fatalf("the note %q cannot be closed", h.Slug)
			}
			ch = next
			if again := NewHint(screen, g, &l, ch); again != nil {
				t.Fatalf("seed %d: %q followed %q with nothing done in between", seed, again.Slug, h.Slug)
			}
		}
		g := play(t, seed, func(g *sim.Game, next sim.Command) {
			look(g)
			after, events, err := sim.Apply(g.State, next)
			if err != nil {
				t.Fatal(err)
			}
			l = l.Record(events)
			ch = ch.After(&after, events)
			for _, e := range events {
				if e.Kind == sim.EvNightEnded && after.Phase != sim.PhaseOver {
					// The dawn report is read before the day begins.
					g2 := &sim.Game{State: after, Log: append(append([]sim.Event(nil), g.Log...), events...)}
					look(g2)
					ch.Overlay = ""
				}
			}
		})
		// The first day opens with the stewards, then the forecast.
		if len(order) < 8 || order[0] != "stewards" || order[1] != "tonight" {
			t.Fatalf("seed %d: the notes came in the order %v", seed, order)
		}
		for _, core := range []string{"stewards", "tonight", "neglect", "turning", "party", "hollow", "fight", "report", "ledger"} {
			day, ok := firstDay[core]
			if !ok {
				t.Fatalf("seed %d: a whole tenure of %d nights never showed the note %q (saw %v)", seed, g.State.Nights, core, order)
			}
			if core == "stewards" || core == "tonight" {
				if day != 1 {
					t.Fatalf("seed %d: %q first came on day %d", seed, core, day)
				}
			}
		}
		// Not all at once: no screen brings more than three in one day.
		for where, n := range perVisit {
			if n > 3 {
				t.Fatalf("seed %d: %s brought %d notes: %v", seed, where, n, order)
			}
		}
	}
	// Between them, five tenures show every note there is.
	for _, ls := range content.Lessons {
		if !everSeen[ls.Slug] {
			t.Errorf("no tenure ever showed the note %q", ls.Slug)
		}
	}
}

func TestStoppingTheNotes(t *testing.T) {
	g, _ := sim.NewGame(3)
	ch := NewChoices()
	l := &sim.Ledger{}
	h := NewHint("city", g, l, ch)
	if h == nil || h.Slug != "stewards" {
		t.Fatalf("day one opens with %+v", h)
	}
	if NewHint("dusk", g, l, ch) != nil && NewHint("combat", nil, l, ch) != nil {
		t.Fatal("a note on the wrong screen")
	}
	stopped, ok := ch.Press(h.Stop.ID, &g.State)
	if !ok {
		t.Fatal("No more notes is not a view choice")
	}
	for _, screen := range []string{"city", "dusk", "map", "combat", "report"} {
		stopped.Hush = false
		if NewHint(screen, g, l, stopped) != nil {
			t.Fatalf("a note on %s after No more notes", screen)
		}
	}
	if len(stopped.Read) != len(content.Lessons) || len(AllRead()) != len(content.Lessons) {
		t.Fatal("stopping the notes reads them all")
	}
	// Read notes are kept in the Ledger, in the story's order; unread ones are not.
	one, _ := ch.Press(h.Dismiss.ID, &g.State)
	one.Tab = "notes"
	cx := NewCodex(l, one)
	if len(cx.Hand) != 1 || cx.HandAll != len(content.Lessons) || cx.Hand[0].Voice != content.Lessons[0].Voice || cx.Hand[0].Do == "" {
		t.Fatalf("the Ledger keeps %d of %d notes: %+v", len(cx.Hand), cx.HandAll, cx.Hand)
	}
	// Reading survives a new tenure.
	events := []sim.Event{{Kind: sim.EvTenureStarted}}
	if next := one.After(&g.State, events); !next.Read["stewards"] || next.Overlay != "letter" {
		t.Fatal("a new tenure forgot what was read")
	}
}
