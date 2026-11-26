package game

import (
	"fmt"

	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Input"
	"graphics.gd/classdb/InputEventKey"
	"graphics.gd/classdb/InputEventMouseButton"
	"graphics.gd/classdb/InputEventMouseMotion"
	"graphics.gd/classdb/Node"
	"graphics.gd/classdb/ScrollContainer"
	"graphics.gd/classdb/Viewport"
	"graphics.gd/variant/Object"
	"graphics.gd/variant/Rect2"
	"graphics.gd/variant/Vector2"
)

// This file is the mouse half of the smoke test (--autoplay-mouse). The
// script is the same; what changes is how an action is pressed. Each press is
// a synthetic mouse click at the control that carries the action id, sent
// through Input.ParseInputEvent as a real mouse's would be. The run fails if
// the click lands on nothing, or on another control.

// click is one press by mouse, spread over a few frames so that the engine
// handles each event before the next.
type click struct {
	id     string
	h      *hit
	before int // how often the action had run
	stage  int
	to     *hit       // for a drag: where to drop
	at     Vector2.XY // where the button went down
	key    Input.Key  // a press by keyboard instead: the key to strike
}

// toWindow maps a point on the canvas to window coordinates, which is what
// the engine expects of input events. They differ once the canvas is stretched.
func (a *App) toWindow(p Vector2.XY) Vector2.XY {
	t := Viewport.Get(a.AsNode()).GetFinalTransform()
	return Vector2.XY{X: t.X.X*p.X + t.Y.X*p.Y + t.Origin.X, Y: t.X.Y*p.X + t.Y.Y*p.Y + t.Origin.Y}
}

// aim is where to click a control: its own anchor point, or its centre.
func aim(h *hit) Vector2.XY {
	if h.at != nil {
		return globalPoint(h.ctl, *h.at)
	}
	size := h.ctl.Size()
	return globalPoint(h.ctl, Vector2.XY{X: size.X / 2, Y: size.Y / 2})
}

// mouseMove sends a synthetic motion. The engine starts a drag from the
// distance moved, which it reads from each motion's relative.
func (p *autoplay) mouseMove(to Vector2.XY, held bool) {
	ev := InputEventMouseMotion.New()
	w := p.app.toWindow(to)
	ev.AsInputEventMouse().SetPosition(w).SetGlobalPosition(w)
	ev.SetRelative(Vector2.XY{X: w.X - p.mouse.X, Y: w.Y - p.mouse.Y})
	if held {
		ev.AsInputEventMouse().SetButtonMask(Input.MouseButtonMaskLeft)
	}
	p.mouse = w
	Input.ParseInputEvent(ev.AsInputEvent())
}

func (p *autoplay) mouseButton(at Vector2.XY, down bool) {
	ev := InputEventMouseButton.New()
	w := p.app.toWindow(at)
	ev.SetButtonIndex(Input.MouseButtonLeft).SetPressed(down)
	ev.AsInputEventMouse().SetPosition(w).SetGlobalPosition(w)
	if down {
		ev.AsInputEventMouse().SetButtonMask(Input.MouseButtonMaskLeft)
	}
	Input.ParseInputEvent(ev.AsInputEvent())
}

// scrollTo brings a control into view in every scroll area that holds it.
func scrollTo(c Control.Instance) {
	for n := c.AsNode().GetParent(); n != Node.Nil; n = n.GetParent() {
		if sc, ok := Object.As[ScrollContainer.Instance](n); ok {
			sc.EnsureControlVisible(c)
		}
	}
}

// onTarget reports whether the control under the mouse, by the engine's own
// hit test, is the wanted control or something inside it.
func (p *autoplay) onTarget(want Control.Instance) (bool, string) {
	under := Viewport.Get(p.app.AsNode()).GuiGetHoveredControl()
	if under == Control.Nil {
		return false, "nothing"
	}
	if under.ID() == want.ID() || want.AsNode().IsAncestorOf(under.AsNode()) {
		return true, ""
	}
	what := Object.Instance(under.AsObject()).ClassName()
	if obj := Object.Instance(under.AsObject()); obj.HasMeta("d") {
		what += fmt.Sprintf(" {%v}", obj.GetMeta("d"))
	}
	return false, what
}

