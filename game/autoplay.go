package game

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"graphics.gd/classdb/Input"
	"graphics.gd/variant/Vector2"

	"hollowward/game/model"
	"hollowward/internal/content"
	"hollowward/internal/policy"
	"hollowward/internal/sim"
)

// autoplay is the smoke test. A script plays through the real UI: it presses
// the same action ids the buttons on screen carry, and fails if the screen
// does not offer the action it needs. It starts a tenure, assigns stewards,
// ends days until a district turns, sends a party in, fights one room, goes
// home, and reads the report.
type autoplay struct {
	app              *App
	stage            int
	wait             int // frames to let the UI settle between presses
	settle           int // frames waited before a screenshot
	steps            int
	shot             map[string]bool
	fought           bool
	seen             map[string]bool // screens visited
	done             bool
	job              *click     // a mouse click in progress
	mouse            Vector2.XY // where the synthetic mouse is, in window coordinates
	clicks           int
	drags            int
	keys             int
	tabbed           bool
	notes            map[string]bool // the old warden\'s notes read on the way
	snapNext         string          // a picture to take once the screen has settled
	lateAt, lateWait int             // the late-tenure pictures: which one, and frames left before it is taken
}

func newAutoplay(a *App) *autoplay {
	if a.opts.seed == 0 {
		a.opts.seed = 20261126 // a fixed city, so the smoke test is repeatable
	}
	return &autoplay{app: a, shot: map[string]bool{}, seen: map[string]bool{}, notes: map[string]bool{}}
}

func (p *autoplay) fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "autoplay: FAIL on screen %q: %s\n", p.app.screen, fmt.Sprintf(format, args...))
	p.done = true
	p.app.quit(1)
}

// press presses a control by its action id, and fails if no such control is
// on screen and enabled. Under --autoplay-mouse the press is a real click: the
// mouse is moved to the control, the engine's own hit test must find that
// control under it, and a button-down and button-up are sent.
func (p *autoplay) press(id string) bool {
	a := p.app
	h := a.find(id)
	if h == nil {
		p.fail("the screen offers no control %q", id)
		return false
	}
	if !h.act.Enabled {
		p.fail("the control %q is refused: %s", id, h.act.Reason)
		return false
	}
	if a.opts.mouse {
		p.job = &click{id: id, h: h, before: a.pressed[id]}
		if h.dragFrom != "" { // done by dragging something onto it
			from := a.find(h.dragFrom)
			if from == nil {
				p.fail("%q is done by dragging %q, which is not on screen", id, h.dragFrom)
				return false
			}
			p.job.h, p.job.to = from, h
			p.drags++
		}
		return true
	}
	if !a.press(id) {
		p.fail("pressing %q did nothing", id)
		return false
	}
	p.wait = 2
	return true
}

// act makes a move in a fight the way a player does: an action that needs a
// target is armed first, then its target is clicked.
func (p *autoplay) act(c sim.Command) {
	if p.app.find(actionID(c)) == nil && c.Kind == sim.CmdAct {
		p.press("arm:" + string(c.Action))
		return
	}
	p.send(c)
}

// actionID names the UI action for a command.
func actionID(c sim.Command) string { return model.ActionID(c) }

func tenths(v int) string { return model.Tenths(v) }

// send presses the button that sends a command.
func (p *autoplay) send(c sim.Command) bool { return p.press(actionID(c)) }

