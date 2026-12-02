package game

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"time"

	"graphics.gd/classdb/ColorRect"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/FileAccess"
	"graphics.gd/classdb/MarginContainer"
	"graphics.gd/classdb/RenderingServer"
	"graphics.gd/classdb/SceneTree"
	"graphics.gd/classdb/ScrollContainer"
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

	regions    map[string]*region
	hits       map[string][]*hit // every action on screen, by id
	pressed    map[string]int    // how often each action has run
	building   string            // the region being built, so its actions are filed under it
	dry        bool              // building a throwaway copy: register nothing
	shell      Control.Instance  // top bar, stage, inspector and action bar
	toasts     Control.Instance
	lastHit    *hit                 // the control last pressed, to hang a toast on
	cityWas    *model.City          // the city as last drawn, to show what a command changed
	anchors    map[string]anchorRef // controls a hint can point at, by name
	keys       map[string]keyRef    // which action each shortcut key presses now
	aimID      string               // in a fight: the action Space sends
	hintBox    Control.Instance
	hintLine   *Canvas
	hintAnchor string
	hintID     string     // the action that closes the note now showing, or ""
	hintRect   [4]float64 // what the note is about, on the canvas: left, top, right, bottom
	scrolls    map[string]scrollRef
	scrollAt   map[string]int     // where each scroll area stood, by what it shows
	rescroll   map[string]int     // scroll positions to restore once the new nodes are laid out
	was        map[string]float64 // where animated values stood, so a rebuilt region can tween from there
	duskAt     int                // Ledger entries when the last dusk fell, for the badge
	screen     string             // the screen now showing, for autoplay and tests
	dirty      bool
	frames     int
	auto       *autoplay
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
	// dragFrom is set when the action is done by dropping something here, not
	// by clicking: it is the id of the action whose control is dragged.
	dragFrom string
}

// Ready builds the shell the screens are drawn into.
func (a *App) Ready() {
	RenderingServer.SetDefaultClearColor(colBack)
	loadFonts()
	a.AsControl().SetAnchorsAndOffsetsPreset(Control.PresetFullRect)
	a.AsControl().SetTheme(newTheme())
	a.regions, a.hits, a.pressed, a.was = map[string]*region{}, map[string][]*hit{}, map[string]int{}, map[string]float64{}
	a.scrolls, a.scrollAt, a.rescroll = map[string]scrollRef{}, map[string]int{}, map[string]int{}
	a.anchors, a.keys = map[string]anchorRef{}, map[string]keyRef{}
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
	hint := layer("hint", false)
	a.toasts = Control.New()
	a.toasts.SetAnchorsAndOffsetsPreset(Control.PresetFullRect)
	a.toasts.SetMouseFilter(Control.MouseFilterIgnore)
	add(a, back, shell, drawer, page, hint, a.toasts)

	a.loadLedger()
	a.loadRead()
	if a.opts.autoplay {
		a.auto = newAutoplay(a)
	}
	a.render()
}

