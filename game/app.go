package game

import (
	"fmt"
	"os"
	"reflect"
	"time"

	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/ColorRect"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/FileAccess"
	"graphics.gd/classdb/MarginContainer"
	"graphics.gd/classdb/RenderingServer"
	"graphics.gd/classdb/SceneTree"
	"graphics.gd/classdb/Viewport"
	"graphics.gd/variant/Float"
	"graphics.gd/variant/Vector2"

	"hollowward/game/model"
	"hollowward/internal/sim"
)

// App is the root of the game's UI. It owns the tenure in play, the Ledger
// and the view choices, and nothing else: every region of the screen is drawn
// from a view model built out of those three.
type App struct {
	Control.Extension[App] `gd:"HollowWardApp"`

	opts   options
	game   *sim.Game  // nil on the title screen
	ledger sim.Ledger // crosses tenures

	ch      model.Choices // what the player is looking at; never game state, never saved
	report  []sim.Event   // last night, for the dawn report
	recent  []sim.Event   // what the last command caused
	message string        // why the last command was refused

	regions  map[string]*region
	hits     map[string][]*hit // every action on screen, by id
	pressed  map[string]int    // how often each action has run
	building string            // the region being built, so its actions are filed under it
	dry      bool              // building a throwaway copy: register nothing
	shell    Control.Instance  // top bar, stage, inspector and action bar
	toasts   Control.Instance
	lastHit  *hit               // the control last pressed, to hang a toast on
	was      map[string]float64 // where animated values stood, so a rebuilt region can tween from there
	duskAt   int                // Ledger entries when the last dusk fell, for the badge
	tick     int
	screen   string // the screen now showing, for autoplay and tests
	dirty    bool
	frames   int
	auto     *autoplay
}

// region is one part of the screen. It is rebuilt, whole, when its view model
// changes, and left alone when it does not.
type region struct {
	name   string
	host   Control.Instance
	vm     any
	build  func() node
	shown  bool
	legacy bool // an old screen, rebuilt on every change and not yet drawn from a view model
}

// hit is an action on screen: what it does and the control that carries it.
type hit struct {
	act    model.Action
	ctl    Control.Instance
	fn     func()      // what a press does, if not the action's own command or choice
	at     *Vector2.XY // where to click it, in the control's own coordinates; nil means its centre
	region string
}

// Ready builds the shell the screens are drawn into.
func (a *App) Ready() {
	RenderingServer.SetDefaultClearColor(colBack)
	loadFonts()
	a.AsControl().SetAnchorsAndOffsetsPreset(Control.PresetFullRect)
	a.AsControl().SetTheme(newTheme())
	a.regions, a.hits, a.pressed, a.was = map[string]*region{}, map[string][]*hit{}, map[string]int{}, map[string]float64{}
	a.ch = model.NewChoices()

	back := ColorRect.New()
	back.SetColor(colBack)
	back.AsControl().SetAnchorsAndOffsetsPreset(Control.PresetFullRect)
	back.AsControl().SetMouseFilter(Control.MouseFilterIgnore)

	host := func(name string, c Control.Instance) Control.Instance {
		a.regions[name] = &region{name: name, host: c}
		return c
	}
	top := host("top", panel().AsControl())
	top.SetCustomMinimumSize(pt(0, topBarH))
	top.AddThemeStyleboxOverride("panel", flat(colPanel, colLine, 1, sp2).AsStyleBox())
	stage := host("stage", grow(growV(MarginContainer.New())).AsControl())
	stage.SetClipContents(true)
	side := host("inspector", growV(panel()).AsControl())
	side.SetCustomMinimumSize(pt(inspectorW, 0))
	side.SetSizeFlagsStretchRatio(0.34)
	bar := host("bar", panel().AsControl())
	bar.SetCustomMinimumSize(pt(0, actionBarH))
	mid := growV(hbox(0, stage, side))
	shell := vbox(0, top, mid, bar)
	shell.AsControl().SetAnchorsAndOffsetsPreset(Control.PresetFullRect)
	a.shell = shell.AsControl()

	layer := func(name string, mouse bool) Control.Instance {
		c := MarginContainer.New().AsControl()
		c.SetAnchorsAndOffsetsPreset(Control.PresetFullRect)
		if !mouse {
			c.SetMouseFilter(Control.MouseFilterIgnore)
		}
		if name != "" {
			host(name, c)
		}
		return c
	}
	drawer := layer("drawer", false)
	page := layer("page", true)
	a.toasts = Control.New()
	a.toasts.SetAnchorsAndOffsetsPreset(Control.PresetFullRect)
	a.toasts.SetMouseFilter(Control.MouseFilterIgnore)
	add(a, back, shell, drawer, page, a.toasts)

	a.loadLedger()
	if a.opts.autoplay {
		a.auto = newAutoplay(a)
	}
	a.render()
}