func (p *autoplay) step() {
	a := p.app
	if p.done || a.dirty {
		return // let the redraw happen first
	}
	if p.job != nil {
		p.runClick()
		return
	}
	if p.snapNext != "" {
		if p.wait > 0 {
			p.wait--
			return
		}
		if err := a.snap(p.snapNext); err != nil {
			p.fail("screenshot: %v", err)
			return
		}
		p.snapNext = ""
	}
	if p.stage == 8 {
		p.late()
		return
	}
	if p.wait > 0 {
		p.wait--
		return
	}
	if a.opts.fail {
		p.fail("asked to fail")
		return
	}
	if p.steps++; p.steps > 3000 {
		p.fail("no end after %d steps", p.steps)
		return
	}
	p.seen[a.screen] = true
	if a.opts.shots != "" && !p.shot[a.screen] {
		if a.frames < 8 || p.settle < 3 {
			p.settle++ // give the window a few frames to draw the new screen
			return
		}
		p.settle = 0
		p.shot[a.screen] = true
		if err := a.snap(filepath.Join(a.opts.shots, a.screen+".png")); err != nil {
			p.fail("screenshot: %v", err)
			return
		}
	}
	if a.message != "" && a.screen != "title" {
		p.fail("the UI reported: %s", a.message)
		return
	}

	// A player reads the screen's hint and closes it before playing on.
	if a.hintID != "" && a.find(a.hintID) != nil {
		if name := "note-" + strings.TrimPrefix(a.hintID, "dismiss-hint:"); a.opts.shots != "" && !p.shot[name] {
			// When taking pictures, each note is photographed as it first appears.
			p.shot[name] = true
			p.wait = 3
			p.snapNext = filepath.Join(a.opts.shots, name+".png")
			return
		}
		p.notes[a.hintID] = true
		p.press(a.hintID)
		return
	}
	if a.opts.full && a.screen != "title" && a.screen != "letter" {
		p.whole()
		return
	}
	switch a.screen {
	case "title":
		if p.stage > 0 {
			p.fail("back on the title screen")
			return
		}
		p.stage = 1
		p.press("new-tenure")
	case "letter":
		p.press("read-letter")
	case "city":
		p.city()
	case "dusk":
		p.dusk()
	case "map":
		p.hollow()
	case "combat":
		p.fought = true
		s := &a.game.State
		p.act(policy.RepairWorst{}.Next(s)) // a sound combat move
	case "report":
		if p.stage == 4 {
			if !p.finish() {
				return
			}
			p.stage = 7 // the checks are done: close the report, then stop
			if a.opts.shots != "" {
				p.stage = 5 // taking pictures: go on to the Ledger and the end of the tenure
			}
		}
		p.pressKey(Input.KeySpace, "close-report") // Space is the primary action
	case "workshop":
		p.press("close-drawer")
	case "ledger":
		if a.ch.Tab != "notes" { // one more picture: the notes read so far, kept in the Ledger
			p.press("tab:notes")
			return
		}
		if !p.shot["ledger-notes"] {
			p.shot["ledger-notes"] = true
			p.wait = 3
			p.snapNext = filepath.Join(a.opts.shots, "ledger-notes.png")
			return
		}
		p.stage = 6
		p.press("close-ledger")
	case "summary":
		if p.stage < 5 {
			p.fail("the tenure ended before the script finished (outcome %s)", a.game.State.Outcome)
			return
		}
		p.stage = 8 // the smoke script's pictures are taken: now the late-tenure ones
	default:
		p.fail("unknown screen")
	}
}

