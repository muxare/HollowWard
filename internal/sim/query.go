package sim

import "hollowward/internal/content"

// This file holds read-only questions the presentation asks. None of them
// changes the state it is given or draws from a stream in it: each works on a
// copy, with the same private functions Apply uses, so no rule lives twice.

// DayForecast is what the end of the day and the dusk after it would do if
// the day ended now.
type DayForecast struct {
	Stewards  [content.NumStewards]StewardPlan   `json:"stewards"` // what each posted steward will do
	Output    [content.NumDistricts]content.Cost `json:"output"`   // what each district will make today
	Turned    content.DistrictID                 `json:"turned"`   // NoDistrict: a quiet night
	Neglect   int                                `json:"neglect"`  // the turning district's Neglect at dusk
	Causes    []NeglectCause                     `json:"causes"`   // why, largest first
	Before    int                                `json:"before"`   // the Dreamer now, in tenths
	After     int                                `json:"after"`    // and after tonight
	Rise      []Rise                             `json:"rise"`     // the rise in parts
	LidBreaks bool                               `json:"lid_breaks"`
}

// StewardPlan is what one steward will do at day's end, with "the lowest
// need" and "the worst building" resolved and the gains capped as the rules
// cap them.
type StewardPlan struct {
	Posted       bool               `json:"posted"`
	District     content.DistrictID `json:"district"`
	Need         content.Need       `json:"need"`
	NeedGain     int                `json:"need_gain"`
	Building     int                `json:"building"` // -1: the district has none
	BuildingGain int                `json:"building_gain"`
}

// Forecast says what the end of the day and the dusk after it would do if the
// day ended now. It runs the real day tick and the real dusk on a copy. An
// event card that has not been answered is left unanswered: its effects are
// not guessed. Outside the day there is nothing to forecast.
func Forecast(s State) DayForecast {
	f := DayForecast{Turned: content.NoDistrict, Before: s.Dreamer, After: s.Dreamer}
	for i := range f.Stewards {
		f.Stewards[i] = StewardPlan{District: content.NoDistrict, Need: content.NoNeed, Building: -1}
	}
	if s.Phase != PhaseDay {
		return f
	}
	n := s.Clone()
	l := &log{day: n.Day}
	n.closeDay(l)
	for _, e := range l.events {
		switch e.Kind {
		case EvStewardWorked:
			p := &f.Stewards[e.V]
			p.Posted, p.District, p.NeedGain = true, e.District, e.N
			for need := content.Need(0); need < content.NumNeeds; need++ {
				if need.Slug() == e.ID {
					p.Need = need
				}
			}
		case EvRepaired:
			p := &f.Stewards[e.V]
			p.BuildingGain = e.N
			for b, def := range content.Districts[e.District].Buildings {
				if def.Slug == e.ID {
					p.Building = b
				}
			}
		case EvProduced:
			for r := content.Resource(0); r < content.NumResources; r++ {
				if r.String() == e.ID {
					f.Output[e.District][r] = e.N
				}
			}
		}
	}
	if rep := n.Dusk; rep != nil {
		f.Turned, f.Neglect, f.Causes = rep.Turned, rep.Neglect, rep.Causes
		f.Before, f.After, f.Rise = rep.Before, rep.After, rep.Rise
	}
	f.LidBreaks = n.Outcome == LostLid
	return f
}

// WorkCost is what a night in a hollow costs the city the next day.
type WorkCost struct {
	WorkPct int          `json:"work_pct"` // the citizen's work rate tomorrow, in percent
	Lost    content.Cost `json:"lost"`     // what their home district makes less of
}

// FightCost says what sending a citizen out tonight costs the city tomorrow:
// their work rate after a fight, and the output their home district loses,
// measured at its needs as they stand.
func FightCost(s State, citizen int) WorkCost {
	if citizen < 0 || citizen >= len(s.Citizens) || !s.Citizens[citizen].Alive {
		return WorkCost{}
	}
	n := s.Clone()
	c := &n.Citizens[citizen]
	c.Exhausted = false
	rested := n.Output(c.Home)
	c.Exhausted = true
	tired := n.Output(c.Home)
	cost := WorkCost{WorkPct: c.WorkPct()}
	for r := range rested {
		cost.Lost[r] = rested[r] - tired[r]
	}
	return cost
}

// ActPreview is what the acting citizen's move would do, before any enemy
// answers it.
type ActPreview struct {
	Blows  []Blow `json:"blows"`  // one per enemy hurt
	Healed int    `json:"healed"` // HP given back to an ally
}

// Blow is damage to one enemy.
type Blow struct {
	Enemy  int  `json:"enemy"` // its index in the room
	Damage int  `json:"damage"`
	Falls  bool `json:"falls"`
}

// PreviewAct says what the acting citizen's move would do. It makes the move
// on a copy and reads the difference. A move the rules refuse returns their
// error.
func PreviewAct(s State, action ActionKind, target int) (ActPreview, error) {
	var p ActPreview
	if s.Phase != PhaseNight || s.Expedition == nil {
		return p, ErrWrongPhase
	}
	n := s.Clone()
	if err := n.perform(Act(action, target), &log{day: n.Day}); err != nil {
		return p, err
	}
	was, now := s.Hollows[s.Expedition.District].Rooms[s.Expedition.Room].Enemies, n.room().Enemies
	for i := range was {
		if d := was[i].HP - now[i].HP; d > 0 {
			p.Blows = append(p.Blows, Blow{Enemy: i, Damage: d, Falls: now[i].HP == 0})
		}
	}
	for _, m := range s.Expedition.Party {
		if d := n.Citizens[m.Citizen].HP - s.Citizens[m.Citizen].HP; d > 0 {
			p.Healed += d
		}
	}
	return p, nil
}

// Turn is one place in this round's order, as the fight will play it.
type Turn struct {
	Actor
	Done bool `json:"done"` // has acted this round
	Now  bool `json:"now"`  // acts now
	Out  bool `json:"out"`  // fallen since the order was set: will be skipped
}

// Initiative is this round's order of play, or nil when there is no fight.
func (s *State) Initiative() []Turn {
	if s.Expedition == nil || s.Expedition.Fight == nil {
		return nil
	}
	f, r := s.Expedition.Fight, s.room()
	out := make([]Turn, 0, len(f.Order))
	for i, a := range f.Order {
		t := Turn{Actor: a, Done: i < f.Turn, Now: i == f.Turn}
		if a.Enemy {
			t.Out = r.Enemies[a.Index].HP <= 0
		} else {
			t.Out = s.Citizens[s.Expedition.Party[a.Index].Citizen].Downed
		}
		out = append(out, t)
	}
	return out
}