// Process redraws after a change and drives autoplay.
func (a *App) Process(delta Float.X) {
	a.frames++
	if a.dirty {
		a.dirty = false
		a.render()
		if a.auto != nil {
			a.verify()
		}
	}
	if a.opts.screenshot != "" && a.frames == 12 {
		code := 0
		if err := a.snap(a.opts.screenshot); err != nil {
			fmt.Fprintln(os.Stderr, "screenshot:", err)
			code = 1
		}
		if !a.opts.autoplay {
			a.quit(code)
		}
	}
	if a.auto != nil {
		a.auto.step()
	}
}

func (a *App) quit(code int) { SceneTree.Get(a.AsNode()).MoreArgs().Quit(code) }

// snap saves what the window shows to a PNG.
func (a *App) snap(path string) error {
	return Viewport.Get(a.AsNode()).GetTexture().AsTexture2D().GetImage().SavePng(path)
}

// instant reports whether motion is switched off: under autoplay and without
// a display every tween ends at once.
func (a *App) instant() bool { return a.opts.autoplay || headless() }

// --- Commands ---

// send is the one way the UI changes the game: it hands a command to the sim
// and redraws from whatever state comes back. It reports whether the rules
// accepted the command.
func (a *App) send(c sim.Command) bool {
	a.message = ""
	if a.game == nil {
		a.game = &sim.Game{}
	}
	events, err := a.game.Do(c)
	if err != nil {
		a.message = capital(err.Error()) + "."
		return false
	}
	a.recent = events
	a.ledger = a.ledger.Record(events)
	a.ch = a.ch.After(&a.game.State, events)
	for _, e := range events {
		switch e.Kind {
		case sim.EvDayEnded:
			a.duskAt = len(a.ledger.Entries)
		case sim.EvNightEnded:
			a.report = a.game.Tonight()
			a.ch.Badge = max(len(a.ledger.Entries)-a.duskAt, 0)
			a.saveLedger()
		case sim.EvTenureEnded:
			a.saveLedger()
		}
	}
	a.saveGame()
	return true
}

// newTenure starts a tenure from a fresh seed. The sim cannot read a clock,
// so the seed comes from here.
func (a *App) newTenure() {
	seed := a.opts.seed
	if seed == 0 {
		seed = uint64(time.Now().UnixNano())
	}
	a.game = &sim.Game{}
	a.report, a.recent, a.duskAt = nil, nil, len(a.ledger.Entries)
	a.send(sim.NewTenure(seed))
}

// offers reports whether the rules would accept a command now, and why not.
func (a *App) offers(c sim.Command) (bool, string) {
	if a.game == nil {
		return false, "No tenure."
	}
	act := model.Offer(&a.game.State, "", "", c)
	return act.Enabled, act.Reason
}

// --- Actions ---

// register files an action under its id, with the control that carries it.
// Autoplay may press only what is registered and enabled, which is exactly
// what the player could press.
func (a *App) register(act model.Action, ctl Control.Instance, fn func()) *hit {
	h := &hit{act: act, ctl: ctl, fn: fn, region: a.building}
	if !a.dry {
		a.hits[act.ID] = append(a.hits[act.ID], h)
	}
	return h
}

// find is the first enabled control that carries an action, or the first
// disabled one if none is enabled.
func (a *App) find(id string) *hit {
	var off *hit
	for _, h := range a.hits[id] {
		if h.act.Enabled {
			return h
		}
		if off == nil {
			off = h
		}
	}
	return off
}