// Process redraws after a change and drives autoplay.
func (a *App) Process(delta Float.X) {
	a.frames++
	for key, v := range a.rescroll {
		if ref, ok := a.scrolls[key]; ok {
			ref.sc.SetScrollVertical(v)
		}
		delete(a.rescroll, key)
	}
	if a.dirty {
		a.dirty = false
		a.render()
		if a.auto != nil {
			a.verify()
		}
	}
	a.placeHint()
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
		a.message = model.Capital(err.Error()) + "."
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

// --- Actions ---

// register files an action under its id, with the control that carries it.
// Autoplay may press only what is registered and enabled, which is exactly
// what the player could press.
func (a *App) register(act model.Action, ctl Control.Instance, fn func()) *hit {
	h := &hit{act: act, ctl: ctl, fn: fn, region: a.building}
	if !a.dry {
		a.hits[act.ID] = append(a.hits[act.ID], h)
		if act.Key != "" {
			a.bindKey(act.Key, act.ID)
		}
	}
	return h
}

// find is the first enabled control that carries an action, or the first
// disabled one if none is enabled.
func (a *App) find(id string) *hit {
	var off, drop *hit
	for _, h := range a.hits[id] {
		switch {
		case h.act.Enabled && h.dragFrom == "":
			return h
		case h.act.Enabled && drop == nil:
			drop = h
		case off == nil:
			off = h
		}
	}
	if drop != nil {
		return drop
	}
	return off
}

// press runs the action behind an id, as a click on its control would. It is
// the single path for a click, a key, a drop and autoplay. A refused action
// answers with a toast beside its control and changes nothing.
func (a *App) press(id string) bool {
	h := a.find(id)
	if h == nil {
		// Two view choices have no control of their own: they belong to keys.
		if id == "disarm" || id == "aim:+1" || id == "aim:-1" {
			if next, ok := a.ch.Press(id, a.state()); ok {
				a.ch, a.dirty = next, true
				return true
			}
		}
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
			if strings.HasPrefix(id, "dismiss-hint:") {
				a.saveRead()
			}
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

// keepScroll remembers a scroll area under a key that says what it shows, so
// that when its region is rebuilt showing the same thing it does not jump
// back to the top.
func (a *App) keepScroll(key string, sc ScrollContainer.Instance) {
	if a.dry {
		return
	}
	a.scrolls[key] = scrollRef{sc: sc, region: a.building}
	if v, ok := a.scrollAt[key]; ok && v > 0 {
		a.rescroll[key] = v
	}
}

// scrollRef is a scroll area on screen and the region it belongs to.
type scrollRef struct {
	sc     ScrollContainer.Instance
	region string
}

func (a *App) clear(r *region) {
	for name, ref := range a.anchors {
		if ref.region == r.name {
			delete(a.anchors, name)
		}
	}
	for key, ref := range a.keys {
		if ref.region == r.name {
			delete(a.keys, key)
		}
	}
	if r.name == "hint" {
		a.hintBox, a.hintLine = Control.Nil, nil
	}
	// Note where this region's scroll areas stand before their nodes go.
	for key, ref := range a.scrolls {
		if ref.region == r.name {
			a.scrollAt[key] = ref.sc.ScrollVertical()
			delete(a.scrolls, key)
		}
	}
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

// render shows the current screen, region by region. Every region is drawn
// from a view model built here from the game, the Ledger and the choices.
func (a *App) render() {
	a.screen, a.aimID = a.screenName(), ""
	hide := func(names ...string) {
		for _, name := range names {
			a.show(name, nil, nil)
		}
	}
	page := func(vm any, build func() node) {
		a.show("page", vm, build)
		hide("top", "stage", "inspector", "bar", "drawer", "hint")
		a.shell.AsCanvasItem().SetVisible(false)
	}
	switch a.screen {
	case "swatch":
		page("swatch", a.swatchScreen)
		return
	case "title":
		vm := model.NewTitle(&a.ledger, a.hasSave(), a.message)
		page(vm, func() node { return a.drawTitle(vm) })
		return
	case "letter":
		vm := model.NewLetter()
		page(vm, func() node { return a.drawLetter(vm) })
		return
	case "ledger":
		vm := model.NewCodex(&a.ledger, a.ch)
		page(vm, func() node { return a.drawCodex(vm) })
		return
	case "summary":
		vm := model.NewSummary(a.game)
		page(vm, func() node { return a.drawSummary(vm) })
		return
	}
	a.shell.AsCanvasItem().SetVisible(true)
	hide("page")
	top := model.NewTopBar(a.game, a.ch)
	a.show("top", top, func() node { return a.drawTop(top) })
	var in model.Inspector
	var bar model.ActionBar
	switch a.screen {
	case "city", "workshop":
		a.renderCity()
	case "dusk":
		vm := model.NewDusk(a.game, &a.ledger, a.ch)
		a.show("stage", vm, func() node { return a.drawDusk(vm) })
		in, bar = model.NewDuskInspector(vm), model.NewDuskBar(a.game, a.ch, vm)
	case "map":
		vm := model.NewHollowMap(a.game)
		a.show("stage", vm, func() node { return a.drawMap(vm) })
		in, bar = model.NewMapInspector(a.game, a.ch, a.recent), model.NewMapBar(a.game)
	case "combat":
		vm := model.NewCombat(a.game, a.ch, a.recent)
		a.aimID = vm.AimID
		a.show("stage", vm, func() node { return a.drawCombat(vm) })
		in, bar = model.NewCombatInspector(vm, a.ch), model.NewCombatBar(vm)
	default:
		vm := model.NewReport(a.game, &a.ledger, a.report, a.duskAt)
		a.show("stage", vm, func() node { return a.drawReport(vm) })
		in, bar = model.NewReportInspector(vm, &a.game.State), model.NewReportBar()
	}
	if a.screen != "city" && a.screen != "workshop" {
		a.show("inspector", in, func() node { return a.drawInspector(in) })
		a.show("bar", bar, func() node { return a.drawBar(bar) })
		hide("drawer")
	}
	key := a.screen
	if key == "workshop" {
		key = "city"
	}
	a.hintID = ""
	if h := model.NewHint(key, a.game, &a.ledger, a.ch); h != nil && a.screen != "workshop" {
		a.hintID = h.Dismiss.ID
		a.show("hint", *h, func() node { return a.drawHint(*h) })
	} else {
		hide("hint")
	}
}

// renderCity shows the day: the village on the stage, the inspector, the
// action bar, and the Workshop drawer when it is open.
func (a *App) renderCity() {
	city := model.NewCity(a.game, a.ch)
	a.show("stage", city, func() node { return a.drawCity(city) })
	in := model.NewInspector(a.game, &a.ledger, a.ch)
	a.show("inspector", in, func() node { return a.drawInspector(in) })
	bar := model.NewCityBar(a.game, a.ch, city.Forecast)
	a.show("bar", bar, func() node { return a.drawBar(bar) })
	if a.ch.Drawer {
		shop := model.NewWorkshop(a.game)
		a.show("drawer", shop, func() node { return a.drawWorkshop(shop) })
	} else {
		a.show("drawer", nil, nil)
	}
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
	case a.ch.Drawer && a.game.State.Phase == sim.PhaseDay:
		return "workshop"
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
	read := a.ch.Read
	a.ch = model.NewChoices().After(&g.State, nil)
	a.ch.Read = read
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

// Which of the old warden's notes have been read is kept in its own small
// file. It is not game state and not the Ledger: it is what this player has
// been told, and it holds across tenures so that no note is shown twice.
const readPath = "user://notes-read.json"

func (a *App) saveRead() {
	if a.opts.autoplay {
		return // autoplay reads every note afresh on every run
	}
	var slugs []string
	for slug, ok := range a.ch.Read {
		if ok {
			slugs = append(slugs, slug)
		}
	}
	sort.Strings(slugs)
	data, err := json.Marshal(slugs)
	if err == nil {
		err = writeFile(readPath, data)
	}
	if err != nil {
		a.message = "Could not save which notes were read: " + err.Error()
	}
}

func (a *App) loadRead() {
	if a.opts.autoplay || !FileAccess.FileExists(readPath) {
		return
	}
	var slugs []string
	if err := json.Unmarshal([]byte(FileAccess.GetFileAsString(readPath)), &slugs); err != nil {
		return // unreadable: the notes are simply shown again
	}
	for _, slug := range slugs {
		a.ch.Read[slug] = true
	}
}
