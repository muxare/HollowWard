package game

import (
	"fmt"
	"math"
	"os"

	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/ColorRect"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/DisplayServer"
	"graphics.gd/classdb/Input"
	"graphics.gd/classdb/InputEventMouseButton"
	"graphics.gd/classdb/InputEventMouseMotion"
	"graphics.gd/classdb/MethodTweener"
	"graphics.gd/classdb/PropertyTweener"
	"graphics.gd/classdb/SceneTree"
	"graphics.gd/classdb/Viewport"
	"graphics.gd/variant/Angle"
	"graphics.gd/variant/Callable"
	"graphics.gd/variant/Float"
	"graphics.gd/variant/Object"
	"graphics.gd/variant/Rect2"
	"graphics.gd/variant/Vector2"
)

// This file is the U0 toolchain spike for the UI rebuild (UI_DESIGN.md). It
// proves, on its own small scene, four things the new UI depends on and the
// old one never used: custom drawing, a tween, drag and drop, and a synthetic
// mouse click that lands by hit-testing. `make spikes` runs it headless;
// `make spikes-window` runs it in a real window at 1280x720 and 1920x1080 and
// also checks a drawn pixel. It exits 0 only if every check passes. U1 to U6
// replace it with the real widgets and the mouse smoke test.

// spikeCanvas draws itself: the engine calls Draw, and Draw issues draw calls.
type spikeCanvas struct {
	Control.Extension[spikeCanvas] `gd:"HollowWardSpikeCanvas"`

	crack float64 // 0 to 1, tweened: how far the arc has opened
	draws int
}

// spikeHouse is the point inside the drawn house whose pixel the window run reads back.
var spikeHouse = pt(70, 80)

func (c *spikeCanvas) Draw() {
	c.draws++
	ci := c.AsCanvasItem()
	ci.DrawRect(Rect2.New(0, 0, 220, 150), colPanel)
	ci.DrawColoredPolygon([]Vector2.XY{pt(40, 115), pt(40, 60), pt(70, 30), pt(100, 60), pt(100, 115)}, colGold) // a house
	ci.MoreArgs().DrawLine(pt(125, 25), pt(195, 115), colBlood, 3, true)                                         // a crack
	ci.MoreArgs().DrawArc(pt(160, 70), 32, 0, Angle.Radians(c.crack*2*math.Pi), 32, colDream, 4, true)           // a seal, opening
	ci.DrawString(c.AsControl().GetThemeDefaultFont(), pt(8, 142), "drawn in Go")
}

// spikeToken can be dragged. It carries a steward's number.
type spikeToken struct {
	Control.Extension[spikeToken] `gd:"HollowWardSpikeToken"`

	asked int
}

func (t *spikeToken) GetDragData(at Vector2.XY) any {
	t.asked++
	ghost := ColorRect.New()
	ghost.SetColor(colGold)
	ghost.AsControl().SetCustomMinimumSize(Vector2.New(40, 40))
	t.AsControl().SetDragPreview(ghost.AsControl())
	return "steward:1"
}

// spikeDrop accepts a dragged steward.
type spikeDrop struct {
	Control.Extension[spikeDrop] `gd:"HollowWardSpikeDrop"`

	asked int
	got   string
}

func (d *spikeDrop) CanDropData(at Vector2.XY, data any) bool {
	d.asked++
	s, ok := data.(string)
	return ok && s == "steward:1"
}

func (d *spikeDrop) DropData(at Vector2.XY, data any) { d.got, _ = data.(string) }

// Spike is the scene: one of each thing, and a script that tries them.
type Spike struct {
	Control.Extension[Spike] `gd:"HollowWardSpike"`

	opts options

	canvas  *spikeCanvas
	slow    ColorRect.Instance // moved by a 300 ms tween
	instant ColorRect.Instance // moved by a tween that is stepped to its end at once
	button  Button.Instance
	token   *spikeToken
	drop    *spikeDrop

	frame    int
	stage    int
	hold     int
	clock    float64
	started  float64
	finished float64 // when the slow tween finished, or 0
	between  bool    // the slow tween was seen part-way
	presses  int
	mouse    Vector2.XY // where the last synthetic motion left the mouse, in window coordinates
	failed   bool
}