// press runs the action behind an id, as a click on its control would. It is
// the single path for a click, a key, a drop and autoplay. A refused action
// answers with a toast beside its control and changes nothing.
func (a *App) press(id string) bool {
	h := a.find(id)
	if h == nil {
		return false
	}
	a.lastHit = h
	if !h.act.Enabled {
		a.toast(h.act.Reason, h.ctl)
		return false
	}
	a.pressed[id]++
	a.dirty = true
	switch {
	case h.fn != nil:
		h.fn()
	case h.act.Cmd != nil:
		if !a.send(*h.act.Cmd) {
			a.toast(a.message, h.ctl)
		}
	case id == "new-tenure":
		a.newTenure()
	case id == "continue":
		a.loadGame()
	default:
		if next, ok := a.ch.Press(id, a.state()); ok {
			a.ch = next
		}
	}
	return true
}

func (a *App) state() *sim.State {
	if a.game == nil {
		return nil
	}
	return &a.game.State
}

// button is an old screen's button: an id, a label and a function.
func (a *App) button(id, label, hint string, enabled bool, fn func()) Button.Instance {
	b := rawButton(label, enabled)
	if hint != "" {
		tip(b, hint)
	}
	a.register(model.Action{ID: id, Label: label, Hint: hint, Enabled: enabled}, b.AsControl(), fn)
	if enabled && !a.dry {
		b.AsBaseButton().OnPressed(func() { a.press(id) })
	}
	return b
}

// command is an old screen's button that sends a command. It is enabled only
// if the rules accept the command now; otherwise its hover text says why not.
func (a *App) command(label, hint string, c sim.Command) Button.Instance {
	ok, why := a.offers(c)
	if !ok {
		hint = why
	}
	return a.button(actionID(c), label, hint, ok, func() {
		if !a.send(c) {
			a.toast(a.message, Control.Nil)
		}
	})
}

// --- Regions ---

// show puts a view model in a region. A region whose view model has not
// changed is left as it is; one whose view model has changed is rebuilt from
// that view model alone. A nil view model empties and hides the region.
func (a *App) show(name string, vm any, build func() node) {
	r := a.regions[name]
	if vm == nil {
		if r.shown {
			a.clear(r)
		}
		r.host.AsCanvasItem().SetVisible(false)
		return
	}
	r.host.AsCanvasItem().SetVisible(true)
	if r.shown && reflect.DeepEqual(r.vm, vm) {
		return
	}
	a.clear(r)
	a.building = name
	add(r.host, build())
	a.building = ""
	r.vm, r.build, r.shown, r.legacy = vm, build, true, false
}

// showOld puts an old screen in a region. It is rebuilt on every change.
func (a *App) showOld(name string, build func() node) {
	a.tick++
	a.show(name, a.tick, build)
	a.regions[name].legacy = true
}

func (a *App) clear(r *region) {
	for _, k := range r.host.AsNode().GetChildren() {
		r.host.AsNode().RemoveChild(k)
		k.QueueFree()
	}
	for id, list := range a.hits {
		kept := list[:0]
		for _, h := range list {
			if h.region != r.name {
				kept = append(kept, h)
			}
		}
		if len(kept) == 0 {
			delete(a.hits, id)
		} else {
			a.hits[id] = kept
		}
	}
	r.vm, r.build, r.shown = nil, nil, false
}

// render shows the current screen, region by region.
func (a *App) render() {
	a.screen = a.screenName()
	inShell := false
	switch a.screen {
	case "title", "letter", "ledger", "summary", "swatch":
		var build func() node
		switch a.screen {
		case "swatch":
			build = a.swatchScreen
		case "title":
			build = a.titleScreen
		case "letter":
			build = a.letterScreen
		case "ledger":
			build = a.ledgerScreen
		default:
			build = a.summaryScreen
		}
		a.showOld("page", func() node { return margin(sp3, build()) })
		for _, name := range []string{"top", "stage", "inspector", "bar", "drawer"} {
			a.show(name, nil, nil)
		}
	default:
		inShell = true
		a.show("page", nil, nil)
		top := model.NewTopBar(a.game, a.ch)
		a.show("top", top, func() node { return a.drawTop(top) })
		var build func() node
		switch a.screen {
		case "city":
			build = a.cityScreen
		case "upgrades":
			build = a.upgradeScreen
		case "dusk":
			build = a.duskScreen
		case "map":
			build = a.mapScreen
		case "combat":
			build = a.combatScreen
		default:
			build = a.reportScreen
		}
		a.showOld("stage", func() node { return margin(sp3, build()) })
		for _, name := range []string{"inspector", "bar", "drawer"} {
			a.show(name, nil, nil)
		}
	}
	a.shell.AsCanvasItem().SetVisible(inShell)
}

