package game

import (
	"fmt"
	"os"
	"strings"

	"graphics.gd/classdb/BaseButton"
	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/Node"
	"graphics.gd/variant/Object"
)

// The shell keeps its nodes between commands, so that hover, scroll and
// tweens survive. The price is a risk the old "rebuild everything" UI never
// ran: a region could show something a fresh build would not. This file is
// the guard. Under autoplay, after every press, each region is built again
// from its view model, off screen, and the two trees are compared. Any
// difference fails the run.

// dump writes what a tree of nodes shows: classes, texts, tooltips, whether
// buttons are enabled, and what each widget says it draws.
func dump(n Node.Instance, depth int, b *strings.Builder) {
	obj := Object.Instance(n.AsObject())
	if obj.HasMeta("transient") {
		return // a passing effect, not part of what the region shows
	}
	fmt.Fprintf(b, "%s%s", strings.Repeat(" ", depth), obj.ClassName())
	if obj.HasMeta("d") {
		fmt.Fprintf(b, " {%v}", obj.GetMeta("d"))
	}
	if l, ok := Object.As[Label.Instance](n); ok {
		fmt.Fprintf(b, " %q", l.Text())
	}
	if bt, ok := Object.As[Button.Instance](n); ok {
		fmt.Fprintf(b, " %q", bt.Text())
	}
	if bb, ok := Object.As[BaseButton.Instance](n); ok && bb.Disabled() {
		b.WriteString(" disabled")
	}
	if c, ok := Object.As[Control.Instance](n); ok {
		if t := c.TooltipText(); t != "" {
			fmt.Fprintf(b, " tip=%q", t)
		}
		if !c.AsCanvasItem().Visible() {
			b.WriteString(" hidden")
		}
	}
	b.WriteString("\n")
	for _, k := range n.GetChildren() {
		dump(k, depth+1, b)
	}
}

// verify checks every region drawn from a view model against a fresh build
// of the same view model. It stops the run on the first difference.
func (a *App) verify() {
	// A note must point at something that is on the screen it is shown on.
	if r := a.regions["hint"]; r.shown {
		if ref, ok := a.anchors[a.hintAnchor]; !ok || !ref.ctl.AsNode().IsInsideTree() {
			fmt.Fprintf(os.Stderr, "verify: FAIL: the note closed by %q points at %q, which is not on screen %q.\n", a.hintID, a.hintAnchor, a.screen)
			if a.auto != nil {
				a.auto.done = true
			}
			a.quit(1)
			return
		}
	}
	for _, name := range []string{"top", "stage", "inspector", "bar", "drawer", "page"} {
		r := a.regions[name]
		if !r.shown || r.legacy || r.host.AsNode().GetChildCount() == 0 {
			continue
		}
		var live, fresh strings.Builder
		dump(r.host.AsNode().GetChild(0), 0, &live)
		a.dry = true
		again := r.build()
		a.dry = false
		dump(again.AsNode(), 0, &fresh)
		again.AsNode().QueueFree()
		if live.String() != fresh.String() {
			fmt.Fprintf(os.Stderr, "verify: FAIL: region %q on screen %q is not what a fresh build shows.\n--- on screen\n%s--- fresh\n%s", name, a.screen, firstDiff(live.String(), fresh.String()), firstDiff(fresh.String(), live.String()))
			if a.auto != nil {
				a.auto.done = true
			}
			a.quit(1)
			return
		}
	}
}

// firstDiff is the few lines of a around the first line where it differs from b.
func firstDiff(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range al {
		if i >= len(bl) || al[i] != bl[i] {
			return strings.Join(al[max(i-2, 0):min(i+3, len(al))], "\n") + "\n"
		}
	}
	return "(a prefix of the other)\n"
}
