package model

import (
	"fmt"
	"strings"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// Chip is a cause, ready to show: "Market Supply was 18", with the need or
// building it points at. Clicking one leads back to that piece of the city.
type Chip struct {
	ID       string // the cause's id: "market/supply"
	Text     string
	Source   sim.CauseSource
	District content.DistrictID
	Need     content.Need // the need it is about, or NoNeed
	Building int          // the building it is about, or -1
	Value    int
	Go       Action // selects the district and highlights the thing
}

// NewChip makes the chip for a cause.
func NewChip(c sim.Cause) Chip {
	ch := Chip{ID: c.ID, Text: Capital(c.Describe()), Source: c.Source, Need: content.NoNeed, Building: -1, Value: c.ValueAtGeneration, District: content.NoDistrict}
	slug, thing, _ := strings.Cut(c.ID, "/")
	ch.District = DistrictBySlug(slug)
	if ch.District.Valid() {
		for n := content.Need(0); n < content.NumNeeds; n++ {
			if c.Source == sim.FromNeed && n.Slug() == thing {
				ch.Need = n
			}
		}
		for b, def := range content.Districts[ch.District].Buildings {
			if c.Source == sim.FromBuilding && def.Slug == thing {
				ch.Building = b
			}
		}
	}
	ch.Go = Choice("chip:"+c.ID, ch.Text, "Show this in the city.")
	return ch
}

// NeedView is one need of a district.
type NeedView struct {
	Need      content.Need
	Value     int
	Level     Level
	Decay     int  // lost per day
	Breeds    bool // below the line: it breeds its family in a hollow
	Grievance bool // the lowest need: the key figure's grievance
	Focus     bool // highlighted because a chip pointed here
}

// BuildingView is one building of a district.
type BuildingView struct {
	Index     int
	Name      string
	Condition int
	Ruined    bool   // below 30: a hazard room in a hollow, and +10 Neglect
	Kept      bool   // 70 or more: a safe room in a hollow
	Warded    bool   // decays half as fast
	Decay     int    // lost per day
	Becomes   string // what it would be in a hollow, in words
	Focus     bool
	Tip       string
	Inspect   Action
}

// State is the building's state in a word, so colour never carries it alone.
func (b BuildingView) State() string {
	switch {
	case b.Ruined:
		return "ruined"
	case b.Kept:
		return "kept"
	}
	return "worn"
}

// ResidentView is one citizen, as the map shows them.
type ResidentView struct {
	ID        int
	Name      string
	Job       content.JobID
	WorkPct   int
	Exhausted bool
	Scarred   bool
	Dead      bool
	Tip       string
	Inspect   Action
}

// Status is the resident's state in a word.
func (r ResidentView) Status() string {
	switch {
	case r.Dead:
		return "dead"
	case r.Exhausted:
		return "exhausted"
	}
	return "working"
}

// PostedView is a steward standing in a district.
type PostedView struct {
	Steward int
	Name    string
	Plan    string // what it will do at day's end: "+30 Supply, +15 Granary"
	Armed   bool
	Arm     Action
}

// DistrictView is one district on the map.
type DistrictView struct {
	ID           content.DistrictID
	Name         string
	Selected     bool
	Turned       bool
	TurnedNight  int
	Neglect      int
	Level        Level
	CanTurn      bool // Neglect is at or past the point where a district can turn
	TurnsTonight bool // the forecast says this one turns if the day ended now
	Needs        [content.NumNeeds]NeedView
	Buildings    []BuildingView
	FigureTitle  string
	FigureName   string
	Grievance    content.Need
	Residents    []ResidentView
	Output       content.Cost // what it makes today, after the stewards have worked
	OutputText   string       // "+4 coin", or "makes nothing"
	Posted       []PostedView
	LensText     string // what the current lens says about it
	LensLevel    Level  // and how to tint it
	Working      int    // residents at work today
	Tired        int    // residents exhausted
	Dead         int    // residents dead
	Press        Action // a click: open it, or post the armed steward here
	Drops        [content.NumStewards]Action
	Tip          string
}

// StewardView is one of the three stewards.
type StewardView struct {
	Index int
	Name  string
	Idle  bool
	Where content.DistrictID
	Plan  string
	Armed bool
	Arm   Action
}

// RisePart is one reason the Dreamer rises, with its share.
type RisePart struct {
	Tenths int
	Text   string
}

// Forecast is what tonight holds if the day ended now.
type Forecast struct {
	Quiet     bool
	Turns     content.DistrictID
	Neglect   int
	Chips     []Chip
	Parts     []RisePart
	Total     int    // the Dreamer's rise, in tenths
	LidBreaks bool   // the lid would break tonight
	Pending   bool   // today's card is unanswered: this is as things stand
	Headline  string // "The Market turns" or "A quiet night"
	Text      string // "Tonight: the Market turns, Dreamer +5.3."
}

// EventView is today's event card.
type EventView struct {
	Title    string
	Text     string
	District content.DistrictID // the district it concerns
	Resolved bool
	Result   string
	Choices  []Action
}

// City is the day screen: the village and what the warden manages in it.
type City struct {
	Day       int
	Districts [content.NumDistricts]DistrictView
	Dreamer   int // tenths: the Lid cracks in proportion
	Cracks    int
	Lid       Action
	Forecast  Forecast
	Stewards  [content.NumStewards]StewardView
	Event     *EventView
	Lens      Lens
	Lenses    []Action
	Total     content.Cost // what the whole city makes today
	TotalText string
}

// ActionBar is the strip along the bottom.
type ActionBar struct {
	Note     string   // a line on the left: "Decree (one a day)"
	Actions  []Action // the left-hand buttons
	Extra    []Action // set a little apart: the Workshop
	Forecast string   // repeated beside the primary action
	Warn     bool     // the forecast is bad news
	Primary  Action
	Second   []Action // beside the primary action
}

// ShortName drops "Steward " from a steward's name.
func ShortName(i int) string { return strings.TrimPrefix(content.StewardNames[i], "Steward ") }

// CostText prints a cost in words: "4 coin, 6 timber".
func CostText(c content.Cost) string {
	var parts []string
	for r, v := range c {
		if v > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", v, content.Resource(r)))
		}
	}
	return strings.Join(parts, ", ")
}

