package model

import (
	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// The old warden's notes are the game's tutorial. Each is a line of that
// warden's story and one plain thing to try (content.Lessons). This file says
// when each is shown: the first time the rule it teaches matters, on the
// screen where it matters, pointing at the thing it is about. A note is shown
// until it is read, in whatever tenure that happens, and never again.

// Hint is the note on screen now: its text, what it points at, and how to
// close it.
type Hint struct {
	Slug    string
	Anchor  string // the name of the element it points at
	Voice   string // the old warden's line
	Do      string // the one thing to try
	Dismiss Action
	Stop    Action // read them all: no more notes
}

// HandNote is a note the player has read, kept in the Ledger to read again.
type HandNote struct {
	Voice string
	Do    string
}

// lessonRule says where a note shows and when. when also names what the note
// points at.
type lessonRule struct {
	screens []string
	when    func(g *sim.Game, s *sim.State, l *sim.Ledger, ch Choices) (anchor string, ok bool)
}

func districtAnchor(d content.DistrictID) string { return "district:" + d.Slug() }

func posted(s *sim.State) int {
	n := 0
	for _, p := range s.Stewards {
		if p.District.Valid() {
			n++
		}
	}
	return n
}

func openHollows(s *sim.State) int {
	n := 0
	for _, h := range s.Hollows {
		if h != nil {
			n++
		}
	}
	return n
}

func anyDowned(s *sim.State) bool {
	if s.Expedition == nil {
		return false
	}
	for _, m := range s.Expedition.Party {
		if s.Citizens[m.Citizen].Downed {
			return true
		}
	}
	return false
}

var lessonRules = map[string]lessonRule{
	// Day one, before anything else: nobody is posted.
	"stewards": {[]string{"city"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		return "stewards", posted(s) == 0
	}},
	// Once one steward stands somewhere, the forecast has something to show.
	"tonight": {[]string{"city"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		return "tonight", posted(s) > 0
	}},
	// The forecast says a district turns tonight: point at it.
	"neglect": {[]string{"city"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		f := sim.Forecast(*s)
		return districtAnchor(f.Turned), f.Turned.Valid()
	}},
	// A district turned at this dusk.
	"turning": {[]string{"dusk"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		return "inspector", s.Dusk != nil && s.Dusk.Turned.Valid()
	}},
	// There is a hollow to send a party into.
	"party": {[]string{"dusk"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		return "party", openHollows(s) > 0
	}},
	// On the hollow map, with a way deeper to point at.
	"hollow": {[]string{"map"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		exp := s.Expedition
		return "room", exp != nil && len(s.Hollows[exp.District].Rooms[exp.Room].Exits) > 0
	}},
	"fight": {[]string{"combat"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		return "intent", true
	}},
	// The first time someone goes down.
	"downed": {[]string{"combat", "map"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		return "downed", anyDowned(s)
	}},
	// The first dawn after a district turned: there are chips to point at.
	"report": {[]string{"report"}, func(g *sim.Game, _ *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		for _, e := range g.Tonight() {
			if e.Kind == sim.EvTurned {
				return "chips", true
			}
		}
		return "", false
	}},
	// A morning with a district still turned.
	"open": {[]string{"city"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		for d := range s.Districts {
			if s.Districts[d].Turned {
				return districtAnchor(content.DistrictID(d)), true
			}
		}
		return "", false
	}},
	// The Ledger has its first entry.
	"ledger": {[]string{"city"}, func(_ *sim.Game, _ *sim.State, l *sim.Ledger, _ Choices) (string, bool) {
		return "ledger", len(l.Entries) > 0
	}},
	// The first material came home: neglect is also a harvest.
	"workshop": {[]string{"city"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		for _, n := range s.Materials {
			if n > 0 {
				return "workshop", true
			}
		}
		return "", false
	}},
	// From the second day: a building that is ruined, or one that is kept.
	"buildings": {[]string{"city"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		if s.Day < 2 {
			return "", false
		}
		kept := content.NoDistrict
		for d := range s.Districts {
			if s.Districts[d].Turned {
				continue
			}
			for _, b := range s.Districts[d].Buildings {
				if b.Condition < content.T.RuinThreshold {
					return districtAnchor(content.DistrictID(d)), true
				}
				if b.Condition >= content.T.HavenThreshold && !kept.Valid() {
					kept = content.DistrictID(d)
				}
			}
		}
		return districtAnchor(kept), kept.Valid()
	}},
	// From the second day, when the stores can pay for a decree.
	"decree": {[]string{"city"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, ch Choices) (string, bool) {
		if s.Day < 2 || s.DecreeIssued {
			return "", false
		}
		for id := content.DecreeID(0); id < content.NumDecrees; id++ {
			if _, _, err := sim.Apply(*s, sim.IssueDecree(id, ch.Selected)); err == nil {
				return "decrees", true
			}
		}
		return "", false
	}},
	// A dusk when nothing turned and nothing is open.
	"quiet": {[]string{"dusk"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		return "rise", s.Dusk != nil && !s.Dusk.Turned.Valid() && openHollows(s) == 0
	}},
	// The Dreamer is half way to the lid.
	"half": {[]string{"city"}, func(_ *sim.Game, s *sim.State, _ *sim.Ledger, _ Choices) (string, bool) {
		return "dreamer", s.Dreamer >= content.T.DreamerMax/2
	}},
}

// CityNotesPerDay is how many notes the city shows in one day. The first day
// needs three: the stewards, the forecast, and the district about to turn.
const CityNotesPerDay = 3

// NewHint is the note to show on a screen now, or nil. One note shows at a
// time: the first unread one, in the story's order, whose moment has come.
// After a note is closed the next waits until the player has done something.
func NewHint(screen string, g *sim.Game, l *sim.Ledger, ch Choices) *Hint {
	if g == nil || ch.Hush {
		return nil
	}
	if screen == "city" && ch.NotesDay == g.State.Day && ch.NotesToday >= CityNotesPerDay {
		return nil // enough for one day: the rest keep until tomorrow
	}
	for _, ls := range content.Lessons {
		rule, ok := lessonRules[ls.Slug]
		if !ok || ch.Read[ls.Slug] {
			continue
		}
		here := false
		for _, sc := range rule.screens {
			here = here || sc == screen
		}
		if !here {
			continue
		}
		anchor, ok := rule.when(g, &g.State, l, ch)
		if !ok {
			continue
		}
		h := &Hint{Slug: ls.Slug, Anchor: anchor, Voice: ls.Voice, Do: ls.Instruction()}
		h.Dismiss = Choice("dismiss-hint:"+ls.Slug, "Got it", "Close this note. It is kept in the Ledger, under Notes.")
		h.Stop = Choice("dismiss-hint:all", "No more notes", "Show no more of the old warden's notes. All of them can be read in the Ledger, under Notes.")
		return h
	}
	return nil
}

// AllRead marks every note read.
func AllRead() map[string]bool {
	out := map[string]bool{}
	for _, ls := range content.Lessons {
		out[ls.Slug] = true
	}
	return out
}
