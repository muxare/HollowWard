package model

import (
	"fmt"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// The four steps of the loop, as the ribbon shows them.
const (
	LoopDay = iota
	LoopDusk
	LoopNight
	LoopDawn
)

// LoopNames are the ribbon's labels.
var LoopNames = [4]string{"Day", "Dusk", "Night", "Dawn"}

// Pip is one night on the tenure track.
type Pip struct {
	Night   int
	Past    bool
	Current bool
	Turned  content.DistrictID // the district that turned that night, or NoDistrict
	Cleared bool               // a heart was cleared that night
	Open    int                // hollows still open when that night ended
	Dreamer int                // the meter after that dusk, in tenths
	Broke   bool               // the lid broke at this dusk
	Tip     string
}

// TopBar is the strip every in-tenure screen carries: where the player is in
// the loop, how many nights remain, and how close the lid is to breaking.
type TopBar struct {
	Loop       int
	Night      int
	Nights     int
	Track      []Pip
	Dreamer    int // tenths
	DreamerMax int
	Ghost      int // tenths the meter will rise tonight if the day ended now; 0 outside the day
	DreamerTip string
	Stores     content.Cost
	Materials  content.Materials
	Ledger     Action
	Badge      int
}

// Track reads the tenure's nights out of the event log.
func Track(log []sim.Event, s *sim.State) []Pip {
	nights := content.T.Nights
	pips := make([]Pip, nights)
	for i := range pips {
		pips[i] = Pip{Night: i + 1, Turned: content.NoDistrict}
	}
	open := map[content.DistrictID]bool{}
	at := func(day int) *Pip {
		if day < 1 || day > nights {
			return &Pip{}
		}
		return &pips[day-1]
	}
	for _, e := range log {
		switch e.Kind {
		case sim.EvTurned:
			at(e.Day).Turned = e.District
			open[e.District] = true
		case sim.EvDreamerRose:
			at(e.Day).Dreamer = e.V
		case sim.EvRestored:
			at(e.Day).Cleared = true
			delete(open, e.District)
		case sim.EvNightEnded:
			p := at(e.Day)
			p.Past, p.Open = true, len(open)
		case sim.EvTenureEnded:
			if sim.Outcome(e.ID) == sim.LostLid {
				p := at(e.Day)
				p.Past, p.Broke, p.Open = true, true, len(open)
			}
		}
	}
	for i := range pips {
		p := &pips[i]
		p.Current = !p.Past && s.Phase != sim.PhaseOver && p.Night == s.Day
		switch {
		case p.Past:
			what := "a quiet night"
			if p.Turned.Valid() {
				what = fmt.Sprintf("the %s turned", p.Turned)
			}
			p.Tip = fmt.Sprintf("Night %d: %s.", p.Night, what)
			if p.Cleared {
				p.Tip += " A heart was cleared."
			}
			if p.Open > 0 {
				p.Tip += fmt.Sprintf(" %s left open.", count(p.Open, "hollow", "hollows"))
			}
			if p.Broke {
				p.Tip += " The lid broke."
			}
			p.Tip += fmt.Sprintf(" The Dreamer stood at %s.", Tenths(p.Dreamer))
		case p.Current:
			p.Tip = fmt.Sprintf("Night %d: tonight.", p.Night)
		default:
			p.Tip = fmt.Sprintf("Night %d: to come.", p.Night)
		}
	}
	return pips
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// NewTopBar builds the top bar.
func NewTopBar(g *sim.Game, ch Choices) TopBar {
	s := &g.State
	t := content.T
	b := TopBar{
		Night: s.Day, Nights: t.Nights,
		Track:   Track(g.Log, s),
		Dreamer: s.Dreamer, DreamerMax: t.DreamerMax,
		Stores: s.Resources, Materials: s.Materials,
		Badge: ch.Badge,
	}
	switch {
	case ch.Overlay == "report":
		b.Loop, b.Night = LoopDawn, max(s.Day-1, 1)
		if s.Phase == sim.PhaseOver {
			b.Night = s.Nights
		}
	case s.Phase == sim.PhaseDusk:
		b.Loop = LoopDusk
	case s.Phase == sim.PhaseNight:
		b.Loop = LoopNight
	default:
		b.Loop = LoopDay
	}
	if s.Phase == sim.PhaseDay && ch.Overlay == "" {
		f := sim.Forecast(*s)
		b.Ghost = f.After - f.Before
	}
	b.DreamerTip = fmt.Sprintf("The Dreamer: %s of %d.\nIt rises every dusk: by the turned district's Neglect over ten, or by %s on a quiet night, plus %s for every district still turned from an earlier night.\nAt %d the lid breaks and the tenure ends.",
		Tenths(s.Dreamer), t.DreamerMax/10, Tenths(t.DreamerQuiet), Tenths(t.DreamerPerOpenHollow), t.DreamerMax/10)
	if b.Ghost > 0 {
		b.DreamerTip += fmt.Sprintf("\nIf the day ended now it would rise by %s tonight.", Tenths(b.Ghost))
	}
	b.Ledger = Choice("ledger", "Ledger", "What earlier wardens learned: which neglect breeds which horror.")
	b.Ledger.Key = "L"
	return b
}