func planText(p sim.StewardPlan) string {
	if !p.Posted {
		return ""
	}
	s := fmt.Sprintf("+%d %s", p.NeedGain, p.Need)
	if p.Building >= 0 {
		s += fmt.Sprintf(", +%d %s", p.BuildingGain, content.Districts[p.District].Buildings[p.Building].Name)
	}
	return s
}

func riseParts(rise []sim.Rise) []RisePart {
	var out []RisePart
	for _, r := range rise {
		switch r.Reason {
		case sim.RiseTurned:
			out = append(out, RisePart{r.Tenths, fmt.Sprintf("the %s %s", r.District, r.District.Verb("turns", "turn"))})
		case sim.RiseOpen:
			out = append(out, RisePart{r.Tenths, fmt.Sprintf("the %s %s still turned", r.District, r.District.Verb("is", "are"))})
		default:
			out = append(out, RisePart{r.Tenths, "a quiet night: it stirs anyway"})
		}
	}
	return out
}

// NewForecast turns the sim's forecast into what the screen says.
func NewForecast(s *sim.State, f sim.DayForecast) Forecast {
	out := Forecast{Turns: f.Turned, Quiet: !f.Turned.Valid(), Neglect: f.Neglect, Total: f.After - f.Before, LidBreaks: f.LidBreaks,
		Parts: riseParts(f.Rise), Pending: s.Card != nil && !s.Card.Resolved}
	for _, c := range f.Causes {
		out.Chips = append(out.Chips, NewChip(c.Cause))
	}
	if out.Quiet {
		out.Headline = "A quiet night"
		out.Text = fmt.Sprintf("Tonight: quiet night, Dreamer +%s.", Tenths(out.Total))
	} else {
		out.Headline = fmt.Sprintf("The %s %s", f.Turned, f.Turned.Verb("turns", "turn"))
		out.Text = fmt.Sprintf("Tonight: the %s %s, Dreamer +%s.", f.Turned, f.Turned.Verb("turns", "turn"), Tenths(out.Total))
	}
	if out.LidBreaks {
		out.Text += " The lid breaks."
	}
	return out
}

func residentView(c *sim.Citizen) ResidentView {
	r := ResidentView{ID: c.ID, Name: c.Name, Job: c.Job, WorkPct: c.WorkPct(), Exhausted: c.Exhausted && c.Alive, Scarred: len(c.Scars) > 0, Dead: !c.Alive}
	job := content.Jobs[c.Job]
	switch {
	case r.Dead:
		r.Tip = fmt.Sprintf("%s, %s. Dead.", c.Name, job.Name)
	default:
		r.Tip = fmt.Sprintf("%s, %s. Works at %d%% today.", c.Name, job.Name, r.WorkPct)
		if r.Exhausted {
			r.Tip += " Exhausted: fought last night."
		}
		if r.Scarred {
			r.Tip += " Scarred."
		}
	}
	r.Inspect = Choice(fmt.Sprintf("inspect:citizen:%d", c.ID), c.Name, "Open "+c.Name+".")
	return r
}

