package model

import (
	"strconv"
	"strings"

	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// Lens is a way of colouring the city map. It changes the drawing only.
type Lens int

// The lenses.
const (
	LensNeglect Lens = iota
	LensSupply
	LensOrder
	LensUpkeep
	LensOutput
	LensPeople
	NumLenses
)

var lensNames = [NumLenses]string{"Neglect", "Supply", "Order", "Upkeep", "Output", "People"}

func (l Lens) String() string { return lensNames[l] }

// Slug is the lens's name in action ids.
func (l Lens) Slug() string { return strings.ToLower(lensNames[l]) }

// Subject is what the inspector is showing.
type Subject struct {
	Kind     string             // "", "district", "lid", "citizen", "room", "enemy"
	District content.DistrictID // for a district
	Index    int                // a citizen, room or enemy
}

// Choices are what the player is looking at. None of it is game state, and
// none of it is ever saved.
type Choices struct {
	Overlay    string             // "", "letter", "ledger", "report"
	Drawer     bool               // the Workshop is open
	Selected   content.DistrictID // the district open in the city view
	Lens       Lens
	Armed      int                // the steward waiting for a district, or -1
	Subject    Subject            // what the inspector shows, if not the selected district
	Focus      string             // a cause id to highlight: "market/supply"
	Target     content.DistrictID // the hollow chosen at dusk
	Party      []int              // citizens picked at dusk, in order
	AskStay    bool               // "Send nobody" is waiting to be confirmed
	Act        sim.ActionKind     // the combat action waiting for a target
	Aim        int                // which target the keyboard is on
	Tab        string             // the Ledger's tab
	Badge      int                // Ledger entries added by the last night
	Read       map[string]bool    // the old warden's notes the player has read, by slug
	Hush       bool               // a note was just closed: hold the next until the player does something
	NotesDay   int                // the day NotesToday counts
	NotesToday int                // notes read in the city on that day: it shows no more than CityNotesPerDay
}

// NewChoices is where a session starts.
func NewChoices() Choices {
	return Choices{Selected: content.Market, Armed: -1, Target: content.NoDistrict, Tab: "enemies"}
}

func (c Choices) clone() Choices {
	n := c
	n.Party = append([]int(nil), c.Party...)
	n.Read = map[string]bool{}
	for k, v := range c.Read {
		n.Read[k] = v
	}
	return n
}

// Press applies a view-choice action. It returns the new choices and whether
// the id was one it knows. It never touches the game.
func (c Choices) Press(id string, s *sim.State) (Choices, bool) {
	n := c.clone()
	n.Hush = false // doing anything lets the next note come
	head, arg, _ := strings.Cut(id, ":")
	num := func() int {
		v, err := strconv.Atoi(arg)
		if err != nil {
			return -1
		}
		return v
	}
	switch head {
	case "select":
		d := DistrictBySlug(arg)
		if !d.Valid() {
			return c, false
		}
		n.Selected, n.Subject, n.Focus = d, Subject{}, ""
	case "lens":
		for l := Lens(0); l < NumLenses; l++ {
			if l.Slug() == arg {
				n.Lens = l
				return n, true
			}
		}
		return c, false
	case "steward":
		v := num()
		if v == c.Armed {
			n.Armed = -1
			break
		}
		n.Armed = v
		if s != nil && v >= 0 && v < len(s.Stewards) && s.Stewards[v].District.Valid() {
			// A posted steward: open where it stands, so its orders can be changed.
			n.Selected, n.Subject, n.Focus = s.Stewards[v].District, Subject{}, ""
		}
	case "disarm":
		n.Armed, n.Act, n.AskStay = -1, "", false
	case "inspect": // inspect:lid, inspect:citizen:3, inspect:room:2, inspect:enemy:1
		kind, rest, _ := strings.Cut(arg, ":")
		idx, _ := strconv.Atoi(rest)
		n.Subject = Subject{Kind: kind, Index: idx, District: content.NoDistrict}
	case "chip": // a cause id: select its district and highlight the thing
		slug, _, _ := strings.Cut(arg, "/")
		d := DistrictBySlug(slug)
		if !d.Valid() {
			return c, false
		}
		n.Selected, n.Subject, n.Focus = d, Subject{}, arg
	case "workshop":
		n.Drawer = true
	case "close-drawer":
		n.Drawer = false
	case "ledger":
		n.Overlay, n.Badge = "ledger", 0
	case "close-ledger", "close-report", "read-letter":
		n.Overlay = ""
	case "tab":
		n.Tab = arg
	case "hollow":
		d := DistrictBySlug(arg)
		if !d.Valid() {
			return c, false
		}
		n.Target = d
	case "pick":
		v := num()
		kept := n.Party[:0]
		found := false
		for _, p := range n.Party {
			if p == v {
				found = true
				continue
			}
			kept = append(kept, p)
		}
		n.Party = kept
		if !found {
			n.Party = append(n.Party, v)
		}
	case "ask":
		n.AskStay = true
	case "back":
		n.AskStay = false
	case "arm":
		if k := sim.ActionKind(arg); k == c.Act {
			n.Act = ""
		} else {
			n.Act = k
		}
		n.Aim = 0
	case "aim": // aim:+1, aim:-1: move the keyboard's target
		if arg == "-1" {
			n.Aim--
		} else {
			n.Aim++
		}
	case "dismiss-hint": // a note is read; "all" reads every one, which stops them
		if arg == "all" {
			for _, l := range content.Lessons {
				n.Read[l.Slug] = true
			}
		} else {
			n.Read[arg] = true
		}
		if s != nil && s.Phase == sim.PhaseDay && c.Overlay == "" {
			if n.NotesDay != s.Day {
				n.NotesDay, n.NotesToday = s.Day, 0
			}
			n.NotesToday++
		}
		n.Hush = true
		return n, true
	default:
		return c, false
	}
	return n, true
}

// After tidies the choices once a command has changed the game: a choice
// that no longer makes sense is dropped.
func (c Choices) After(s *sim.State, events []sim.Event) Choices {
	n := c.clone()
	n.Armed, n.AskStay, n.Act, n.Aim, n.Hush = -1, false, "", 0, false
	for _, e := range events {
		switch e.Kind {
		case sim.EvTurned:
			n.Target = e.District
		case sim.EvNightEnded:
			n.Overlay, n.Party, n.Target, n.Subject = "report", nil, content.NoDistrict, Subject{}
		case sim.EvTenureStarted:
			keep := n.Read
			n = NewChoices()
			n.Overlay, n.Read = "letter", keep
		case sim.EvRoomEntered, sim.EvFightStarted:
			n.Subject = Subject{}
		}
	}
	if s.Phase != sim.PhaseDay {
		n.Drawer = false
	}
	if s.Phase == sim.PhaseDusk {
		// The chosen hollow must be open; the party must be alive, distinct and no more than four.
		if !n.Target.Valid() || s.Hollows[n.Target] == nil {
			n.Target = content.NoDistrict
			for d, h := range s.Hollows {
				if h != nil {
					n.Target = content.DistrictID(d)
					break
				}
			}
		}
	}
	n.Party = cleanParty(s, n.Party)
	return n
}

func cleanParty(s *sim.State, party []int) []int {
	var out []int
	seen := map[int]bool{}
	for _, id := range party {
		if id >= 0 && id < len(s.Citizens) && s.Citizens[id].Alive && !seen[id] && len(out) < content.T.MaxParty {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
