package game

import (
	"fmt"
	"math"

	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/DisplayServer"
	"graphics.gd/classdb/MethodTweener"
	"graphics.gd/classdb/Tween"
	"graphics.gd/variant/Callable"
	"graphics.gd/variant/Color"
	"graphics.gd/variant/Float"
	"graphics.gd/variant/Vector2"

	"hollowward/game/model"
	"hollowward/internal/content"
)

func headless() bool { return DisplayServer.GetName() == "headless" }

// --- Motion ---

// animate runs a tween on a node. fill adds the tweeners. Motion never blocks
// input, and under autoplay or without a display the tween ends at once, so
// what a test sees is what the view model says.
func (a *App) animate(on node, fill func(tw Tween.Instance)) {
	if a.dry {
		return
	}
	tw := on.AsNode().CreateTween()
	fill(tw)
	if a.instant() {
		tw.CustomStep(10)
	}
}

// motion is how long things take to move, in seconds: never more than 300 ms.
const motion = 0.25

// glide tweens a number from where it stood to where it stands now, calling
// set on the way. The name keys the value's last position across rebuilds.
func (a *App) glide(on node, name string, to float64, set func(v float64)) {
	from, seen := a.was[name]
	if !a.dry {
		a.was[name] = to
	}
	if !seen || from == to || a.dry {
		set(to)
		return
	}
	set(from)
	a.animate(on, func(tw Tween.Instance) {
		MethodTweener.Make(tw, Callable.New(set), from, to, motion).SetTrans(Tween.TransSine)
	})
}

// --- Buttons ---

// btnStyle says how an action button looks.
type btnStyle struct {
	primary bool    // the one thing to do next
	size    int     // font size; 0 means body
	minW    float64 // minimum width
	icon    string  // a glyph before the label
	iconCol Color.RGBA
}

// btn draws an action as a button: its label, its cost as icons, its key in
// the tooltip. A press goes through App.press. An action the rules refuse
// looks disabled but still takes the click, and answers with a toast that
// gives the rule's own reason.
func (a *App) btn(act model.Action, st btnStyle) node {
	size := st.size
	if size == 0 {
		size = fsBody
	}
	col := colText
	switch {
	case !act.Enabled:
		col = colDim
	case act.On || st.primary:
		col = colGold
	}
	row := hbox(sp1)
	if st.icon != "" {
		ic := st.iconCol
		if !act.Enabled {
			ic = colDim
		}
		add(row, icon(st.icon, float64(size)+2, ic))
	}
	if act.Label != "" {
		add(row, text(act.Label, size, col))
	}
	for r, v := range act.Cost {
		if v > 0 {
			add(row, gap(2, 0), icon(resourceIcon(content.Resource(r)), float64(size), colDim), text(fmt.Sprint(v), size-1, col))
		}
	}
	for f, v := range act.Mats {
		if v > 0 {
			add(row, gap(2, 0), icon(materialIcon(content.Family(f)), float64(size), needCol(content.Need(f))), text(fmt.Sprint(v), size-1, col))
		}
	}
	b := Button.New()
	b.AsControl().SetFocusMode(Control.FocusNone)
	b.AsControl().SetTooltipText(act.Tip())
	describe(b, fmt.Sprintf("action %s enabled=%v on=%v", act.ID, act.Enabled, act.On))
	border := colLine
	switch {
	case st.primary && act.Enabled:
		border = colGold
	case act.On:
		border = colGold
	}
	if act.Enabled {
		b.AsControl().AddThemeStyleboxOverride("normal", flat(colPanelHi, border, 1, 0).AsStyleBox())
		b.AsControl().SetMouseDefaultCursorShape(Control.CursorPointingHand)
	} else {
		for _, state := range []string{"normal", "hover", "pressed"} {
			b.AsControl().AddThemeStyleboxOverride(state, flat(colPanel, colPanelHi, 1, 0).AsStyleBox())
		}
	}
	id := act.ID
	a.register(act, b.AsControl(), nil)
	if !a.dry {
		b.AsBaseButton().OnPressed(func() { a.press(id) })
	}
	inner := margin(0, row)
	inner.AsControl().AddThemeConstantOverride("margin_left", sp2)
	inner.AsControl().AddThemeConstantOverride("margin_right", sp2)
	pad := sp1
	if size <= 11 {
		pad = 1
	}
	inner.AsControl().AddThemeConstantOverride("margin_top", pad)
	inner.AsControl().AddThemeConstantOverride("margin_bottom", pad)
	quiet(inner)
	box := panel(b, inner)
	box.AsControl().AddThemeStyleboxOverride("panel", flat(Color.RGBA{}, Color.RGBA{}, 0, 0).AsStyleBox())
	if st.minW > 0 {
		box.AsControl().SetCustomMinimumSize(pt(st.minW, 0))
	}
	return box
}