// NewCity builds the day screen's view model.
func NewCity(g *sim.Game, ch Choices) City {
	s := &g.State
	t := content.T
	f := sim.Forecast(*s)
	city := City{Day: s.Day, Dreamer: s.Dreamer, Cracks: s.Dreamer / 100, Lens: ch.Lens, Forecast: NewForecast(s, f)}
	city.Lid = Choice("inspect:lid", "The Lid", "The seal over the thing that dreams. Its cracks follow the Dreamer.")

	for i := range s.Stewards {
		post := s.Stewards[i]
		v := StewardView{Index: i, Name: ShortName(i), Idle: !post.District.Valid(), Where: post.District, Plan: planText(f.Stewards[i]), Armed: ch.Armed == i}
		v.Arm = Choice(fmt.Sprintf("steward:%d", i), v.Name, "Click, then click a district, or drag onto one.")
		v.Arm.Key, v.Arm.On = fmt.Sprint(i+1), v.Armed
		city.Stewards[i] = v
	}

	focusDistrict, focusThing, _ := strings.Cut(ch.Focus, "/")
	for id := content.DistrictID(0); id < content.NumDistricts; id++ {
		d := &s.Districts[id]
		def := content.Districts[id]
		rep := sim.Neglect(d)
		v := DistrictView{ID: id, Name: def.Name, Selected: ch.Selected == id, Turned: d.Turned, Neglect: rep.Neglect, Level: NeglectLevel(rep.Neglect),
			CanTurn: rep.Neglect >= t.TurnThreshold, TurnsTonight: f.Turned == id, FigureTitle: def.FigureTitle, FigureName: d.Figure, Grievance: d.Grievance(), Output: f.Output[id]}
		if h := s.Hollows[id]; d.Turned && h != nil {
			v.TurnedNight = h.Night
		}
		focused := focusDistrict == id.Slug()
		for n := content.Need(0); n < content.NumNeeds; n++ {
			v.Needs[n] = NeedView{Need: n, Value: d.Needs[n], Level: NeedLevel(d.Needs[n]), Decay: s.NeedDecay(id, n),
				Breeds: d.Needs[n] < t.EnemyNeedBelow, Grievance: n == v.Grievance, Focus: focused && focusThing == n.Slug()}
		}
		for b := range d.Buildings {
			bd := def.Buildings[b]
			bv := BuildingView{Index: b, Name: bd.Name, Condition: d.Buildings[b].Condition, Ruined: d.Buildings[b].Condition < t.RuinThreshold,
				Kept: d.Buildings[b].Condition >= t.HavenThreshold, Warded: d.Buildings[b].Warded, Decay: t.BuildingDecay, Focus: focused && focusThing == bd.Slug}
			if bv.Warded {
				bv.Decay = t.BuildingDecay / t.WardDivisor
			}
			switch {
			case bv.Ruined:
				bv.Becomes = "hazard: " + bd.Hazard
			case bv.Kept:
				bv.Becomes = "safe room: " + bd.Haven
			}
			bv.Tip = fmt.Sprintf("%s: %d, %s. Loses %d a day.", bd.Name, bv.Condition, bv.State(), bv.Decay)
			if bv.Becomes != "" {
				bv.Tip += " In a hollow, a " + bv.Becomes + "."
			}
			if bv.Warded {
				bv.Tip += " Warded."
			}
			bv.Inspect = Choice("chip:"+id.Slug()+"/"+bd.Slug, bd.Name, "Show the "+bd.Name+".")
			v.Buildings = append(v.Buildings, bv)
		}
		working, tired, dead := 0, 0, 0
		for c := range s.Citizens {
			if s.Citizens[c].Home != id {
				continue
			}
			rv := residentView(&s.Citizens[c])
			v.Residents = append(v.Residents, rv)
			switch {
			case rv.Dead:
				dead++
			case rv.Exhausted:
				tired++
			default:
				working++
			}
		}
		v.Working, v.Tired, v.Dead = working, tired, dead
		for i, post := range s.Stewards {
			if post.District == id {
				v.Posted = append(v.Posted, PostedView{Steward: i, Name: ShortName(i), Plan: city.Stewards[i].Plan, Armed: ch.Armed == i, Arm: city.Stewards[i].Arm})
			}
		}
		switch {
		case d.Turned:
			v.OutputText = "makes nothing"
		case v.Output.IsZero():
			v.OutputText = "+0"
		default:
			v.OutputText = "+" + CostText(v.Output)
		}
		for r := range v.Output {
			city.Total[r] += v.Output[r]
		}

		// The lens: what to print large, and how to tint.
		v.LensLevel, v.LensText = v.Level, fmt.Sprintf("Neglect %d", v.Neglect)
		switch ch.Lens {
		case LensSupply, LensOrder, LensUpkeep:
			n := content.Need(ch.Lens - LensSupply)
			v.LensLevel, v.LensText = v.Needs[n].Level, fmt.Sprintf("%s %d", n, v.Needs[n].Value)
		case LensOutput:
			v.LensText, v.LensLevel = v.OutputText, Good
			if v.Output.IsZero() {
				v.LensLevel = Warn
			}
		case LensPeople:
			v.LensText = fmt.Sprintf("%d working, %d exhausted, %d dead", working, tired, dead)
			v.LensLevel = Good
			switch {
			case dead > 0:
				v.LensLevel = Danger
			case tired > 0:
				v.LensLevel = Warn
			}
		}
		if d.Turned {
			v.LensLevel = Danger
		}

		// A click opens the district, or posts the armed steward to it.
		if ch.Armed >= 0 && ch.Armed < len(s.Stewards) {
			v.Press = Offer(s, v.Name, fmt.Sprintf("Post %s to the %s.", ShortName(ch.Armed), def.Name), sim.AssignSteward(ch.Armed, id, content.NoNeed, -1))
		} else {
			v.Press = Choice("select:"+id.Slug(), v.Name, "Open the "+def.Name+".")
		}
		for i := range v.Drops {
			v.Drops[i] = Offer(s, v.Name, "", sim.AssignSteward(i, id, content.NoNeed, -1))
		}
		v.Tip = fmt.Sprintf("The %s. Neglect %d.", def.Name, v.Neglect)
		if d.Turned {
			v.Tip = fmt.Sprintf("The %s, turned on night %d. It makes nothing and adds %s to the Dreamer each dusk.", def.Name, v.TurnedNight, Tenths(t.DreamerPerOpenHollow))
		}
		city.Districts[id] = v
	}
	if city.Total.IsZero() {
		city.TotalText = "The city makes nothing today."
	} else {
		city.TotalText = "The city makes " + CostText(city.Total) + " today."
	}

	for l := Lens(0); l < NumLenses; l++ {
		a := Choice("lens:"+l.Slug(), l.String(), "Colour the map by "+strings.ToLower(l.String())+". A lens changes the drawing, never the city.")
		a.On = l == ch.Lens
		city.Lenses = append(city.Lenses, a)
	}

	if s.Card != nil {
		card := content.EventCards[s.Card.Card]
		ev := &EventView{Title: card.Title, Text: strings.ReplaceAll(card.Text, "{district}", s.Card.District.String()), District: s.Card.District, Resolved: s.Card.Resolved}
		if ev.Resolved {
			pick := card.Choices[s.Card.Choice]
			ev.Result = pick.Label + ". " + pick.Result
		} else {
			for i, c := range card.Choices {
				a := Offer(s, c.Label, "", sim.ResolveEvent(i))
				a.Cost = c.Cost
				ev.Choices = append(ev.Choices, a)
			}
		}
		city.Event = ev
	}
	return city
}

