package game

import (
	"math"

	"graphics.gd/classdb/CanvasItem"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Font"
	"graphics.gd/classdb/GUI"
	"graphics.gd/classdb/Input"
	"graphics.gd/classdb/InputEvent"
	"graphics.gd/classdb/InputEventMouseButton"
	"graphics.gd/variant/Angle"
	"graphics.gd/variant/Color"
	"graphics.gd/variant/Float"
	"graphics.gd/variant/Object"
	"graphics.gd/variant/Rect2"
	"graphics.gd/variant/Vector2"
)

// Canvas is the one Go-defined control the UI draws with. It paints itself
// through a callback, can have a hit shape that is not its rectangle, takes a
// click, and can be the source or the target of a drag.
type Canvas struct {
	Control.Extension[Canvas] `gd:"HollowWardCanvas"`

	paint   func(p *painter)    // called by the engine's Draw
	hit     []Vector2.XY        // the hit shape in local coordinates; nil means the rectangle
	onClick func()              // left button pressed inside the hit shape
	drag    func() (any, node)  // what a drag from here carries, and its preview
	canDrop func(data any) bool // whether a drag may be dropped here
	onDrop  func(data any)      // the drop
	dragged bool                // a drag began from here since the button went down
}

// painter is what a paint callback draws with.
type painter struct {
	ci   CanvasItem.Instance
	w, h float64
	font Font.Instance
}

func (c *Canvas) Draw() {
	if c.paint == nil {
		return
	}
	size := c.AsControl().Size()
	c.paint(&painter{ci: c.AsCanvasItem(), w: float64(size.X), h: float64(size.Y), font: c.AsControl().GetThemeDefaultFont()})
}

// HasPoint is the engine's hit test for this control.
func (c *Canvas) HasPoint(at Vector2.XY) bool {
	if c.hit == nil {
		size := c.AsControl().Size()
		return at.X >= 0 && at.Y >= 0 && at.X < size.X && at.Y < size.Y
	}
	return inPolygon(c.hit, at)
}

func (c *Canvas) GuiInput(event InputEvent.Instance) {
	if c.onClick == nil {
		return
	}
	mb, ok := Object.As[InputEventMouseButton.Instance](event)
	if !ok || mb.ButtonIndex() != Input.MouseButtonLeft {
		return
	}
	switch {
	case c.drag == nil:
		if event.IsPressed() {
			c.onClick()
		}
	case event.IsPressed():
		c.dragged = false // something that can be dragged waits for the release
	case !c.dragged:
		c.onClick() // pressed and let go without dragging: a click
	}
}

func (c *Canvas) GetDragData(at Vector2.XY) any {
	if c.drag == nil {
		return nil
	}
	c.dragged = true
	data, ghost := c.drag()
	if ghost != nil {
		if g, ok := Object.As[Control.Instance](ghost.AsNode()); ok {
			c.AsControl().SetDragPreview(g)
		}
	}
	return data
}

func (c *Canvas) CanDropData(at Vector2.XY, data any) bool {
	return c.canDrop != nil && c.canDrop(data)
}

func (c *Canvas) DropData(at Vector2.XY, data any) {
	if c.onDrop != nil {
		c.onDrop(data)
	}
}

// newCanvas makes a canvas of a fixed minimum size. desc says what it draws,
// for the check that compares a live region with a fresh build.
func newCanvas(w, h float64, desc string, paint func(p *painter)) *Canvas {
	c := new(Canvas)
	c.paint = paint
	c.AsControl().SetCustomMinimumSize(pt(w, h))
	c.AsControl().SetSize(pt(w, h))
	c.AsControl().SetMouseFilter(Control.MouseFilterIgnore)
	describe(c, desc)
	return c
}

// clickable makes the canvas take clicks.
func (c *Canvas) clickable(fn func()) *Canvas {
	c.onClick = fn
	c.AsControl().SetMouseFilter(Control.MouseFilterStop)
	c.AsControl().SetMouseDefaultCursorShape(Control.CursorPointingHand)
	return c
}

func inPolygon(poly []Vector2.XY, p Vector2.XY) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			in = !in
		}
	}
	return in
}

// --- Drawing ---

func (p *painter) rect(x, y, w, h float64, col Color.RGBA) {
	p.ci.DrawRect(Rect2.New(x, y, w, h), col)
}

// frame is the outline of a rectangle.
func (p *painter) frame(x, y, w, h float64, col Color.RGBA, width float64) {
	p.polyline([]Vector2.XY{pt(x, y), pt(x+w, y), pt(x+w, y+h), pt(x, y+h), pt(x, y)}, col, width)
}

func (p *painter) poly(pts []Vector2.XY, col Color.RGBA) {
	if len(pts) >= 3 {
		p.ci.DrawColoredPolygon(pts, col)
	}
}

func (p *painter) line(x1, y1, x2, y2 float64, col Color.RGBA, width float64) {
	p.ci.MoreArgs().DrawLine(pt(x1, y1), pt(x2, y2), col, Float.X(width), true)
}

func (p *painter) polyline(pts []Vector2.XY, col Color.RGBA, width float64) {
	if len(pts) >= 2 {
		p.ci.MoreArgs().DrawPolyline(pts, col, Float.X(width), true)
	}
}

func (p *painter) circle(x, y, r float64, col Color.RGBA) {
	p.ci.DrawCircle(pt(x, y), Float.X(r), col)
}

func (p *painter) ring(x, y, r float64, col Color.RGBA, width float64) {
	p.ci.MoreArgs().DrawArc(pt(x, y), Float.X(r), 0, Angle.Radians(2*math.Pi), 32, col, Float.X(width), true)
}

// text draws a string with its baseline's left end at x, y.
func (p *painter) text(x, y float64, s string, size int, col Color.RGBA) {
	p.ci.MoreArgs().DrawString(p.font, pt(x, y), s, GUI.HorizontalAlignmentLeft, -1, size, col, 3, 0, 0, 0)
}

// textMid draws a string centred on x.
func (p *painter) textMid(x, y float64, s string, size int, col Color.RGBA) {
	w := float64(p.font.MoreArgs().GetStringSize(s, GUI.HorizontalAlignmentLeft, -1, size, 3, 0, 0).X)
	p.text(x-w/2, y, s, size, col)
}

// hatch fills a rectangle with slanted lines: a second signal beside colour.
func (p *painter) hatch(x, y, w, h, step float64, col Color.RGBA) {
	for d := step; d < w+h; d += step {
		x1, y1 := x+d, y
		if d > w {
			x1, y1 = x+w, y+d-w
		}
		x2, y2 := x, y+d
		if d > h {
			x2, y2 = x+d-h, y+h
		}
		p.line(x1, y1, x2, y2, col, 1)
	}
}

// glyph draws an icon from the icon set at x, y in a box of the given size.
func (p *painter) glyph(name string, x, y, size float64, col Color.RGBA) {
	g, ok := glyphs[name]
	if !ok {
		g = glyphs["dot"]
	}
	k := size / 24
	for _, poly := range g.fill {
		p.poly(scaled(poly, x, y, k), col)
	}
	for _, ln := range g.line {
		p.polyline(scaled(ln, x, y, k), col, max(1.5, size/11))
	}
}

func scaled(flat []float64, x, y, k float64) []Vector2.XY {
	out := make([]Vector2.XY, 0, len(flat)/2)
	for i := 0; i+1 < len(flat); i += 2 {
		out = append(out, pt(x+flat[i]*k, y+flat[i+1]*k))
	}
	return out
}