// --- Meters ---

// meterSpec describes a bar.
type meterSpec struct {
	name   string  // keys its animated value across rebuilds; "" means no motion
	value  float64 // where it stands
	top    float64 // its full length
	ghost  float64 // a further stretch that may come, drawn hatched
	col    Color.RGBA
	w, h   float64
	ticks  float64 // a tick mark every this many; 0 for none
	limit  bool    // mark the end as a limit
	expand bool    // take spare width
}

// bar draws a meter: a track, a fill that tweens, an optional ghost segment,
// tick marks and a limit mark.
func (a *App) bar(m meterSpec) *Canvas {
	shown := m.value
	c := newCanvas(m.w, m.h, fmt.Sprintf("meter %s %.1f/%.1f ghost %.1f", m.name, m.value, m.top, m.ghost), nil)
	c.paint = func(p *painter) {
		top := math.Max(m.top, 1)
		p.rect(0, 0, p.w, p.h, colBack)
		fill := p.w * math.Min(math.Max(shown, 0), top) / top
		p.rect(0, 0, fill, p.h, m.col)
		if m.ghost > 0 {
			g := p.w * math.Min(m.ghost, top-math.Min(shown, top)) / top
			p.rect(fill, 0, g, p.h, alpha(m.col, 0.35))
			p.hatch(fill, 0, g, p.h, 5, alpha(colText, 0.55))
		}
		if m.ticks > 0 {
			for v := m.ticks; v < top; v += m.ticks {
				x := p.w * v / top
				p.line(x, p.h-math.Min(5, p.h/2), x, p.h, alpha(colText, 0.5), 1)
			}
		}
		p.frame(0, 0, p.w, p.h, colLine, 1)
		if m.limit {
			p.line(p.w-1, -2, p.w-1, p.h+2, colBlood, 2)
		}
	}
	if m.expand {
		grow(c)
	}
	if m.name != "" {
		a.glide(c, m.name, m.value, func(v float64) {
			shown = v
			c.AsCanvasItem().QueueRedraw()
		})
	}
	return c
}

// --- Toasts ---

// toast shows a short message beside a control: the rule's own reason for
// refusing a command. It goes away by itself.
func (a *App) toast(msg string, near Control.Instance) {
	if msg == "" || a.dry {
		return
	}
	box := framed(colWarn, text(msg, fsBody, colText))
	box.AsControl().SetMouseFilter(Control.MouseFilterIgnore)
	quiet(box)
	describe(box, "toast "+msg)
	for _, k := range a.toasts.AsNode().GetChildren() { // one at a time
		a.toasts.AsNode().RemoveChild(k)
		k.QueueFree()
	}
	add(a.toasts, box)
	screen := a.AsControl().Size()
	at := Vector2.XY{X: screen.X/2 - 160, Y: screen.Y - actionBarH - 60}
	if near != Control.Nil && near.AsNode().IsInsideTree() {
		at = globalPoint(near, pt(0, -44))
	}
	want := box.AsControl().GetCombinedMinimumSize()
	at.X = Float.X(math.Max(sp2, math.Min(float64(at.X), float64(screen.X-want.X)-sp2)))
	at.Y = Float.X(math.Max(sp2, float64(at.Y)))
	box.AsControl().SetPosition(at)
	a.animate(box, func(tw Tween.Instance) {
		tw.TweenInterval(2.5)
		tw.TweenCallback(func() { box.AsNode().QueueFree() })
	})
}

// globalPoint is a point given in a control's own coordinates, on the canvas.
// It allows for controls that are scaled, as the city map is.
func globalPoint(c Control.Instance, local Vector2.XY) Vector2.XY {
	t := c.AsCanvasItem().GetGlobalTransform()
	return Vector2.XY{X: t.X.X*local.X + t.Y.X*local.Y + t.Origin.X, Y: t.X.Y*local.X + t.Y.Y*local.Y + t.Origin.Y}
}