// city plays a day through the buttons: on day 1 every steward is sent out;
// after that the city is left alone, so that a district turns soon.
func (p *autoplay) city() {
	a := p.app
	s := &a.game.State
	switch p.stage {
	case 7: // the report closed on Space: the script is done
		fmt.Printf("autoplay: done%s\n", p.byMouse())
		p.done = true
		a.quit(0)
		return
	case 5: // pictures: the city the morning after, the Workshop, then the Ledger
		if a.opts.shots != "" && !p.shot["city-after"] {
			p.shot["city-after"] = true
			if err := a.snap(filepath.Join(a.opts.shots, "city-after.png")); err != nil {
				p.fail("screenshot: %v", err)
			}
			return
		}
		if !p.seen["workshop"] {
			p.press("workshop")
		} else {
			p.press("ledger")
		}
		return
	case 6: // pictures: play out the tenure with a scripted warden, then the summary
		for s.Phase != sim.PhaseOver {
			a.send(policy.RepairWorst{}.Next(s))
			s = &a.game.State
		}
		a.ch.Overlay, a.dirty, p.wait = "", true, 3
		return
	}
	if s.Day == 1 {
		// Three stewards go out three ways: one dragged onto its district, one
		// clicked and then its district clicked, one sent from the inspector.
		for i, post := range s.Stewards {
			want := [...]content.DistrictID{content.Docks, content.Watch, content.Market}[i]
			if post.District == want {
				continue
			}
			assign := actionID(sim.AssignSteward(i, want, content.NoNeed, -1))
			switch i {
			case 0:
				if a.ch.Armed >= 0 {
					p.fail("a steward is armed before any was clicked")
					return
				}
				p.press(assign) // nothing is armed, so the only way is the drop
			case 1:
				if a.ch.Armed != i {
					p.press(fmt.Sprintf("steward:%d", i))
					return
				}
				p.press(assign)
			default:
				if a.ch.Selected != want {
					p.press("select:" + want.Slug())
					return
				}
				p.press(assign)
			}
			return
		}
		p.stage = 2
	} else {
		for i, post := range s.Stewards {
			if post.District.Valid() {
				if a.ch.Selected != post.District {
					p.press("select:" + post.District.Slug())
					return
				}
				p.send(sim.RecallSteward(i))
				return
			}
		}
	}
	if s.Card != nil && !s.Card.Resolved {
		for i, ch := range content.EventCards[s.Card.Card].Choices {
			if ch.Cost.IsZero() {
				p.send(sim.ResolveEvent(i))
				return
			}
		}
	}
	if s.Day > 12 {
		p.fail("twelve days and no district has turned")
		return
	}
	// By keyboard: Tab to the next district once, then E ends the day.
	if !p.tabbed {
		p.tabbed = true
		next := content.DistrictID((int(a.ch.Selected) + 1) % int(content.NumDistricts))
		p.pressKey(Input.KeyTab, "select:"+next.Slug())
		return
	}
	p.pressKey(Input.KeyE, actionID(sim.EndDay()))
}

func (p *autoplay) dusk() {
	a := p.app
	s := &a.game.State
	if !a.ch.Target.Valid() || s.Hollows[a.ch.Target] == nil {
		p.send(sim.StayHome()) // a quiet night
		return
	}
	// Pick the four hardiest through the roster buttons, then send them.
	want := 0
	for i := range s.Citizens {
		if s.Citizens[i].Alive && want < content.T.MaxParty {
			want++
			picked := false
			for _, id := range a.ch.Party {
				picked = picked || id == i
			}
			if !picked {
				p.press(fmt.Sprintf("pick:%d", i))
				return
			}
		}
	}
	p.stage = 3
	p.send(sim.SendParty(a.ch.Target, a.ch.Party...))
}

// hollow walks deeper until one room has been fought, then goes home.
func (p *autoplay) hollow() {
	a := p.app
	s := &a.game.State
	if p.fought {
		p.stage = 4
		p.send(sim.GoHome())
		return
	}
	r := &s.Hollows[s.Expedition.District].Rooms[s.Expedition.Room]
	if len(r.Exits) == 0 {
		p.fail("reached the end of the hollow without a fight")
		return
	}
	p.send(sim.Advance(r.Exits[0]))
}

// finish checks the session did what a smoke test promises. It reports
// whether it did.
func (p *autoplay) finish() bool {
	a := p.app
	s := &a.game.State
	for _, want := range []string{"title", "letter", "city", "dusk", "map", "combat", "report"} {
		if !p.seen[want] {
			p.fail("never saw the %s screen", want)
			return false
		}
	}
	// The first night teaches as it goes: each of these notes must have come up.
	for _, want := range []string{"stewards", "tonight", "turning", "party", "hollow", "fight"} {
		if !p.notes["dismiss-hint:"+want] {
			p.fail("the first night never showed the old warden's note %q", want)
			return false
		}
	}
	turned := 0
	for _, h := range s.Hollows {
		if h != nil {
			turned++
		}
	}
	switch {
	case !p.fought:
		p.fail("no room was fought")
	case turned == 0:
		p.fail("went home, but no district is still turned")
	case len(a.report) == 0 || a.find("close-report") == nil:
		p.fail("the dawn report is empty")
	case len(a.ledger.Entries) == 0:
		p.fail("a fight was fought and the Ledger recorded nothing")
	case !a.hasSave():
		p.fail("no save was written to user://")
	default:
		loaded, err := sim.DecodeSave(mustRead(a.savePath()))
		if err != nil {
			p.fail("the save does not load: %v", err)
			return false
		}
		want, _ := sim.EncodeSave(a.game)
		if got, _ := sim.EncodeSave(loaded); string(got) != string(want) {
			p.fail("the save on disk is not the game in play")
			return false
		}
		fmt.Printf("autoplay: ok. %d steps, day %d, %d district turned, %d Ledger entries, Dreamer %s, %d notes read\n",
			p.steps, s.Day, turned, len(a.ledger.Entries), tenths(s.Dreamer), len(p.notes))
		return true
	}
	return false
}