// runClick advances the click in progress by one frame.
func (p *autoplay) runClick() {
	a, j := p.app, p.job
	if j.key != 0 {
		p.runKey()
		return
	}
	if j.stage >= 3 && a.pressed[j.id] > j.before {
		// The press has happened; its control may already be gone. If it acted
		// on button-down, let the button go.
		if j.stage == 3 {
			p.mouseButton(j.at, false)
		}
		p.endClick()
		return
	}
	if !j.h.ctl.AsNode().IsInsideTree() {
		p.fail("the control for %q left the screen before it could be clicked", j.id)
		return
	}
	j.stage++
	switch j.stage {
	case 1:
		scrollTo(j.h.ctl)
	case 2:
		at := aim(j.h)
		if !Rect2.HasPoint(Rect2.PositionSize{Size: a.AsControl().Size()}, at) {
			p.fail("the control for %q is off screen at %v", j.id, at)
			return
		}
		p.mouseMove(at, false)
	case 3:
		if ok, what := p.onTarget(j.h.ctl); !ok {
			p.fail("a click meant for %q would land on %s", j.id, what)
			return
		}
		j.at = aim(j.h)
		p.mouseButton(j.at, true)
	case 4:
		if j.to != nil { // a drag: move off the token, far enough to start one
			at := aim(j.h)
			p.mouseMove(Vector2.XY{X: at.X + 14, Y: at.Y + 6}, true)
			return
		}
		p.mouseButton(aim(j.h), false)
	case 5:
		if j.to == nil {
			p.endClick()
			return
		}
		at := aim(j.h)
		p.mouseMove(Vector2.XY{X: at.X + 30, Y: at.Y + 14}, true)
	case 6:
		if !Viewport.Get(a.AsNode()).GuiIsDragging() {
			p.fail("dragging %q did not start a drag", j.h.act.ID)
			return
		}
		p.mouseMove(aim(j.to), true)
	case 7:
		p.mouseButton(aim(j.to), false)
	default:
		p.endClick()
	}
}

// endClick checks that the click did what a press of the action does.
func (p *autoplay) endClick() {
	a, j := p.app, p.job
	if a.pressed[j.id] != j.before+1 {
		p.fail("a click on the control for %q did not press it: it landed on nothing", j.id)
		return
	}
	p.job, p.wait = nil, 2
	p.clicks++
	a.dirty = true
}

func (p *autoplay) byMouse() string {
	if !p.app.opts.mouse {
		return fmt.Sprintf(", %d keys", p.keys)
	}
	return fmt.Sprintf(", %d clicks and %d drags by mouse, %d keys", p.clicks-p.drags, p.drags, p.keys)
}

// pressKey presses an action by striking its shortcut key: a synthetic key
// event through Input.ParseInputEvent, as a keyboard's would be. It fails if
// the key does not press that action.
func (p *autoplay) pressKey(key Input.Key, id string) bool {
	a := p.app
	if h := a.find(id); h == nil || !h.act.Enabled {
		p.fail("the key for %q has nothing enabled to press", id)
		return false
	}
	p.job = &click{id: id, key: key, before: a.pressed[id]}
	return true
}

func (p *autoplay) runKey() {
	a, j := p.app, p.job
	j.stage++
	switch j.stage {
	case 1, 2:
		ev := InputEventKey.New()
		ev.SetKeycode(j.key).SetPressed(j.stage == 1)
		Input.ParseInputEvent(ev.AsInputEvent())
	default:
		if a.pressed[j.id] != j.before+1 {
			p.fail("the shortcut key for %q did not press it", j.id)
			return
		}
		p.job, p.wait = nil, 2
		p.keys++
		a.dirty = true
	}
}