// screenName says which screen the state and the view choices call for.
func (a *App) screenName() string {
	switch {
	case a.opts.swatch:
		return "swatch"
	case a.ch.Overlay == "ledger":
		return "ledger"
	case a.game == nil:
		return "title"
	case a.ch.Overlay == "letter":
		return "letter"
	case a.ch.Overlay == "report":
		return "report"
	case a.ch.Overlay == "upgrades" && a.game.State.Phase == sim.PhaseDay:
		return "upgrades"
	}
	s := &a.game.State
	switch s.Phase {
	case sim.PhaseDay:
		return "city"
	case sim.PhaseDusk:
		return "dusk"
	case sim.PhaseNight:
		if s.Expedition != nil && s.Expedition.Fight != nil {
			return "combat"
		}
		return "map"
	}
	return "summary"
}

// firstTenure reports whether no warden has finished a tenure yet: hints show.
func (a *App) firstTenure() bool { return a.ledger.Tenures == 0 }

// hint is a line of guidance shown during the first tenure only.
func (a *App) hint(s string) node {
	if !a.firstTenure() {
		return gap(0, 0)
	}
	return text("Hint: "+s, 13, colGold)
}

// --- Files in user:// ---

func (a *App) savePath() string {
	if a.opts.autoplay {
		return "user://autoplay-save.json" // never touch the player's own save
	}
	return "user://save.json"
}

func (a *App) ledgerPath() string {
	if a.opts.autoplay {
		return "user://autoplay-ledger.json"
	}
	return "user://ledger.json"
}

func writeFile(path string, data []byte) error {
	f := FileAccess.Open(path, FileAccess.Write)
	if f == FileAccess.Nil {
		return fmt.Errorf("cannot write %s: %w", path, FileAccess.GetOpenError())
	}
	f.StoreString(string(data))
	f.Flush()
	return nil
}

func (a *App) saveGame() {
	if a.game == nil {
		return
	}
	data, err := sim.EncodeSave(a.game)
	if err == nil {
		err = writeFile(a.savePath(), data)
	}
	if err != nil {
		a.message = "Could not save: " + err.Error()
	}
}

func mustRead(path string) []byte { return []byte(FileAccess.GetFileAsString(path)) }

func (a *App) hasSave() bool { return FileAccess.FileExists(a.savePath()) }

func (a *App) loadGame() {
	g, err := sim.DecodeSave([]byte(FileAccess.GetFileAsString(a.savePath())))
	if err != nil {
		a.message = "Could not load the saved tenure: " + err.Error() + "."
		return
	}
	a.game, a.message = g, ""
	a.ch = model.NewChoices().After(&g.State, nil)
	a.report, a.recent, a.duskAt = nil, nil, len(a.ledger.Entries)
}

func (a *App) saveLedger() {
	data, err := sim.EncodeLedger(&a.ledger)
	if err == nil {
		err = writeFile(a.ledgerPath(), data)
	}
	if err != nil {
		a.message = "Could not save the Ledger: " + err.Error()
	}
}

func (a *App) loadLedger() {
	if a.opts.autoplay || !FileAccess.FileExists(a.ledgerPath()) {
		return // autoplay always starts from an empty Ledger
	}
	l, err := sim.DecodeLedger([]byte(FileAccess.GetFileAsString(a.ledgerPath())))
	if err != nil {
		a.message = "The Ledger could not be read and was left alone: " + err.Error() + "."
		return
	}
	a.ledger = *l
}