// whole plays an entire tenure through the buttons, with the careful warden
// choosing. Every command the warden wants must be on offer on some screen,
// and this walks the UI to it: it opens the right district, the Workshop
// screen, the right hollow, and ticks the right citizens.
func (p *autoplay) whole() {
	a := p.app
	s := &a.game.State
	switch a.screen {
	case "report":
		p.press("close-report")
		return
	case "ledger":
		p.press("close-ledger")
		return
	case "summary":
		if len(sim.Chronicle(a.game.Log)) < 3 {
			p.fail("the tenure ended with no chronicle")
			return
		}
		if a.ledger.Tenures != 1 {
			p.fail("the Ledger counts %d finished tenures, want 1", a.ledger.Tenures)
			return
		}
		fmt.Printf("autoplay: ok. A whole tenure through the UI: %d steps, %s after %d nights, screens %d, notes read %d\n", p.steps, s.Outcome, s.Nights, len(p.seen), len(p.notes))
		p.done = true
		a.quit(0)
		return
	}
	c := policy.RepairWorst{}.Next(s)
	open := func(d content.DistrictID) bool { // make sure the district's panel is showing
		if a.screen == "workshop" {
			p.press("close-drawer")
			return false
		}
		if a.ch.Selected != d {
			p.press("select:" + d.Slug())
			return false
		}
		return true
	}
	switch c.Kind {
	case sim.CmdAssignSteward:
		if !open(c.District) {
			return
		}
	case sim.CmdRecallSteward:
		if !open(s.Stewards[c.Steward].District) {
			return
		}
	case sim.CmdIssueDecree:
		if content.Decrees[c.Decree].Targeted && !open(c.District) {
			return
		}
	case sim.CmdBuyUpgrade:
		if content.Upgrades[c.Upgrade].Building {
			if !open(c.District) {
				return
			}
		} else if a.screen != "workshop" {
			p.press("workshop")
			return
		}
	case sim.CmdSendParty:
		if a.ch.Target != c.District {
			p.press("hollow:" + c.District.Slug())
			return
		}
		want := map[int]bool{}
		for _, id := range c.Citizens {
			want[id] = true
		}
		for _, id := range a.ch.Party { // untick anyone the warden does not want
			if !want[id] {
				p.press(fmt.Sprintf("pick:%d", id))
				return
			}
		}
		if len(a.ch.Party) < len(c.Citizens) {
			have := map[int]bool{}
			for _, id := range a.ch.Party {
				have[id] = true
			}
			for _, id := range c.Citizens {
				if !have[id] {
					p.press(fmt.Sprintf("pick:%d", id))
					return
				}
			}
		}
		c = sim.SendParty(c.District, a.ch.Party...) // the same people, in the order they were ticked
	}
	if a.screen == "workshop" && c.Kind != sim.CmdBuyUpgrade {
		p.press("close-drawer")
		return
	}
	switch {
	case c.Kind == sim.CmdStayHome && a.find("stay-home") == nil:
		p.press("ask:stay-home") // with a hollow open, "Send nobody" asks first
	case c.Kind == sim.CmdAct:
		p.act(c)
	default:
		p.send(c)
	}
	p.wait = 0
}