// Ready lays the scene out with fixed positions, so the script knows where to click.
func (s *Spike) Ready() {
	s.AsControl().SetAnchorsPreset(Control.PresetFullRect)
	s.AsControl().SetTheme(newTheme())
	place := func(c Control.Instance, x, y, w, h float64) {
		c.SetPosition(pt(x, y))
		c.SetSize(pt(w, h))
		add(s, c)
	}
	s.canvas = new(spikeCanvas)
	place(s.canvas.AsControl(), 40, 40, 220, 150)

	s.slow, s.instant = ColorRect.New(), ColorRect.New()
	s.slow.SetColor(colGood)
	s.instant.SetColor(colWarn)
	place(s.slow.AsControl(), 40, 230, 30, 30)
	place(s.instant.AsControl(), 40, 280, 30, 30)

	s.button = Button.New()
	s.button.SetText("End the day")
	s.button.AsBaseButton().OnPressed(func() { s.presses++ })
	place(s.button.AsControl(), 420, 60, 180, 44)

	s.token = new(spikeToken)
	place(s.token.AsControl(), 420, 240, 60, 60)
	mark := ColorRect.New()
	mark.SetColor(colGold)
	mark.AsControl().SetAnchorsPreset(Control.PresetFullRect)
	mark.AsControl().SetMouseFilter(Control.MouseFilterIgnore)
	add(s.token, mark)

	s.drop = new(spikeDrop)
	place(s.drop.AsControl(), 760, 200, 220, 160)
	zone := ColorRect.New()
	zone.SetColor(colPanelHi)
	zone.AsControl().SetAnchorsPreset(Control.PresetFullRect)
	zone.AsControl().SetMouseFilter(Control.MouseFilterIgnore)
	add(s.drop, zone)
}

func (s *Spike) fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "spike: FAIL: %s\n", fmt.Sprintf(format, args...))
	s.failed = true
	SceneTree.Get(s.AsNode()).MoreArgs().Quit(1)
}

func (s *Spike) pass(format string, args ...any) {
	fmt.Printf("spike: ok: %s\n", fmt.Sprintf(format, args...))
}

// toWindow maps a point on the canvas to window coordinates, which is what
// the engine expects of input events. They differ once the window is not
// 1280x720 and the canvas is stretched.
func (s *Spike) toWindow(p Vector2.XY) Vector2.XY {
	t := Viewport.Get(s.AsNode()).GetFinalTransform()
	return Vector2.XY{X: t.X.X*p.X + t.Y.X*p.Y + t.Origin.X, Y: t.X.Y*p.X + t.Y.Y*p.Y + t.Origin.Y}
}

func centre(c Control.Instance) Vector2.XY { return Rect2.Center(c.GetGlobalRect()) }

// move sends a synthetic mouse motion to a canvas point.
func (s *Spike) move(p Vector2.XY, held bool) {
	ev := InputEventMouseMotion.New()
	w := s.toWindow(p)
	ev.AsInputEventMouse().SetPosition(w).SetGlobalPosition(w)
	// The engine starts a drag from the distance moved, which it reads from
	// each motion's relative, not from positions.
	ev.SetRelative(Vector2.XY{X: w.X - s.mouse.X, Y: w.Y - s.mouse.Y})
	s.mouse = w
	if held {
		ev.AsInputEventMouse().SetButtonMask(Input.MouseButtonMaskLeft)
	}
	Input.ParseInputEvent(ev.AsInputEvent())
}

// click sends a synthetic left button press or release at a canvas point.
func (s *Spike) click(p Vector2.XY, down bool) {
	ev := InputEventMouseButton.New()
	w := s.toWindow(p)
	ev.SetButtonIndex(Input.MouseButtonLeft).SetPressed(down)
	ev.AsInputEventMouse().SetPosition(w).SetGlobalPosition(w)
	if down {
		ev.AsInputEventMouse().SetButtonMask(Input.MouseButtonMaskLeft)
	}
	Input.ParseInputEvent(ev.AsInputEvent())
}

// under is the control the mouse is over, by the engine's own hit test.
func (s *Spike) under() Control.Instance { return Viewport.Get(s.AsNode()).GuiGetHoveredControl() }

// same reports whether two handles are the same control.
func same(a, b Control.Instance) bool {
	return a != Control.Nil && b != Control.Nil && a.ID() == b.ID()
}

