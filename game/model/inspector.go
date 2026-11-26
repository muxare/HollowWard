package model

import (
	"fmt"
	"strings"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// The glyph names of the icon set, for view models that carry an icon.

// NeedIcon is the glyph of a need.
func NeedIcon(n content.Need) string {
	if !n.Valid() {
		return "dot"
	}
	return [...]string{"supply", "order", "upkeep"}[n]
}

// FamilyIcon is the glyph of an enemy family.
func FamilyIcon(f content.Family) string {
	if !f.Valid() {
		return "dot"
	}
	return [...]string{"hunger", "riot", "rot"}[f]
}

// MaterialIcon is the glyph of what a family drops.
func MaterialIcon(f content.Family) string {
	if !f.Valid() {
		return "dot"
	}
	return [...]string{"bone", "mask", "cap"}[f]
}

// ResourceIcon is the glyph of a resource.
func ResourceIcon(r content.Resource) string {
	if r < 0 || r >= content.NumResources {
		return "dot"
	}
	return [...]string{"coin", "grain", "timber"}[r]
}

// DistrictIcon is the glyph of a district.
func DistrictIcon(d content.DistrictID) string {
	if !d.Valid() {
		return "dot"
	}
	return "d-" + d.Slug()
}

// JobIcon is the glyph of a job.
func JobIcon(j content.JobID) string { return "job-" + content.Jobs[j].Slug }

// Bar is a small meter in a row.
type Bar struct {
	Value int
	Top   int
	Level Level
	Need  content.Need // colours the bar by need; NoNeed colours it by level
}

// Row is one line of the inspector: an icon, a name, a bar, a value, a note,
// a cause chip and actions, any of which may be absent. No row is a
// paragraph: the longest text wraps to two lines.
type Row struct {
	Icon    string
	Need    content.Need // colours the icon; NoNeed leaves it plain
	Text    string
	Bar     *Bar
	Value   string
	Level   Level
	Graded  bool // colour the value by Level
	Note    string
	Chip    *Chip
	Actions []Action
	Focus   bool // highlighted: a chip pointed here
	Dim     bool
}

// Section is a titled group of rows.
type Section struct {
	Title string
	Note  string
	Rows  []Row
}

// Inspector is the right-hand panel: the full explanation of whatever was
// clicked.
type Inspector struct {
	Icon     string
	Title    string
	Sub      string
	Sections []Section
}

func plain(text string) Row { return Row{Need: content.NoNeed, Text: text} }

func chipRow(text string, c sim.Cause, dim bool) Row {
	ch := NewChip(c)
	return Row{Need: content.NoNeed, Text: text, Chip: &ch, Dim: dim}
}

func previewRows(lines []sim.PreviewLine) []Row {
	var rows []Row
	for _, p := range lines {
		rows = append(rows, chipRow(p.Text, p.Cause, !p.Known))
	}
	if len(rows) == 0 {
		rows = append(rows, plain("Nothing: every need is above the line and no building is in ruins or well kept."))
	}
	return rows
}

// WouldBecome is what a district would turn into tonight, as far as the
// Ledger can name it: the real generator, on a throwaway stream.
func WouldBecome(d *sim.District, day int, l *sim.Ledger) []sim.PreviewLine {
	throwaway := sim.NewStream(0, 0)
	h := sim.GenerateHollow(d, day, &throwaway)
	return sim.Preview(l, &h)
}

// NewInspector builds the inspector for the day screen: the subject the
// player clicked, or else the selected district.
func NewInspector(g *sim.Game, l *sim.Ledger, ch Choices) Inspector {
	s := &g.State
	switch ch.Subject.Kind {
	case "lid":
		return lidPanel(s)
	case "citizen":
		if ch.Subject.Index >= 0 && ch.Subject.Index < len(s.Citizens) {
			return citizenPanel(s, ch.Subject.Index)
		}
	}
	return districtPanel(s, l, ch)
}

func lidPanel(s *sim.State) Inspector {
	t := content.T
	f := sim.Forecast(*s)
	in := Inspector{Icon: "dreamer", Title: "The Lid", Sub: "The seal over the thing that dreams"}
	in.Sections = append(in.Sections, Section{Title: "The Dreamer", Rows: []Row{
		{Need: content.NoNeed, Text: "Now", Bar: &Bar{Value: s.Dreamer, Top: t.DreamerMax, Level: Danger, Need: content.NoNeed}, Value: Tenths(s.Dreamer) + " of " + fmt.Sprint(t.DreamerMax/10)},
		plain(fmt.Sprintf("At %d the lid breaks and the tenure ends. It never falls.", t.DreamerMax/10)),
	}})
	rules := Section{Title: "It rises every dusk", Rows: []Row{
		plain("A district turns: its Neglect, over ten."),
		plain(fmt.Sprintf("A quiet night: %s. It stirs anyway.", Tenths(t.DreamerQuiet))),
		plain(fmt.Sprintf("Each district still turned: %s more.", Tenths(t.DreamerPerOpenHollow))),
	}}
	in.Sections = append(in.Sections, rules)
	if s.Phase == sim.PhaseDay {
		tonight := Section{Title: "If the day ended now"}
		for _, p := range riseParts(f.Rise) {
			tonight.Rows = append(tonight.Rows, Row{Need: content.NoNeed, Text: Capital(p.Text), Value: "+" + Tenths(p.Tenths)})
		}
		tonight.Rows = append(tonight.Rows, Row{Need: content.NoNeed, Text: "In all", Value: "+" + Tenths(f.After-f.Before), Graded: true, Level: Warn})
		in.Sections = append(in.Sections, tonight)
	}
	return in
}

// CitizenFacts are the lines every view of a citizen shares.
func citizenRows(c *sim.Citizen) []Row {
	st := c.Stats()
	job := content.Jobs[c.Job]
	ab := content.Abilities[job.Ability]
	rows := []Row{
		{Need: content.NoNeed, Text: "HP", Bar: &Bar{Value: c.HP, Top: st.HP, Level: Good, Need: content.NoNeed}, Value: fmt.Sprintf("%d/%d", c.HP, st.HP)},
		{Need: content.NoNeed, Text: "Attack, Guard, Speed", Value: fmt.Sprintf("%d, %d, %d", st.Attack, st.Guard, st.Speed)},
		{Need: content.NoNeed, Icon: JobIcon(c.Job), Text: ab.Name + ": " + ab.Text},
	}
	for _, tr := range c.Traits {
		rows = append(rows, plain(content.Traits[tr].Name+": "+content.Traits[tr].Text))
	}
	for _, sc := range c.Scars {
		rows = append(rows, Row{Need: content.NoNeed, Icon: "scar", Text: content.Scars[sc].Name + " (scar): " + content.Scars[sc].Text})
	}
	return rows
}

func citizenPanel(s *sim.State, id int) Inspector {
	c := &s.Citizens[id]
	job := content.Jobs[c.Job]
	in := Inspector{Icon: JobIcon(c.Job), Title: c.Name, Sub: fmt.Sprintf("%s of the %s", job.Name, c.Home)}
	if !c.Alive {
		in.Sections = []Section{{Title: "Dead", Rows: []Row{plain("The dead stay dead. The " + c.Home.String() + " work without them.")}}}
		return in
	}
	in.Sections = append(in.Sections, Section{Title: "In the hollow", Rows: citizenRows(c)})
	work := Row{Need: content.NoNeed, Text: "Works today at", Value: fmt.Sprintf("%d%%", c.WorkPct())}
	if c.Exhausted {
		work.Note, work.Icon, work.Graded, work.Level = "exhausted: fought last night", "exhausted", true, Warn
	}
	back := Choice("select:"+c.Home.Slug(), "Back to the "+c.Home.String(), "")
	in.Sections = append(in.Sections, Section{Title: "In the city", Rows: []Row{work, {Need: content.NoNeed, Actions: []Action{back}}}})
	return in
}

func districtPanel(s *sim.State, l *sim.Ledger, ch Choices) Inspector {
	t := content.T
	id := ch.Selected
	if !id.Valid() {
		id = content.Market
	}
	d := &s.Districts[id]
	def := content.Districts[id]
	in := Inspector{Icon: DistrictIcon(id), Title: "The " + def.Name, Sub: def.FigureTitle + " " + d.Figure}
	focusDistrict, focusThing, _ := strings.Cut(ch.Focus, "/")
	focused := func(thing string) bool { return focusDistrict == id.Slug() && focusThing == thing }

	if d.Turned {
		h := s.Hollows[id]
		in.Sections = append(in.Sections, Section{Title: fmt.Sprintf("Turned on night %d", h.Night), Rows: []Row{
			plain("It is a hollow now. It makes nothing."),
			plain(fmt.Sprintf("It adds %s to the Dreamer every dusk until its heart is cleared.", Tenths(t.DreamerPerOpenHollow))),
			plain("Stewards, decrees and events cannot reach it. Send a party in at dusk."),
		}})
		in.Sections = append(in.Sections, Section{Title: "In there, the Ledger says", Rows: previewRows(sim.Preview(l, h))})
		return in
	}

	rep := sim.Neglect(d)
	neg := Section{Title: fmt.Sprintf("Neglect %d", rep.Neglect), Note: fmt.Sprintf("turns at %d or more", t.TurnThreshold)}
	for _, c := range rep.Causes {
		chip := NewChip(c.Cause)
		neg.Rows = append(neg.Rows, Row{Need: content.NoNeed, Bar: &Bar{Value: c.Thirds, Top: 150, Level: NeglectLevel(rep.Neglect), Need: content.NoNeed},
			Value: fmt.Sprintf("%.1f", float64(c.Thirds)/3), Chip: &chip})
	}
	if len(rep.Causes) == 0 {
		neg.Rows = append(neg.Rows, plain("Nothing. Every need is full and every building stands."))
	}
	in.Sections = append(in.Sections, neg)

	needs := Section{Title: "Needs", Note: fmt.Sprintf("below %d a need breeds its family", t.EnemyNeedBelow)}
	for n := content.Need(0); n < content.NumNeeds; n++ {
		v := d.Needs[n]
		note := fmt.Sprintf("-%d a day", s.NeedDecay(id, n))
		if v < t.EnemyNeedBelow {
			note += ", breeds " + content.FamilyOf(n).String()
		}
		if n == d.Grievance() {
			note += ", the grievance"
		}
		needs.Rows = append(needs.Rows, Row{Icon: NeedIcon(n), Need: n, Text: n.String(), Bar: &Bar{Value: v, Top: t.NeedMax, Level: NeedLevel(v), Need: content.NoNeed},
			Value: fmt.Sprint(v), Graded: true, Level: NeedLevel(v), Note: note, Focus: focused(n.Slug())})
	}
	in.Sections = append(in.Sections, needs)

	builds := Section{Title: "Buildings", Note: fmt.Sprintf("ruined below %d, kept at %d", t.RuinThreshold, t.HavenThreshold)}
	for b := range d.Buildings {
		bd := def.Buildings[b]
		cond := d.Buildings[b].Condition
		row := Row{Need: content.NoNeed, Icon: "dot", Text: bd.Name, Bar: &Bar{Value: cond, Top: t.NeedMax, Level: Warn, Need: content.NoNeed}, Value: fmt.Sprint(cond), Graded: true, Level: Warn, Focus: focused(bd.Slug)}
		switch {
		case cond < t.RuinThreshold:
			row.Icon, row.Level, row.Bar.Level, row.Note = "ruin", Danger, Danger, "ruined. Hazard: "+bd.Hazard
		case cond >= t.HavenThreshold:
			row.Icon, row.Level, row.Bar.Level, row.Note = "lit", Good, Good, "kept. Safe room: "+bd.Haven
		default:
			row.Note = "worn"
		}
		if d.Buildings[b].Warded {
			row.Note += ". Warded"
		} else {
			ward := Offer(s, "Ward", content.Upgrades[content.Ward].Text, sim.BuyUpgrade(content.Ward, id, b))
			ward.Mats = content.Upgrades[content.Ward].Cost()
			row.Actions = []Action{ward}
		}
		builds.Rows = append(builds.Rows, row)
	}
	in.Sections = append(in.Sections, builds)

	in.Sections = append(in.Sections, Section{Title: "If it turned tonight", Rows: previewRows(WouldBecome(d, s.Day, l))})

	people := Section{Title: "Residents", Note: "they work by day and can fight by night"}
	for c := range s.Citizens {
		cz := &s.Citizens[c]
		if cz.Home != id {
			continue
		}
		row := Row{Need: content.NoNeed, Icon: JobIcon(cz.Job), Text: cz.Name + ", " + strings.ToLower(content.Jobs[cz.Job].Name), Value: fmt.Sprintf("%d%%", cz.WorkPct()),
			Actions: []Action{Choice(fmt.Sprintf("inspect:citizen:%d", cz.ID), "Open", "Open "+cz.Name+".")}}
		switch {
		case !cz.Alive:
			row.Icon, row.Value, row.Note, row.Dim, row.Actions = "dead", "", "dead", true, nil
		case cz.Exhausted:
			row.Note, row.Graded, row.Level = "exhausted", true, Warn
		}
		if len(cz.Scars) > 0 && cz.Alive {
			row.Note = strings.TrimPrefix(row.Note+", scarred", ", ")
		}
		people.Rows = append(people.Rows, row)
	}
	out := s.Output(id)
	made := "nothing"
	if !out.IsZero() {
		made = CostText(out)
	}
	people.Rows = append(people.Rows, Row{Need: content.NoNeed, Text: "Makes today, as things stand", Value: made})
	in.Sections = append(in.Sections, people)

	stew := Section{Title: "Stewards", Note: fmt.Sprintf("+%d to a need, +%d to a building, at day's end", t.StewardNeed, t.StewardBuilding)}
	for i, post := range s.Stewards {
		name := ShortName(i)
		if post.District != id {
			where := "idle"
			if post.District.Valid() {
				where = "in the " + post.District.String()
			}
			stew.Rows = append(stew.Rows, Row{Need: content.NoNeed, Icon: "steward", Text: name, Note: where,
				Actions: []Action{Offer(s, "Send here", name+" is "+where+".", sim.AssignSteward(i, id, content.NoNeed, -1))}})
			continue
		}
		pick := func(label string, need content.Need, building int, on bool) Action {
			a := Offer(s, label, "", sim.AssignSteward(i, id, need, building))
			a.On = on
			return a
		}
		needRow := Row{Need: content.NoNeed, Icon: "steward", Text: name + ": need", Actions: []Action{pick("lowest", content.NoNeed, post.Building, post.Need == content.NoNeed)}}
		for n := content.Need(0); n < content.NumNeeds; n++ {
			needRow.Actions = append(needRow.Actions, pick(n.String(), n, post.Building, post.Need == n))
		}
		buildRow := Row{Need: content.NoNeed, Text: "building", Actions: []Action{pick("worst", post.Need, -1, post.Building == -1)}}
		for b := range d.Buildings {
			buildRow.Actions = append(buildRow.Actions, pick(def.Buildings[b].Name, post.Need, b, post.Building == b))
		}
		recall := Row{Need: content.NoNeed, Actions: []Action{Offer(s, "Recall "+name, "", sim.RecallSteward(i))}}
		stew.Rows = append(stew.Rows, needRow, buildRow, recall)
	}
	in.Sections = append(in.Sections, stew)
	return in
}

// --- The Workshop ---

// UpgradeView is one thing the city can make.
type UpgradeView struct {
	Name  string
	Text  string
	Cost  content.Materials
	Owned bool
	Ward  bool   // bought on a building, in the inspector
	Make  Action // the action that makes it
}

// Chain is pillar 3 as a picture: starve a need, meet its family, take its
// material, make something of it.
type Chain struct {
	Needs    []content.Need // the needs to starve; their families and materials follow
	Held     []int          // how much of each material the city holds
	Upgrades []UpgradeView
}

// Workshop is the drawer that replaces the upgrades screen.
type Workshop struct {
	Chains []Chain
	Close  Action
}

// NewWorkshop builds the Workshop drawer.
func NewWorkshop(g *sim.Game) Workshop {
	s := &g.State
	w := Workshop{Close: Choice("close-drawer", "Close", "Back to the city.")}
	w.Close.Key = "Esc"
	index := map[string]int{}
	for id := content.UpgradeID(0); id < content.NumUpgrades; id++ {
		up := content.Upgrades[id]
		cost := up.Cost()
		var needs []content.Need
		key := ""
		for f := content.Family(0); f < content.NumFamilies; f++ {
			if cost[f] > 0 {
				needs = append(needs, content.NeedOf(f))
				key += f.Slug() + "+"
			}
		}
		at, ok := index[key]
		if !ok {
			at = len(w.Chains)
			index[key] = at
			c := Chain{Needs: needs}
			for _, n := range needs {
				c.Held = append(c.Held, s.Materials[content.FamilyOf(n)])
			}
			w.Chains = append(w.Chains, c)
		}
		v := UpgradeView{Name: up.Name, Text: up.Text, Cost: cost, Owned: s.Owned[id], Ward: up.Building}
		if !up.Building {
			v.Make = Offer(s, "Make it", up.Text, sim.BuyUpgrade(id, content.NoDistrict, -1))
			v.Make.Mats = cost
			if v.Owned {
				v.Make.Label = "Made"
			}
		}
		w.Chains[at].Upgrades = append(w.Chains[at].Upgrades, v)
	}
	// Single-material chains first, in the order of the needs.
	for i := 1; i < len(w.Chains); i++ {
		for j := i; j > 0 && less(w.Chains[j], w.Chains[j-1]); j-- {
			w.Chains[j], w.Chains[j-1] = w.Chains[j-1], w.Chains[j]
		}
	}
	return w
}

func less(a, b Chain) bool {
	if len(a.Needs) != len(b.Needs) {
		return len(a.Needs) < len(b.Needs)
	}
	return a.Needs[0] < b.Needs[0]
}
