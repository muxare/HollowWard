package model

import (
	"fmt"
	"strings"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// CitizenCard is a citizen as a card: who they are and what they can do.
type CitizenCard struct {
	ID          int
	Name        string
	Job         content.JobID
	JobName     string
	Home        content.DistrictID
	HP, MaxHP   int
	Attack      int
	Guard       int
	Speed       int
	Ability     string
	AbilityText string
	Traits      []string
	Scars       []string
	Exhausted   bool
	Downed      bool
	Tip         string
}

// NewCitizenCard makes the card for a citizen.
func NewCitizenCard(c *sim.Citizen) CitizenCard {
	st := c.Stats()
	job := content.Jobs[c.Job]
	ab := content.Abilities[job.Ability]
	card := CitizenCard{ID: c.ID, Name: c.Name, Job: c.Job, JobName: job.Name, Home: c.Home, HP: c.HP, MaxHP: st.HP, Attack: st.Attack, Guard: st.Guard, Speed: st.Speed,
		Ability: ab.Name, AbilityText: ab.Text, Exhausted: c.Exhausted, Downed: c.Downed}
	var tip strings.Builder
	fmt.Fprintf(&tip, "%s, %s of the %s\n%s: %s", c.Name, job.Name, c.Home, ab.Name, ab.Text)
	for _, t := range c.Traits {
		card.Traits = append(card.Traits, content.Traits[t].Name)
		fmt.Fprintf(&tip, "\n%s: %s", content.Traits[t].Name, content.Traits[t].Text)
	}
	for _, sc := range c.Scars {
		card.Scars = append(card.Scars, content.Scars[sc].Name)
		fmt.Fprintf(&tip, "\n%s (scar): %s", content.Scars[sc].Name, content.Scars[sc].Text)
	}
	card.Tip = tip.String()
	return card
}

// --- Dusk ---

// DuskDistrict is a district on the dusk map.
type DuskDistrict struct {
	ID         content.DistrictID
	Name       string
	Open       bool // it is a hollow tonight
	JustTurned bool // it turned at this dusk
	Chosen     bool // tonight's party goes here
	Night      int  // the night it turned
	Pick       Action
}

// HollowChoice is an open hollow the party could enter.
type HollowChoice struct {
	District content.DistrictID
	Age      string // "new tonight", "open 2 nights"
	Rooms    int
	Chosen   bool
	Pick     Action
	Lines    []Row // what the Ledger says is in there, each with its cause
}

// PartyCard is a citizen in the party picker.
type PartyCard struct {
	CitizenCard
	Picked   bool
	Tomorrow string // what sending them costs the city tomorrow
	Toggle   Action
}

// Dusk is the dusk screen: what turned, how far the Dreamer rose, and who
// goes in.
type Dusk struct {
	Line      string // what the Dreamer says tonight
	Before    int
	After     int
	Parts     []RisePart
	Quiet     bool
	Turned    content.DistrictID
	Neglect   int
	Chips     []Chip
	Districts [content.NumDistricts]DuskDistrict
	Cracks    int
	Hollows   []HollowChoice
	Cards     []PartyCard
	Slots     []string // the party so far, by name
	Max       int
}

func duskParts(rise []sim.Rise) []RisePart {
	var out []RisePart
	for _, r := range rise {
		switch r.Reason {
		case sim.RiseTurned:
			out = append(out, RisePart{r.Tenths, fmt.Sprintf("the %s turned", r.District)})
		case sim.RiseOpen:
			out = append(out, RisePart{r.Tenths, fmt.Sprintf("the %s %s still turned", r.District, r.District.Verb("is", "are"))})
		default:
			out = append(out, RisePart{r.Tenths, "a quiet night: it stirs anyway"})
		}
	}
	return out
}

// TomorrowText says what a night in the hollow costs the city the next day.
func TomorrowText(s *sim.State, id int) string {
	c := &s.Citizens[id]
	cost := sim.FightCost(*s, id)
	if cost.WorkPct >= 100 {
		return "Works a full day tomorrow."
	}
	head := fmt.Sprintf("Works at %d%% tomorrow: ", cost.WorkPct)
	switch {
	case s.Districts[c.Home].Turned:
		return fmt.Sprintf("Works at %d%% tomorrow; the %s %s turned.", cost.WorkPct, c.Home, c.Home.Verb("is", "are"))
	case cost.Lost.IsZero():
		return head + fmt.Sprintf("the %s %s no less.", c.Home, c.Home.Verb("makes", "make"))
	}
	return head + fmt.Sprintf("the %s %s about %s less.", c.Home, c.Home.Verb("makes", "make"), CostText(cost.Lost))
}

// NewDusk builds the dusk screen.
func NewDusk(g *sim.Game, l *sim.Ledger, ch Choices) Dusk {
	s := &g.State
	d := Dusk{Turned: content.NoDistrict, Quiet: true, Cracks: s.Dreamer / 100, Before: s.Dreamer, After: s.Dreamer, Max: content.T.MaxParty}
	if rep := s.Dusk; rep != nil {
		d.Line, d.Before, d.After, d.Parts = rep.Line, rep.Before, rep.After, duskParts(rep.Rise)
		d.Turned, d.Quiet, d.Neglect = rep.Turned, !rep.Turned.Valid(), rep.Neglect
		for _, c := range rep.Causes {
			d.Chips = append(d.Chips, NewChip(c.Cause))
		}
	}
	for id := content.DistrictID(0); id < content.NumDistricts; id++ {
		v := DuskDistrict{ID: id, Name: content.Districts[id].Name, JustTurned: d.Turned == id}
		if h := s.Hollows[id]; h != nil {
			v.Open, v.Night, v.Chosen = true, h.Night, ch.Target == id
			v.Pick = Choice("hollow:"+id.Slug(), "Choose", "Choose this hollow for tonight's party.")
			if v.Chosen {
				v.Pick.Label, v.Pick.On = "Chosen", true
			}
			age := "new tonight"
			if n := s.Day - h.Night; n == 1 {
				age = "open 1 night"
			} else if n > 1 {
				age = fmt.Sprintf("open %d nights", n)
			}
			d.Hollows = append(d.Hollows, HollowChoice{District: id, Age: age, Rooms: len(h.Rooms), Chosen: v.Chosen, Pick: v.Pick, Lines: previewRows(sim.Preview(l, h))})
		}
		d.Districts[id] = v
	}
	picked := map[int]bool{}
	for _, id := range ch.Party {
		picked[id] = true
		d.Slots = append(d.Slots, s.Citizens[id].Name)
	}
	for i := range s.Citizens {
		c := &s.Citizens[i]
		if !c.Alive {
			continue // the dead are absent
		}
		card := PartyCard{CitizenCard: NewCitizenCard(c), Picked: picked[c.ID], Tomorrow: TomorrowText(s, c.ID)}
		card.Toggle = Choice(fmt.Sprintf("pick:%d", c.ID), c.Name, card.Tip)
		card.Toggle.On = card.Picked
		switch {
		case len(d.Hollows) == 0:
			card.Toggle.Enabled, card.Toggle.Reason = false, "No hollow is open tonight."
		case !card.Picked && len(ch.Party) >= d.Max:
			card.Toggle.Enabled, card.Toggle.Reason = false, fmt.Sprintf("A party is 1 to %d citizens.", d.Max)
		}
		d.Cards = append(d.Cards, card)
	}
	return d
}

// NewDuskInspector is the inspector at dusk: why it turned, why the Dreamer
// rose, and what the Ledger says of the chosen hollow.
func NewDuskInspector(d Dusk) Inspector {
	in := Inspector{Icon: "dreamer", Title: "Tonight", Sub: fmt.Sprintf("The Dreamer: %s to %s", Tenths(d.Before), Tenths(d.After))}
	if d.Quiet {
		in.Sections = append(in.Sections, Section{Title: "A quiet night", Rows: []Row{plain(fmt.Sprintf("No district's Neglect reached %d. Nothing turns.", content.T.TurnThreshold))}})
	} else {
		sec := Section{Title: fmt.Sprintf("The %s %s turned", d.Turned, d.Turned.Verb("has", "have")), Note: fmt.Sprintf("Neglect %d, the most neglected", d.Neglect)}
		for i := range d.Chips {
			sec.Rows = append(sec.Rows, Row{Need: content.NoNeed, Chip: &d.Chips[i]})
		}
		in.Sections = append(in.Sections, sec)
	}
	rise := Section{Title: "The Dreamer rises"}
	for _, p := range d.Parts {
		rise.Rows = append(rise.Rows, Row{Need: content.NoNeed, Text: Capital(p.Text), Value: "+" + Tenths(p.Tenths)})
	}
	in.Sections = append(in.Sections, rise)
	if len(d.Hollows) == 0 {
		in.Sections = append(in.Sections, Section{Title: "Open hollows", Rows: []Row{plain("None. Everyone sleeps.")}})
		return in
	}
	open := Section{Title: "Open hollows", Note: "one party may go in tonight"}
	for _, h := range d.Hollows {
		open.Rows = append(open.Rows, Row{Need: content.NoNeed, Icon: DistrictIcon(h.District), Text: "The " + h.District.String(), Value: fmt.Sprintf("%d rooms", h.Rooms), Note: h.Age, Actions: []Action{h.Pick}, Focus: h.Chosen})
	}
	in.Sections = append(in.Sections, open)
	for _, h := range d.Hollows {
		if h.Chosen {
			in.Sections = append(in.Sections, Section{Title: "The " + h.District.String() + ": the Ledger says", Rows: h.Lines})
		}
	}
	in.Sections = append(in.Sections, Section{Title: "Left alone", Rows: []Row{plain(fmt.Sprintf("Each open hollow adds %s to the Dreamer at every dusk until its heart is cleared.", Tenths(content.T.DreamerPerOpenHollow)))}})
	return in
}

// NewDuskBar is the action bar at dusk: send the party, or send nobody.
func NewDuskBar(g *sim.Game, ch Choices, d Dusk) ActionBar {
	s := &g.State
	var bar ActionBar
	if len(d.Hollows) == 0 {
		bar.Primary = Offer(s, "Let the night pass", "Nothing is open. Everyone sleeps.", sim.StayHome())
		bar.Primary.Key = "Space"
		return bar
	}
	cost := fmt.Sprintf("+%s Dreamer at every dusk until cleared, for each of %s.", Tenths(content.T.DreamerPerOpenHollow), count(len(d.Hollows), "open hollow", "open hollows"))
	if ch.AskStay {
		bar.Note, bar.Forecast, bar.Warn = "Send nobody?", cost, true
		yes := Offer(s, "Yes: nobody goes", cost, sim.StayHome())
		bar.Second = []Action{Choice("back", "Back", "Keep choosing."), yes}
		return bar
	}
	stay := Choice("ask:stay-home", "Send nobody", "Nobody goes into a hollow tonight. "+cost)
	bar.Actions = []Action{stay}
	target := ch.Target
	if !target.Valid() {
		target = d.Hollows[0].District
	}
	bar.Primary = Offer(s, "Send the party into the "+target.String(), "They work at half strength tomorrow; the Downed may die.", sim.SendParty(target, ch.Party...))
	bar.Primary.Key = "Space"
	switch len(ch.Party) {
	case 0:
		bar.Forecast = "Pick 1 to 4 citizens: click their cards."
	default:
		bar.Forecast = fmt.Sprintf("%s: %s.", count(len(ch.Party), "citizen goes", "citizens go"), strings.Join(d.Slots, ", "))
	}
	return bar
}

// --- The hollow map ---

// RoomView is one room of a hollow on the map.
type RoomView struct {
	ID        int
	Kind      sim.RoomKind
	Name      string
	Depth     int
	Row, Rows int // its place among the rooms of its depth
	Chip      Chip
	Visited   bool
	Cleared   bool
	Here      bool
	Reachable bool
	Exits     []int
	Press     Action // go there if it is reachable, otherwise look at it
	Tip       string
}

// MemberView is a citizen in the party, with what the night has done to them.
type MemberView struct {
	CitizenCard
	Acting bool
	Status []string
	Target Action // for an ability used on an ally
	Aim    string // what the armed ability would do to them
	Aimed  bool   // the keyboard's target
}

// HollowMap is the node map of a hollow: shallow rooms on the left, the
// heart on the right.
type HollowMap struct {
	District content.DistrictID
	Rooms    []RoomView
	MaxDepth int
	Here     int
	Party    []MemberView
}

// KindWord names a room kind for a player.
func KindWord(k sim.RoomKind) string {
	switch k {
	case sim.RoomEntry:
		return "the way in"
	case sim.RoomHazard:
		return "hazard"
	case sim.RoomHaven:
		return "safe room"
	case sim.RoomHeart:
		return "the heart"
	}
	return "fight"
}

func memberStatus(m *sim.Member) []string {
	var parts []string
	if m.Defending {
		parts = append(parts, "braced")
	}
	if m.Holding >= 0 {
		parts = append(parts, "holding")
	}
	if m.Burning > 0 {
		parts = append(parts, fmt.Sprintf("burning %d", m.Burning))
	}
	if m.Delayed {
		parts = append(parts, "shoved back")
	}
	if m.AttackMod != 0 {
		parts = append(parts, fmt.Sprintf("Attack %+d", m.AttackMod))
	}
	if m.GuardMod != 0 {
		parts = append(parts, fmt.Sprintf("Guard %+d", m.GuardMod))
	}
	if m.Cooldown > 0 {
		parts = append(parts, "ability resting")
	}
	return parts
}

func partyViews(s *sim.State) []MemberView {
	var out []MemberView
	acting := s.Acting()
	for slot := range s.Expedition.Party {
		m := &s.Expedition.Party[slot]
		v := MemberView{CitizenCard: NewCitizenCard(&s.Citizens[m.Citizen]), Acting: slot == acting, Status: memberStatus(m)}
		if v.Downed {
			v.Status = []string{"Downed: may not wake"}
		}
		out = append(out, v)
	}
	return out
}

func roomTip(r *sim.Room) string {
	tip := fmt.Sprintf("%s (%s)\nWhy: %s.", r.Name, KindWord(r.Kind), r.Cause.Describe())
	switch r.Kind {
	case sim.RoomHazard:
		tip += fmt.Sprintf("\nEveryone who enters loses %d HP.", r.Hazard)
	case sim.RoomHaven:
		tip += "\nRest and healing, no enemies."
	case sim.RoomHeart:
		tip += "\nClear it and the district is a district again."
	}
	if r.Visited {
		for _, g := range r.Groups() {
			tip += "\n" + g.String()
		}
	}
	if r.Cleared {
		tip += "\nCleared."
	}
	return tip
}

// NewHollowMap builds the node map for the party's hollow.
func NewHollowMap(g *sim.Game) HollowMap {
	s := &g.State
	exp := s.Expedition
	h := s.Hollows[exp.District]
	m := HollowMap{District: exp.District, Here: exp.Room, Party: partyViews(s)}
	perDepth := map[int]int{}
	for i := range h.Rooms {
		perDepth[h.Rooms[i].Depth]++
		m.MaxDepth = max(m.MaxDepth, h.Rooms[i].Depth)
	}
	seen := map[int]int{}
	reach := map[int]bool{}
	for _, x := range h.Rooms[exp.Room].Exits {
		reach[x] = true
	}
	for i := range h.Rooms {
		r := &h.Rooms[i]
		v := RoomView{ID: r.ID, Kind: r.Kind, Name: r.Name, Depth: r.Depth, Row: seen[r.Depth], Rows: perDepth[r.Depth], Chip: NewChip(r.Cause),
			Visited: r.Visited, Cleared: r.Cleared, Here: i == exp.Room, Reachable: reach[i], Exits: append([]int(nil), r.Exits...), Tip: roomTip(r)}
		seen[r.Depth]++
		if v.Reachable {
			v.Press = Offer(s, r.Name, "Go deeper: "+r.Name+".", sim.Advance(i))
		} else {
			v.Press = Choice(fmt.Sprintf("inspect:room:%d", i), r.Name, "Look at "+r.Name+".")
		}
		m.Rooms = append(m.Rooms, v)
	}
	return m
}

func eventLines(events []sim.Event, kinds ...sim.EventKind) []string {
	var out []string
	for _, e := range events {
		for _, k := range kinds {
			if e.Kind == k {
				if line := strings.TrimSpace(e.Text()); line != "" {
					out = append(out, line)
				}
			}
		}
	}
	return out
}

// NewMapInspector is the inspector on the hollow map: the room the party is
// in, or the room the player clicked.
func NewMapInspector(g *sim.Game, ch Choices, recent []sim.Event) Inspector {
	s := &g.State
	exp := s.Expedition
	h := s.Hollows[exp.District]
	at := exp.Room
	if ch.Subject.Kind == "room" && ch.Subject.Index >= 0 && ch.Subject.Index < len(h.Rooms) {
		at = ch.Subject.Index
	}
	r := &h.Rooms[at]
	in := Inspector{Icon: "room-" + string(r.Kind), Title: r.Name, Sub: Capital(KindWord(r.Kind))}
	if at != exp.Room {
		in.Sub += ", not where the party is"
	}
	in.Sections = append(in.Sections, Section{Title: "Why this room exists", Rows: []Row{chipRow("", r.Cause, false)}})
	what := Section{Title: "What happened here"}
	switch {
	case !r.Visited:
		what.Rows = append(what.Rows, plain("Not entered yet."))
		switch r.Kind {
		case sim.RoomHazard:
			what.Rows = append(what.Rows, plain(fmt.Sprintf("A hazard: everyone who enters loses %d HP.", r.Hazard)))
		case sim.RoomHaven:
			what.Rows = append(what.Rows, plain("A safe room: rest and healing, no enemies."))
		case sim.RoomHeart:
			what.Rows = append(what.Rows, plain("The heart: clear it and the district is a district again."))
		}
	case at == exp.Room:
		for _, line := range eventLines(recent, sim.EvHazard, sim.EvHaven, sim.EvFragment, sim.EvLoot, sim.EvRoomCleared, sim.EvDowned) {
			what.Rows = append(what.Rows, plain(line))
		}
	}
	for _, grp := range r.Groups() {
		state := "here"
		if r.Cleared {
			state = "dead here"
		}
		what.Rows = append(what.Rows, chipRow(fmt.Sprintf("%s, %s", strings.SplitN(grp.String(), ":", 2)[0], state), grp.Cause, false))
	}
	if len(what.Rows) == 0 {
		what.Rows = append(what.Rows, plain("Nothing waits here."))
	}
	in.Sections = append(in.Sections, what)
	loot := Section{Title: "Taken tonight"}
	for f := content.Family(0); f < content.NumFamilies; f++ {
		if exp.Loot[f] > 0 {
			loot.Rows = append(loot.Rows, Row{Icon: MaterialIcon(f), Need: content.NeedOf(f), Text: f.Material(), Value: fmt.Sprintf("×%d", exp.Loot[f])})
		}
	}
	if len(loot.Rows) == 0 {
		loot.Rows = append(loot.Rows, plain("Nothing yet."))
	}
	in.Sections = append(in.Sections, loot)
	if at == exp.Room && len(r.Exits) > 0 {
		next := Section{Title: "Deeper"}
		for _, x := range r.Exits {
			nx := &h.Rooms[x]
			row := chipRow(nx.Name+": "+KindWord(nx.Kind), nx.Cause, false)
			row.Icon = "room-" + string(nx.Kind)
			if nx.Kind == sim.RoomHazard && !nx.Cleared {
				row.Note = fmt.Sprintf("-%d HP each", nx.Hazard)
			}
			if nx.Cleared {
				row.Note = "cleared"
			}
			next.Rows = append(next.Rows, row)
		}
		in.Sections = append(in.Sections, next)
	}
	return in
}

// NewMapBar is the action bar on the hollow map: go deeper, or go home.
func NewMapBar(g *sim.Game) ActionBar {
	s := &g.State
	exp := s.Expedition
	h := s.Hollows[exp.District]
	d := exp.District
	home := Offer(s, "Go home", "The party leaves. Cleared rooms stay cleared.", sim.GoHome())
	bar := ActionBar{Actions: []Action{home}, Warn: true,
		Forecast: fmt.Sprintf("Go home and the %s %s turned: %s nothing, +%s Dreamer each dusk.", d, d.Verb("stays", "stay"), d.Verb("it makes", "they make"), Tenths(content.T.DreamerPerOpenHollow))}
	exits := h.Rooms[exp.Room].Exits
	if len(exits) == 1 {
		bar.Primary = Offer(s, "Deeper: "+h.Rooms[exits[0]].Name, "", sim.Advance(exits[0]))
		bar.Primary.Key = "Space"
	} else if len(exits) > 1 {
		bar.Note = "Click a lit room to go deeper"
	}
	return bar
}

// --- Combat ---

// The four classes of intent. They group the sim's moves for the eye; the
// label beside the icon is the move's own name.
const (
	IntentStrike  = "strike"
	IntentGuard   = "guard"
	IntentBuff    = "buff"
	IntentSpecial = "special"
)

// IntentClass is the class of a move.
func IntentClass(m content.MoveID) string {
	switch m {
	case content.MoveStrike, content.MoveLunge, content.MoveMaul, content.MoveGorge, content.MoveEngulf:
		return IntentStrike
	case content.MoveGather:
		return IntentGuard
	case content.MoveRally, content.MoveDevour:
		return IntentBuff
	case content.MoveGnaw, content.MoveShove, content.MoveBrand, content.MoveSurge, content.MoveSpore, content.MoveWither,
		content.MoveBreakRanks, content.MoveCollapse, content.MoveSpores:
		return IntentSpecial
	}
	return ""
}

// IntentView is one thing an enemy has announced.
type IntentView struct {
	When   string // "Next" or "Then"
	Class  string
	Label  string // the move's name
	Target string // a citizen's name, "everyone", or ""
	Text   string // the full sentence
}

// EnemyView is one enemy in a fight.
type EnemyView struct {
	Index   int
	Name    string
	Boss    bool
	Tier    int // 1 lesser, 2 common, 3 greater; a boss is 4
	Family  content.Family
	HP      int
	MaxHP   int
	Attack  int
	Guard   int
	Speed   int
	Dead    bool
	Status  []string
	Chip    Chip
	Intents []IntentView
	Text    string
	Aimed   bool   // the keyboard's target: Space acts on it
	Press   Action // the armed action on this enemy, or a look at it
	Aim     string // what the armed action would do: "Strike: 4 damage"
}

// SlotView is one place in this round's order.
type SlotView struct {
	Name  string
	Enemy bool
	Done  bool
	Now   bool
	Out   bool
}

// Combat is the fight screen.
type Combat struct {
	Room    string
	Hollow  content.DistrictID
	Round   int
	Cap     int
	Order   []SlotView
	Enemies []EnemyView
	Party   []MemberView
	Acting  string
	Actions []Action
	Armed   sim.ActionKind
	Prompt  string
	Log     []string
	AimID   string // the action Space sends: the armed action on the aimed target
}

func moveSentence(s *sim.State, in sim.Intent) string {
	t := content.Moves[in.Move].Text
	if strings.Contains(t, "%s") {
		return fmt.Sprintf(t, nameOf(s, in.Target))
	}
	return t
}

func nameOf(s *sim.State, id int) string {
	if id < 0 || id >= len(s.Citizens) {
		return "nobody"
	}
	return s.Citizens[id].Name
}

func intentView(s *sim.State, when string, in sim.Intent) IntentView {
	v := IntentView{When: when, Class: IntentClass(in.Move), Label: content.Moves[in.Move].Name, Text: "It " + moveSentence(s, in) + "."}
	switch {
	case strings.Contains(content.Moves[in.Move].Text, "%s"):
		v.Target = nameOf(s, in.Target)
	case strings.Contains(content.Moves[in.Move].Text, "everyone"):
		v.Target = "everyone"
	}
	return v
}

func aimText(s *sim.State, name string, action sim.ActionKind, target int, ab content.AbilityID) string {
	p, err := sim.PreviewAct(*s, action, target)
	if err != nil {
		return ""
	}
	out := name + ": "
	switch {
	case len(p.Blows) > 0:
		total := 0
		falls := false
		for _, b := range p.Blows {
			total += b.Damage
			falls = falls || (b.Enemy == target && b.Falls)
		}
		if len(p.Blows) > 1 {
			out += fmt.Sprintf("%d damage in all", total)
		} else {
			out += fmt.Sprintf("%d damage", total)
		}
		if falls {
			out += ", it falls"
		}
	case p.Healed > 0:
		out += fmt.Sprintf("heals %d", p.Healed)
	default:
		out += "no damage"
	}
	if action == sim.ActAbility {
		switch ab {
		case content.Hammer:
			out += ", stuns it"
		case content.Hook:
			out += ", it acts last next round"
		case content.Haggle:
			out = name + ": its Attack falls"
		case content.Hold:
			out = name + ": blows meant for them land on you"
		}
	}
	return out + "."
}

// NewCombat builds the fight screen.
func NewCombat(g *sim.Game, ch Choices, recent []sim.Event) Combat {
	s := &g.State
	exp := s.Expedition
	h := s.Hollows[exp.District]
	r := &h.Rooms[exp.Room]
	c := Combat{Room: r.Name, Hollow: exp.District, Round: exp.Fight.Round, Cap: content.T.RoundCap, Party: partyViews(s), Armed: ch.Act}
	acting := s.Acting()
	var me *sim.Citizen
	var ability content.AbilityDef
	onAlly, onAll := false, false
	if acting >= 0 {
		me = &s.Citizens[exp.Party[acting].Citizen]
		ability = content.Abilities[content.Jobs[me.Job].Ability]
		onAlly = ability.ID == content.Hold || ability.ID == content.Mend
		onAll = ability.ID == content.Heave
		c.Acting = me.Name
	}

	for _, t := range s.Initiative() {
		v := SlotView{Enemy: t.Enemy, Done: t.Done, Now: t.Now, Out: t.Out}
		if t.Enemy {
			v.Name = r.Enemies[t.Index].Name
		} else {
			v.Name = s.Citizens[exp.Party[t.Index].Citizen].Name
		}
		c.Order = append(c.Order, v)
	}

	firstFoe := -1
	for i := range r.Enemies {
		e := &r.Enemies[i]
		v := EnemyView{Index: i, Name: e.Name, Boss: e.Boss, Tier: 4, HP: e.HP, MaxHP: e.MaxHP, Attack: max(e.Attack+e.AttackMod, 1), Guard: e.Guard, Speed: e.Speed, Dead: e.HP <= 0, Chip: NewChip(e.Cause)}
		if !e.Boss {
			def := content.Enemies[e.Kind]
			v.Tier, v.Family, v.Text = def.Tier, def.Family, def.Text
		} else {
			v.Family, v.Text = content.FamilyOf(h.Grievance), content.Twists[h.Grievance].Text
		}
		if !v.Dead {
			if firstFoe < 0 {
				firstFoe = i
			}
			switch {
			case e.Stunned:
				v.Status = append(v.Status, "stunned: loses its next action")
				v.Intents = []IntentView{{When: "Next", Class: IntentGuard, Label: "Stunned", Text: "It loses its next action."}, intentView(s, "Then", e.Upcoming())}
			case e.Acted:
				v.Intents = []IntentView{{When: "Now", Class: IntentGuard, Label: "Has acted", Text: "It has acted this round."}, intentView(s, "Next", e.Next)}
			default:
				v.Intents = []IntentView{intentView(s, "Next", e.Intent), intentView(s, "Then", e.Next)}
			}
			if e.Hooked {
				v.Status = append(v.Status, "hooked: acts last next round")
			}
			if e.AttackMod != 0 {
				v.Status = append(v.Status, fmt.Sprintf("Attack %+d", e.AttackMod))
			}
			v.Press = Choice(fmt.Sprintf("inspect:enemy:%d", i), e.Name, "Look at "+e.Name+".")
			if me != nil {
				switch {
				case ch.Act == sim.ActAttack:
					v.Press = Offer(s, e.Name, "Strike "+e.Name+".", sim.Act(sim.ActAttack, i))
					v.Aim = aimText(s, "Strike", sim.ActAttack, i, ability.ID)
				case ch.Act == sim.ActAbility && !onAlly && !onAll:
					v.Press = Offer(s, e.Name, ability.Name+": "+e.Name+".", sim.Act(sim.ActAbility, i))
					v.Aim = aimText(s, ability.Name, sim.ActAbility, i, ability.ID)
				}
			}
		}
		c.Enemies = append(c.Enemies, v)
	}

	if me != nil {
		strike := Choice("arm:attack", "Strike", "A plain blow: Attack minus its Guard. Then click an enemy.")
		strike.Key, strike.On = "1", ch.Act == sim.ActAttack
		c.Actions = append(c.Actions, strike)
		switch {
		case onAll:
			a := Offer(s, ability.Name, ability.Text, sim.Act(sim.ActAbility, -1))
			a.Key = "2"
			c.Actions = append(c.Actions, a)
		default:
			// Is the ability ready? Ask the rules, with any target they would accept.
			probe := firstFoe
			if onAlly {
				probe = -1
				for _, m := range exp.Party {
					if cz := &s.Citizens[m.Citizen]; !cz.Downed && (ability.ID == content.Mend || cz.ID != me.ID) {
						probe = cz.ID
						break
					}
				}
			}
			ask := Offer(s, ability.Name, ability.Text, sim.Act(sim.ActAbility, probe))
			arm := Choice("arm:ability", ability.Name, ability.Text+" Then click a target.")
			arm.Key, arm.On = "2", ch.Act == sim.ActAbility
			if !ask.Enabled {
				arm.Enabled, arm.Reason, arm.On = false, ask.Reason, false
			}
			c.Actions = append(c.Actions, arm)
		}
		brace := Offer(s, "Brace", fmt.Sprintf("Take %d less from every blow until your next turn.", content.T.DefendGuard), sim.Act(sim.ActDefend, -1))
		brace.Key = "3"
		c.Actions = append(c.Actions, brace)
		if ch.Act == sim.ActAbility && onAlly {
			for i := range c.Party {
				m := &c.Party[i]
				if m.Downed {
					continue
				}
				m.Target = Offer(s, m.Name, ability.Name+": "+m.Name+".", sim.Act(sim.ActAbility, m.ID))
				if m.Target.Enabled {
					m.Aim = aimText(s, ability.Name, sim.ActAbility, m.ID, ability.ID)
				}
			}
		}
		switch {
		case ch.Act == sim.ActAttack:
			c.Prompt = "Strike: click an enemy."
		case ch.Act == sim.ActAbility && onAlly:
			c.Prompt = ability.Name + ": click an ally."
		case ch.Act == sim.ActAbility:
			c.Prompt = ability.Name + ": click an enemy."
		default:
			c.Prompt = me.Name + "'s turn: pick an action."
		}
	}
	// The keyboard's target: the arrow keys move it among what can be targeted.
	var targets []*Action
	for i := range c.Enemies {
		if e := &c.Enemies[i]; !e.Dead && strings.HasPrefix(e.Press.ID, "act:") && e.Press.Enabled {
			targets = append(targets, &e.Press)
		}
	}
	for i := range c.Party {
		if m := &c.Party[i]; m.Target.ID != "" && m.Target.Enabled {
			targets = append(targets, &m.Target)
		}
	}
	if len(targets) > 0 {
		at := ((ch.Aim % len(targets)) + len(targets)) % len(targets)
		c.AimID = targets[at].ID
		for i := range c.Enemies {
			c.Enemies[i].Aimed = c.Enemies[i].Press.ID == c.AimID
		}
		for i := range c.Party {
			c.Party[i].Aimed = c.Party[i].Target.ID == c.AimID
		}
	}
	c.Log = eventLines(recent, sim.EvRound, sim.EvCitizenActed, sim.EvEnemyActed, sim.EvEnemyFell, sim.EvDowned, sim.EvMet)
	return c
}

// NewCombatInspector is the inspector in a fight: the enemy the player is
// looking at, and the log.
func NewCombatInspector(c Combat, ch Choices) Inspector {
	in := Inspector{Icon: "room-fight", Title: c.Room, Sub: fmt.Sprintf("Round %d of %d, in the hollow of the %s", c.Round, c.Cap, c.Hollow)}
	at := -1
	if ch.Subject.Kind == "enemy" {
		at = ch.Subject.Index
	}
	for i := range c.Enemies {
		e := &c.Enemies[i]
		if e.Dead || (at >= 0 && at != e.Index) {
			continue
		}
		sec := Section{Title: e.Name, Rows: []Row{
			plain(e.Text),
			{Need: content.NoNeed, Text: "HP", Bar: &Bar{Value: e.HP, Top: e.MaxHP, Level: Danger, Need: content.NoNeed}, Value: fmt.Sprintf("%d/%d", e.HP, e.MaxHP)},
			{Need: content.NoNeed, Text: "Attack, Guard, Speed", Value: fmt.Sprintf("%d, %d, %d", e.Attack, e.Guard, e.Speed)},
			{Need: content.NoNeed, Text: "Why it exists", Chip: &e.Chip},
		}}
		for _, it := range e.Intents {
			sec.Rows = append(sec.Rows, Row{Need: content.NoNeed, Icon: "intent-" + it.Class, Text: it.When + ": " + it.Text})
		}
		for _, st := range e.Status {
			sec.Rows = append(sec.Rows, Row{Need: content.NoNeed, Text: Capital(st), Graded: true, Level: Good})
		}
		in.Sections = append(in.Sections, sec)
		break
	}
	log := Section{Title: "What just happened"}
	for _, line := range c.Log {
		log.Rows = append(log.Rows, plain(line))
	}
	if len(log.Rows) == 0 {
		log.Rows = append(log.Rows, plain("The fight begins."))
	}
	in.Sections = append(in.Sections, log)
	return in
}

// NewCombatBar is the action bar in a fight: the acting citizen's actions.
func NewCombatBar(c Combat) ActionBar {
	return ActionBar{Note: c.Prompt, Actions: c.Actions}
}