func (s *Spike) Process(delta Float.X) {
	if s.failed {
		return
	}
	s.frame++
	s.clock += float64(delta)
	if s.frame < 6 {
		return // let the first frames lay out and draw
	}
	if s.hold > 0 {
		s.hold--
		return
	}
	s.hold = 1 // one idle frame between steps, so each event is handled before the next
	headless := DisplayServer.GetName() == "headless"
	next := func() { s.stage++ }

	if s.started > 0 && s.finished == 0 {
		if x := float64(s.slow.AsControl().Position().X); x > 41 && x < 239 {
			s.between = true
		}
	}

	switch s.stage {
	case 0: // custom drawing; start the tweens
		if !headless && s.canvas.draws == 0 {
			s.fail("custom drawing: the engine never called Draw")
			return
		}
		s.started = s.clock
		tw := s.AsNode().CreateTween()
		PropertyTweener.Make(tw, Object.Instance(s.slow.AsObject()), "position:x", 240.0, 0.3)
		tw.SetParallel()
		MethodTweener.Make(tw, Callable.New(func(v float64) {
			s.canvas.crack = v
			s.canvas.AsCanvasItem().QueueRedraw()
		}), 0.0, 1.0, 0.3)
		tw.OnFinished(func() { s.finished = s.clock })

		// The same tween, ended at once: what --autoplay and --headless will do.
		now := s.AsNode().CreateTween()
		PropertyTweener.Make(now, Object.Instance(s.instant.AsObject()), "position:x", 240.0, 0.3)
		now.CustomStep(1)
		if x := float64(s.instant.AsControl().Position().X); x != 240 {
			s.fail("tween: a tween stepped past its end left x at %v, want 240", x)
			return
		}
		s.pass("tween: a tween stepped to its end is finished in the same frame (x=240)")
		next()
	case 1: // wait for the slow tween
		if s.finished == 0 {
			s.hold = 0
			if s.clock-s.started > 2 {
				s.fail("tween: not finished after 2 s")
			}
			return
		}
		x := float64(s.slow.AsControl().Position().X)
		took := s.finished - s.started
		switch {
		case x != 240 || s.canvas.crack != 1:
			s.fail("tween: ended at x=%v crack=%v, want 240 and 1", x, s.canvas.crack)
			return
		case !s.between:
			s.fail("tween: the value was never seen between its ends")
			return
		case took > 0.45:
			s.fail("tween: a 300 ms tween took %.0f ms", took*1000)
			return
		}
		s.pass("tween: a property and a Go callback tweened together, seen part-way, done in %.0f ms", took*1000)
		if headless {
			s.pass("custom drawing: registered (headless draws nothing; the window run checks the pixel)")
		} else {
			s.pass("custom drawing: Draw ran %d times, redrawn by the tween", s.canvas.draws)
		}
		next()
	case 2: // hover the button, then check the hit test
		s.move(centre(s.button.AsControl()), false)
		next()
	case 3:
		if !same(s.under(), s.button.AsControl()) {
			s.fail("click: the hit test does not find the button under the mouse ")
			return
		}
		s.click(centre(s.button.AsControl()), true)
		next()
	case 4:
		s.click(centre(s.button.AsControl()), false)
		next()
	case 5:
		if s.presses != 1 {
			s.fail("click: the button was pressed %d times, want 1", s.presses)
			return
		}
		s.pass("click: a synthetic press and release at the button's centre pressed it")
		s.move(pt(660, 500), false) // empty space
		next()
	case 6:
		if same(s.under(), s.button.AsControl()) {
			s.fail("click: the hit test still reports the button over empty space")
			return
		}
		s.click(pt(660, 500), true)
		next()
	case 7:
		s.click(pt(660, 500), false)
		next()
	case 8:
		if s.presses != 1 {
			s.fail("click: a click on nothing pressed the button")
			return
		}
		s.pass("click: a click on empty space lands on nothing, and the hit test says so")
		s.move(centre(s.token.AsControl()), false)
		next()
	case 9: // drag the token onto the drop zone
		s.click(centre(s.token.AsControl()), true)
		next()
	case 10:
		p := centre(s.token.AsControl())
		s.move(pt(float64(p.X)+8, float64(p.Y)), true)
		next()
	case 11:
		p := centre(s.token.AsControl())
		s.move(pt(float64(p.X)+24, float64(p.Y)), true)
		next()
	case 12:
		if !Viewport.Get(s.AsNode()).GuiIsDragging() {
			s.fail("drag: moving with the button held did not start a drag (GetDragData asked %d times)", s.token.asked)
			return
		}
		s.move(centre(s.drop.AsControl()), true)
		next()
	case 13:
		s.click(centre(s.drop.AsControl()), false)
		next()
	case 14:
		if s.drop.got != "steward:1" {
			s.fail("drag: the drop zone got %q, want \"steward:1\" (CanDropData asked %d times)", s.drop.got, s.drop.asked)
			return
		}
		s.pass("drag and drop: a token dragged by synthetic mouse events dropped %q on its target", s.drop.got)
		next()
	case 15: // in a window, read back a drawn pixel
		if !headless {
			img := Viewport.Get(s.AsNode()).GetTexture().AsTexture2D().GetImage()
			at := s.toWindow(pt(40+float64(spikeHouse.X), 40+float64(spikeHouse.Y)))
			got := img.GetPixel(int(at.X), int(at.Y))
			if math.Abs(float64(got.R-colGold.R)) > 0.02 || math.Abs(float64(got.G-colGold.G)) > 0.02 || math.Abs(float64(got.B-colGold.B)) > 0.02 {
				s.fail("custom drawing: the pixel inside the drawn house is %v, want %v", got, colGold)
				return
			}
			s.pass("custom drawing: the pixel inside the polygon is the polygon's colour (window %dx%d)", img.GetWidth(), img.GetHeight())
			if s.opts.screenshot != "" {
				if err := img.SavePng(s.opts.screenshot); err != nil {
					s.fail("screenshot: %v", err)
					return
				}
			}
		}
		fmt.Println("spike: all checks passed")
		SceneTree.Get(s.AsNode()).MoreArgs().Quit(0)
		s.failed = true // stop stepping
	}
}