// NewCityBar builds the day's action bar: decrees, the Workshop, End the day.
func NewCityBar(g *sim.Game, ch Choices, f Forecast) ActionBar {
	s := &g.State
	bar := ActionBar{Note: "Decree, one a day", Forecast: f.Text, Warn: !f.Quiet || f.LidBreaks}
	if s.DecreeIssued {
		bar.Note = "Today's decree is issued"
	}
	if f.Pending {
		bar.Forecast += " As things stand: the event is unanswered."
	}
	for id := content.DecreeID(0); id < content.NumDecrees; id++ {
		dec := content.Decrees[id]
		label := dec.Name
		if dec.Targeted {
			label += ": " + ch.Selected.String()
		}
		a := Offer(s, label, dec.Text, sim.IssueDecree(id, ch.Selected))
		a.Cost = dec.Cost
		bar.Actions = append(bar.Actions, a)
	}
	n := 0
	for id := content.UpgradeID(0); id < content.NumUpgrades; id++ {
		if !content.Upgrades[id].Building && !s.Owned[id] && s.CanBuy(id) {
			n++
		}
	}
	shop := Choice("workshop", "Workshop", "What the city can make from hungerbone, ash-masks and blackcap.")
	if n > 0 {
		shop.Label = fmt.Sprintf("Workshop (%d)", n)
		shop.On = true
	}
	bar.Extra = []Action{shop}
	bar.Primary = Offer(s, "End the day", "Stewards work, districts produce, needs decay. Then dusk.", sim.EndDay())
	bar.Primary.Key = "E"
	return bar
}
