package model

import (
	"fmt"
	"strings"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// --- The dawn report ---

// PathStep is one room the party entered, in order.
type PathStep struct {
	Name   string
	Kind   sim.RoomKind
	Chip   Chip
	Result string // "-4 HP each", "won", "rested", "cleared"
}

// CostLine is one citizen the night cost something.
type CostLine struct {
	Name   string
	Icon   string
	What   string // "died", "scarred", "exhausted"
	Detail string // what that costs the city
	Level  Level
}

// LootLine is something the party brought home.
type LootLine struct {
	Icon string
	Need content.Need // colours a material; NoNeed for coin and notes
	Text string
}

// LedgerLine is something the Ledger learned last night.
type LedgerLine struct {
	Text string
	Chip Chip
}

// Report is the dawn report: what happened last night, and why. It is built
// from the kinds of the night's events, never from their text.
type Report struct {
	Night       int
	Quiet       bool
	Turned      content.DistrictID
	Neglect     int
	Chips       []Chip
	StillOpen   []string // districts turned on earlier nights and still open at dusk
	Stayed      bool     // nobody went in
	Went        content.DistrictID
	Party       []string
	Path        []PathStep
	Outcome     string
	Loot        []LootLine
	Costs       []CostLine
	Before      int
	After       int
	Parts       []RisePart
	Line        string
	OpenNow     int // hollows open this morning
	LedgerNew   []LedgerLine
	LedgerKnown int
	LedgerTotal int
	Ended       string // the tenure's outcome, if the night ended it
}

func ledgerName(e sim.LedgerEntry) string {
	switch e.Kind {
	case sim.LedgerEnemy:
		for _, def := range content.Enemies {
			if def.Slug == e.ID {
				return def.Name
			}
		}
	case sim.LedgerHazard:
		if e.District.Valid() {
			for _, b := range content.Districts[e.District].Buildings {
				if e.District.Slug()+"/"+b.Slug == e.ID {
					return b.Hazard + " (hazard)"
				}
			}
		}
	case sim.LedgerBoss:
		if e.District.Valid() {
			for n := content.Need(0); n < content.NumNeeds; n++ {
				if content.BossSlug(e.District, n) == e.ID {
					return content.BossName(e.District, n) + " of the " + e.District.String()
				}
			}
		}
	}
	return e.ID
}

// LedgerTotal is how many things the Ledger can record: every enemy, every
// hazard and every boss variant.
func LedgerTotal() int {
	n := int(content.NumEnemies)
	for _, d := range content.Districts {
		n += len(d.Buildings) + int(content.NumNeeds)
	}
	return n
}

// NewReport builds the dawn report from the night's events. newFrom is how
// many entries the Ledger held when dusk fell.
func NewReport(g *sim.Game, l *sim.Ledger, events []sim.Event, newFrom int) Report {
	s := &g.State
	t := content.T
	r := Report{Quiet: true, Turned: content.NoDistrict, Went: content.NoDistrict, Stayed: true, LedgerKnown: len(l.Entries), LedgerTotal: LedgerTotal()}
	open := map[content.DistrictID]bool{}
	for d, h := range s.Hollows {
		if h != nil {
			open[content.DistrictID(d)] = true
			r.OpenNow++
		}
	}
	total := 0
	var step *PathStep
	scarred := map[int]bool{}
	for _, e := range events {
		switch e.Kind {
		case sim.EvDayEnded:
			r.Night = e.Day
		case sim.EvTurned:
			r.Quiet, r.Turned, r.Neglect = false, e.District, e.N
			for _, c := range e.Causes {
				r.Chips = append(r.Chips, NewChip(c))
			}
		case sim.EvDreamerRose:
			total, r.After, r.Before = e.N, e.V, e.V-e.N
		case sim.EvDreamLine:
			r.Line = e.ID
		case sim.EvPartySent:
			r.Stayed, r.Went = false, e.District
		case sim.EvJoined:
			r.Party = append(r.Party, e.Who)
		case sim.EvRoomEntered:
			r.Path = append(r.Path, PathStep{Name: e.ID, Kind: sim.RoomFight})
			step = &r.Path[len(r.Path)-1]
			if len(r.Path) == 1 {
				step.Kind = sim.RoomEntry
			}
			if len(e.Causes) > 0 {
				step.Chip = NewChip(e.Causes[0])
			}
		case sim.EvHazard:
			if step != nil {
				step.Kind, step.Result = sim.RoomHazard, fmt.Sprintf("-%d HP each", e.N)
			}
		case sim.EvHaven:
			if step != nil {
				step.Kind, step.Result = sim.RoomHaven, fmt.Sprintf("rested, +%d HP", e.N)
			}
		case sim.EvMet:
			if step != nil && e.V == 1 {
				step.Kind = sim.RoomHeart
			}
		case sim.EvRoomCleared:
			if step != nil {
				step.Result = "won"
			}
		case sim.EvLoot:
			line := LootLine{Icon: "coin", Need: content.NoNeed, Text: fmt.Sprintf("%s ×%d", e.ID, e.N)}
			for f := content.Family(0); f < content.NumFamilies; f++ {
				if f.Material() == e.ID {
					line.Icon, line.Need = MaterialIcon(f), content.NeedOf(f)
				}
			}
			merged := false
			for i := range r.Loot {
				if r.Loot[i].Icon == line.Icon && strings.HasPrefix(r.Loot[i].Text, e.ID+" ×") {
					var n int
					if _, err := fmt.Sscanf(strings.TrimPrefix(r.Loot[i].Text, e.ID+" ×"), "%d", &n); err == nil {
						r.Loot[i].Text = fmt.Sprintf("%s ×%d", e.ID, n+e.N)
						merged = true
					}
				}
			}
			if !merged {
				r.Loot = append(r.Loot, line)
			}
		case sim.EvFragment:
			r.Loot = append(r.Loot, LootLine{Icon: "ledger", Need: content.NoNeed, Text: fmt.Sprintf("A page of the old warden's notes, in %s", e.ID)})
		case sim.EvHeartCleared:
			r.Outcome = fmt.Sprintf("They cleared the heart. The %s %s a district again.", e.District, e.District.Verb("is", "are"))
		case sim.EvWentHome:
			r.Outcome = fmt.Sprintf("They went home. The %s %s turned.", e.District, e.District.Verb("stays", "stay"))
		case sim.EvWiped:
			r.Outcome = fmt.Sprintf("The whole party went down. The %s %s turned.", e.District, e.District.Verb("stays", "stay"))
		case sim.EvDrivenOut:
			r.Outcome = fmt.Sprintf("The fight ran too long and the hollow drove them out. The %s %s turned.", e.District, e.District.Verb("stays", "stay"))
		case sim.EvDied:
			c := &s.Citizens[e.Citizen]
			r.Costs = append(r.Costs, CostLine{Name: e.Who, Icon: "dead", What: "died", Level: Danger,
				Detail: fmt.Sprintf("The %s %s a %s, for good.", c.Home, c.Home.Verb("loses", "lose"), strings.ToLower(content.Jobs[c.Job].Name))})
		case sim.EvScarred:
			scarred[e.Citizen] = true
			detail := "A permanent mark."
			for _, sc := range content.Scars {
				if sc.Slug == e.ID {
					detail = sc.Name + ": " + sc.Text + " For good."
				}
			}
			r.Costs = append(r.Costs, CostLine{Name: e.Who, Icon: "scar", What: "scarred", Level: Danger, Detail: detail})
		case sim.EvExhausted:
			r.Costs = append(r.Costs, CostLine{Name: e.Who, Icon: "exhausted", What: "exhausted", Level: Warn, Detail: TomorrowTextToday(s, e.Citizen)})
		case sim.EvTenureEnded:
			r.Ended = e.ID
		}
	}
	// The rise in parts: the sim logs the total; its own rule gives the turning's share.
	if !r.Quiet {
		share := sim.TurnRise(r.Neglect)
		r.Parts = append(r.Parts, RisePart{share, fmt.Sprintf("the %s turned", r.Turned)})
		total -= share
	} else {
		r.Parts = append(r.Parts, RisePart{t.DreamerQuiet, "a quiet night: it stirs anyway"})
		total -= t.DreamerQuiet
	}
	if total > 0 {
		r.Parts = append(r.Parts, RisePart{total, "districts still turned from earlier nights"})
	}
	for d := range open {
		if d != r.Turned {
			r.StillOpen = append(r.StillOpen, d.String())
		}
	}
	if newFrom < 0 || newFrom > len(l.Entries) {
		newFrom = len(l.Entries)
	}
	for _, e := range l.Entries[newFrom:] {
		r.LedgerNew = append(r.LedgerNew, LedgerLine{Text: ledgerName(e), Chip: NewChip(e.Cause)})
	}
	return r
}

// TomorrowTextToday is FightCost's answer the morning after: what the
// citizen's exhaustion costs today.
func TomorrowTextToday(s *sim.State, id int) string {
	text := TomorrowText(s, id)
	text = strings.Replace(text, " tomorrow", " today", 1)
	return text
}

// NewReportBar is the report's action bar.
func NewReportBar() ActionBar {
	p := Choice("close-report", "Morning", "Back to the city.")
	p.Key = "Space"
	return ActionBar{Primary: p, Forecast: "What changed overnight glows on the map for a moment."}
}

// NewReportInspector explains the report's chips: where each cause led.
func NewReportInspector(r Report, s *sim.State) Inspector {
	in := Inspector{Icon: "ledger", Title: fmt.Sprintf("Night %d", r.Night), Sub: "What happened, and why"}
	why := Section{Title: "How to read this"}
	why.Rows = append(why.Rows,
		plain("Every chip is a piece of the city as it stood when the district turned."),
		plain("Click a chip to see that piece on the map."))
	in.Sections = append(in.Sections, why)
	if !r.Quiet {
		sec := Section{Title: "Why the " + r.Turned.String() + " turned", Note: fmt.Sprintf("Neglect %d", r.Neglect)}
		for i := range r.Chips {
			sec.Rows = append(sec.Rows, Row{Need: content.NoNeed, Chip: &r.Chips[i]})
		}
		in.Sections = append(in.Sections, sec)
	}
	today := Section{Title: "This morning"}
	today.Rows = append(today.Rows, Row{Need: content.NoNeed, Text: "The Dreamer", Bar: &Bar{Value: s.Dreamer, Top: content.T.DreamerMax, Level: Danger, Need: content.NoNeed}, Value: Tenths(s.Dreamer)})
	today.Rows = append(today.Rows, Row{Need: content.NoNeed, Text: "Hollows open", Value: fmt.Sprint(r.OpenNow)})
	today.Rows = append(today.Rows, Row{Need: content.NoNeed, Text: "Citizens alive", Value: fmt.Sprintf("%d of %d", s.Living(), len(s.Citizens))})
	in.Sections = append(in.Sections, today)
	return in
}

// --- The Ledger ---

// EntryView is one slot of the Ledger: something known, or a silhouette.
type EntryView struct {
	Known  bool
	Name   string
	Slot   string // what kind of thing belongs here, shown when it is unknown
	Icon   string
	Need   content.Need
	Text   string
	Chip   *Chip
	Tenure int
	Seen   int
	Where  content.DistrictID
}

// CodexGroup is a row of the Ledger: a family, or a district.
type CodexGroup struct {
	Title   string
	Icon    string
	Need    content.Need
	Entries []EntryView
}

// Codex is the Ledger as a book with tabs.
type Codex struct {
	Tab     string
	Tabs    []Action
	Groups  []CodexGroup
	Known   int
	Total   int
	Notes   []string // the pages found, in order
	Pages   int      // how many pages there are
	Closing []string // the last page, once every page is found
	Wardens int
	Won     int
	Close   Action
}

func find(l *sim.Ledger, kind sim.LedgerKind, id string) *sim.LedgerEntry {
	for i := range l.Entries {
		if l.Entries[i].Kind == kind && l.Entries[i].ID == id {
			return &l.Entries[i]
		}
	}
	return nil
}

func fill(v EntryView, e *sim.LedgerEntry) EntryView {
	if e == nil {
		v.Name, v.Text = "?", "Not met yet."
		return v
	}
	chip := NewChip(e.Cause)
	v.Known, v.Chip, v.Tenure, v.Seen, v.Where = true, &chip, e.Tenure, e.Seen, e.District
	return v
}

// NewCodex builds the Ledger.
func NewCodex(l *sim.Ledger, ch Choices) Codex {
	c := Codex{Tab: ch.Tab, Total: LedgerTotal(), Known: len(l.Entries), Pages: len(content.Fragments), Wardens: l.Tenures, Won: l.Won}
	c.Close = Choice("close-ledger", "Close the Ledger", "")
	c.Close.Key = "Esc"
	if c.Tab == "" {
		c.Tab = "enemies"
	}
	var enemies, hazards, hearts []CodexGroup
	counts := map[string]int{}
	for f := content.Family(0); f < content.NumFamilies; f++ {
		n := content.NeedOf(f)
		grp := CodexGroup{Title: fmt.Sprintf("%s: bred by low %s, drops %s", f, n, f.Material()), Icon: FamilyIcon(f), Need: n}
		for tier := 1; tier <= 3; tier++ {
			def := content.Enemies[content.EnemyOf(f, tier)]
			v := fill(EntryView{Name: def.Name, Slot: fmt.Sprintf("%s, %s", f, [...]string{"lesser", "common", "greater"}[tier-1]), Icon: FamilyIcon(f), Need: n, Text: def.Text}, find(l, sim.LedgerEnemy, def.Slug))
			if v.Known {
				counts["enemies"]++
			}
			grp.Entries = append(grp.Entries, v)
		}
		enemies = append(enemies, grp)
	}
	for d := content.DistrictID(0); d < content.NumDistricts; d++ {
		def := content.Districts[d]
		hz := CodexGroup{Title: "The " + def.Name, Icon: DistrictIcon(d), Need: content.NoNeed}
		for _, b := range def.Buildings {
			v := fill(EntryView{Name: b.Hazard, Slot: "The " + b.Name + ", ruined", Icon: "room-hazard", Need: content.NoNeed, Text: "What the " + b.Name + " becomes below " + fmt.Sprint(content.T.RuinThreshold) + "."}, find(l, sim.LedgerHazard, d.Slug()+"/"+b.Slug))
			if v.Known {
				counts["hazards"]++
			}
			hz.Entries = append(hz.Entries, v)
		}
		hazards = append(hazards, hz)
		ht := CodexGroup{Title: "The " + def.Name + ": the " + def.FigureTitle, Icon: DistrictIcon(d), Need: content.NoNeed}
		for n := content.Need(0); n < content.NumNeeds; n++ {
			v := fill(EntryView{Name: content.BossName(d, n), Slot: fmt.Sprintf("Grievance: %s", n), Icon: NeedIcon(n), Need: n, Text: content.Twists[n].Text}, find(l, sim.LedgerBoss, content.BossSlug(d, n)))
			if v.Known {
				counts["hearts"]++
			}
			ht.Entries = append(ht.Entries, v)
		}
		hearts = append(hearts, ht)
	}
	for _, f := range l.Fragments {
		c.Notes = append(c.Notes, content.Fragments[f%len(content.Fragments)])
	}
	if l.HasAllFragments() {
		c.Closing = content.ClosingText
	}
	size := map[string]int{"enemies": int(content.NumEnemies), "hearts": int(content.NumDistricts) * int(content.NumNeeds)}
	size["hazards"] = c.Total - size["enemies"] - size["hearts"]
	for _, tab := range []string{"enemies", "hazards", "hearts", "notes"} {
		label := fmt.Sprintf("%s %d/%d", Capital(tab), counts[tab], size[tab])
		if tab == "notes" {
			label = fmt.Sprintf("Notes %d/%d", len(c.Notes), c.Pages)
		}
		a := Choice("tab:"+tab, label, "")
		a.On = tab == c.Tab
		c.Tabs = append(c.Tabs, a)
	}
	switch c.Tab {
	case "hazards":
		c.Groups = hazards
	case "hearts":
		c.Groups = hearts
	case "notes":
	default:
		c.Groups = enemies
	}
	return c
}

// AllCodexEntries is every slot of the Ledger, across its tabs.
func AllCodexEntries(l *sim.Ledger) []EntryView {
	var out []EntryView
	for _, tab := range []string{"enemies", "hazards", "hearts"} {
		ch := NewChoices()
		ch.Tab = tab
		for _, g := range NewCodex(l, ch).Groups {
			out = append(out, g.Entries...)
		}
	}
	return out
}

// --- Title, letter, summary ---

// Title is the title screen.
type Title struct {
	Line    string
	Actions []Action
	Wardens string
	Message string
}

// NewTitle builds the title screen.
func NewTitle(l *sim.Ledger, hasSave bool, message string) Title {
	t := Title{Line: "You are the warden of a walled city built as a lid over something that dreams.", Message: message}
	start := Choice("new-tenure", "Take the keys", "A new tenure: twenty nights, a reshuffled city.")
	cont := Choice("continue", "Continue", "Take up the saved tenure.")
	if !hasSave {
		cont.Enabled, cont.Reason = false, "There is no saved tenure."
	}
	led := Choice("ledger", fmt.Sprintf("Ledger  %d of %d", len(l.Entries), LedgerTotal()), "What earlier wardens learned.")
	led.Key = "L"
	t.Actions = []Action{start, cont, led}
	t.Wardens = "No warden has finished a tenure yet."
	if l.Tenures > 0 {
		t.Wardens = fmt.Sprintf("Wardens before you: %d. Of those, %d kept the lid on.", l.Tenures, l.Won)
	}
	return t
}

// Letter is the old warden's letter.
type Letter struct {
	Lines []string
	Go    Action
}

// NewLetter builds the letter page.
func NewLetter() Letter {
	g := Choice("read-letter", "Take the keys", "")
	g.Key = "Space"
	return Letter{Lines: content.OpeningLetter, Go: g}
}

// Summary is the end of a tenure.
type Summary struct {
	Head      string
	Won       bool
	Stats     []string
	Track     []Pip
	Series    []int // the Dreamer after each night, in tenths
	Max       int
	Chronicle []string
	Note      string
	Ledger    Action
	Next      Action
}

// NewSummary builds the tenure summary.
func NewSummary(g *sim.Game) Summary {
	s := &g.State
	t := content.T
	sum := Summary{Head: "The lid broke", Max: t.DreamerMax, Track: Track(g.Log, s), Chronicle: sim.Chronicle(g.Log),
		Note: "The next warden inherits a reshuffled city and the Ledger. Nothing else."}
	switch s.Outcome {
	case sim.Won:
		sum.Head, sum.Won = "The lid held", true
	case sim.LostNoParty:
		sum.Head = "No one is left to send"
	}
	sum.Stats = []string{
		fmt.Sprintf("Nights survived: %d of %d", s.Nights, t.Nights),
		fmt.Sprintf("The Dreamer: %s of %d", Tenths(s.Dreamer), t.DreamerMax/10),
		fmt.Sprintf("Citizens alive: %d of %d", s.Living(), len(s.Citizens)),
	}
	for _, p := range sum.Track {
		if p.Dreamer > 0 {
			sum.Series = append(sum.Series, p.Dreamer)
		}
	}
	sum.Ledger = Choice("ledger", "Ledger", "What this tenure taught.")
	sum.Ledger.Key = "L"
	sum.Next = Choice("new-tenure", "Hand on the keys", "A new warden, a reshuffled city.")
	sum.Next.Key = "Space"
	return sum
}

// --- Hints ---

// Hint is one piece of guidance, attached to the thing it explains. Hints
// show during the first tenure only, one to a screen, and can be dismissed.
type Hint struct {
	Screen  string
	Anchor  string // the name of the element it points at
	Text    string
	Dismiss Action
}

var hints = map[string][2]string{
	"city":   {"tonight", "This is tonight if the day ended now. Post a steward and watch it change: three stewards, six districts, so some district always slips."},
	"dusk":   {"party", "A turned district is rebuilt from what it lacked. Pick up to four citizens. Whoever goes works at half strength tomorrow."},
	"map":    {"room", "Lit rooms are the ways deeper. Every room is here for a reason: hover to see it. Going home leaves the district turned."},
	"combat": {"intent", "Every enemy shows what it will do next, and after that. Pick an action, then a target. At 0 HP a citizen is Downed and may not wake."},
	"report": {"chips", "Everything the night made is listed with the piece of the city that made it. Click a chip to see it on the map."},
}

// NewHint is the hint for a screen, or nil if there is none to show.
func NewHint(screen string, l *sim.Ledger, ch Choices) *Hint {
	h, ok := hints[screen]
	if !ok || l.Tenures > 0 || ch.Dismissed[screen] {
		return nil
	}
	d := Choice("dismiss-hint:"+screen, "Got it", "")
	return &Hint{Screen: screen, Anchor: h[0], Text: h[1], Dismiss: d}
}
