package game

import (
	"fmt"
	"math"
	"strings"

	"graphics.gd/classdb/ColorRect"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/HFlowContainer"
	"graphics.gd/classdb/PropertyTweener"
	"graphics.gd/classdb/Tween"
	"graphics.gd/variant/Color"
	"graphics.gd/variant/Object"
	"graphics.gd/variant/Vector2"

	"hollowward/game/model"
	"hollowward/internal/content"
)

// The city map is drawn in a fixed space of 960 by 600 and scaled to the
// stage. These are the hand-placed positions: x, y, width, height. North is up.
// The geography explains itself: the Docks on the harbour, the Mills in the
// bend of the river, the Watch at the gate, the Market on the road just
// inside it, the Temple beside the Lid, the Tenements packed into a corner of
// the wall.
var districtBounds = [content.NumDistricts][4]float64{
	content.Market:    {530, 232, 200, 204},
	content.Watch:     {746, 232, 190, 204},
	content.Docks:     {100, 232, 230, 204},
	content.Temple:    {352, 26, 220, 180},
	content.Mills:     {100, 26, 230, 180},
	content.Tenements: {596, 26, 340, 170},
}

// Where the other things on the map are.
const (
	lidX, lidY, lidR = 452.0, 330.0, 56.0
	wallL, wallT     = 88.0, 14.0
	wallR, wallB     = 948.0, 446.0
	gateY            = 334.0
	bandY            = 452.0 // below the wall: lenses, stewards, the event, tonight
)

// fit shows a design of a fixed size, scaled to whatever room there is and
// centred in it.
func fit(w, h float64, design Control.Instance) Control.Instance {
	holder := growV(grow(Control.New()))
	holder.SetClipContents(true)
	design.SetSize(pt(w, h))
	add(holder, design)
	layout := func() {
		room := holder.Size()
		k := math.Min(float64(room.X)/w, float64(room.Y)/h)
		if k <= 0 {
			return
		}
		design.SetScale(pt(k, k))
		design.SetPosition(pt((float64(room.X)-w*k)/2, (float64(room.Y)-h*k)/2))
	}
	holder.OnResized(layout)
	return holder
}

func place(parent node, c Control.Instance, x, y float64) Control.Instance {
	c.SetPosition(pt(x, y))
	add(parent, c)
	return c
}

// flash rings a control for a moment: the thing a command just changed.
func (a *App) flash(parent node, w, h float64) {
	if a.dry {
		return
	}
	ring := newCanvas(w, h, "", func(p *painter) { p.frame(1, 1, p.w-2, p.h-2, colGold, 3) })
	Object.Instance(ring.AsNode().AsObject()).SetMeta("transient", true)
	add(parent, ring)
	a.animate(ring, func(tw Tween.Instance) {
		tw.TweenInterval(0.05)
		PropertyTweener.Make(tw, Object.Instance(ring.AsNode().AsObject()), "modulate:a", 0.0, motion)
		tw.TweenCallback(func() { ring.AsNode().QueueFree() })
	})
}

// drawCity draws the day screen's stage: the village.
func (a *App) drawCity(vm model.City) node {
	design := Control.New()
	prev := a.cityWas
	if !a.dry {
		keep := vm
		a.cityWas = &keep
	}

	// The ground: harbour, wall, river, road.
	ground := newCanvas(mapW, bandY, "ground", func(p *painter) {
		p.rect(0, 0, 84, bandY, colWater)
		for y := 14.0; y < bandY; y += 22 {
			p.polyline([]Vector2.XY{pt(8, y), pt(20, y-3), pt(32, y), pt(44, y-3), pt(56, y), pt(68, y-3), pt(78, y)}, alpha(colText, 0.12), 1)
		}
		// The river: in at the north wall, south past the Mills, west to the harbour.
		p.rect(335, 0, 12, 222, colWater)
		p.rect(84, 210, 263, 12, colWater)
		// The road from the gate to the Lid.
		p.rect(lidX+lidR, gateY-7, wallR+8-lidX-lidR, 14, colRoad)
		// The path from the Temple to the Lid.
		p.rect(lidX-5, 206, 10, lidY-lidR-206, colRoad)
		// The wall, with its gate.
		p.polyline([]Vector2.XY{pt(wallR, gateY-16), pt(wallR, wallT), pt(wallL, wallT), pt(wallL, wallB), pt(wallR, wallB), pt(wallR, gateY+16)}, colStone, 5)
		p.rect(wallR-6, gateY-22, 12, 8, colStone)
		p.rect(wallR-6, gateY+14, 12, 8, colStone)
		p.text(wallR-34, gateY+38, "gate", 10, colDim)
		p.text(8, bandY-8, "harbour", 10, colDim)
	})
	place(design, ground.AsControl(), 0, 0)

	for id := content.DistrictID(0); id < content.NumDistricts; id++ {
		d := vm.Districts[id]
		b := districtBounds[id]
		region := a.drawDistrict(d, vm.Lens, b[2], b[3])
		place(design, region.AsControl(), b[0], b[1])
		a.anchor("district:"+id.Slug(), region.AsControl())
		if prev != nil && prev.Day == vm.Day && districtChanged(prev.Districts[id], d) || prev != nil && prev.Day != vm.Day && nightChanged(prev.Districts[id], d) {
			a.flash(region, b[2], b[3])
		}
	}

	// The Lid: a seal that cracks as the Dreamer rises.
	lid := newCanvas(2*lidR, 2*lidR, fmt.Sprintf("lid cracks=%d dreamer=%d", vm.Cracks, vm.Dreamer), func(p *painter) {
		p.circle(lidR, lidR, lidR, colStone)
		p.circle(lidR, lidR, lidR-6, mix(colBack, colDream, 0.18+0.5*float64(vm.Dreamer)/1000))
		p.ring(lidR, lidR, lidR-12, alpha(colDream, 0.6), 1.5)
		for i := 0; i < vm.Cracks && i < len(lidCracks); i++ {
			p.polyline(scaled(lidCracks[i], 0, 0, 1), colDream, 2)
		}
		p.textMid(lidR, lidR-6, "THE LID", 11, colText)
		p.textMid(lidR, lidR+12, model.Tenths(vm.Dreamer), 14, colDream)
	})
	lid.hit = scaled(round(lidR, lidR, lidR, 16), 0, 0, 1)
	lid.clickable(func() { a.press(vm.Lid.ID) })
	lid.AsControl().SetTooltipText(vm.Lid.Hint)
	a.register(vm.Lid, lid.AsControl(), nil)
	place(design, lid.AsControl(), lidX-lidR, lidY-lidR)

	// Below the wall: the lenses, the stewards' tray, today's event, tonight.
	lenses := hbox(sp1, text("Lens", fsSmall, colDim))
	for _, l := range vm.Lenses {
		add(lenses, a.btn(l, btnStyle{size: fsSmall}))
	}
	add(lenses, gap(sp3, 0), text(vm.TotalText, fsSmall, colGold))
	place(design, lenses.AsControl(), 8, bandY+2)

	tray := vbox(sp1, text("STEWARDS", fsSmall, colDim))
	idle := hbox(sp3)
	n := 0
	for _, s := range vm.Stewards {
		if s.Idle {
			n++
			add(idle, vbox(0, a.token(s.Index, s.Armed, s.Arm, 28), text(s.Name, fsSmall, colText)))
		}
	}
	if n == 0 {
		add(tray, text("All three are posted.", fsSmall, colText), text("Click one on the map to move it.", 11, colDim))
	} else {
		add(tray, idle, text("Drag onto a district, or click", 11, colDim))
	}
	trayBox := sized(panel(tray), 216, 112)
	a.anchor("stewards", place(design, trayBox.AsControl(), 8, bandY+34))

	if ev := vm.Event; ev != nil {
		card := vbox(sp1, hbox(sp2, text("EVENT: "+strings.ToUpper(ev.Title), fsBody, colGold),
			icon("arrow", 12, colGold), icon(districtIconName(ev.District), 14, colGold), text("the "+ev.District.String(), fsSmall, colGold)),
			para(ev.Text, fsSmall, colText, 420))
		if ev.Resolved {
			add(card, para("You chose: "+ev.Result, fsSmall, colDim, 420))
		} else {
			row := hbox(sp2)
			for _, c := range ev.Choices {
				add(row, a.btn(c, btnStyle{size: fsSmall}))
			}
			add(card, row)
		}
		border := colGold
		if ev.Resolved {
			border = colLine
		}
		box := sized(framed(border, card), 448, 112)
		place(design, box.AsControl(), 232, bandY+34)
		// A line from the card to the district it concerns.
		b := districtBounds[ev.District]
		tx, ty := b[0]+b[2]/2, b[1]+b[3]
		pointer := newCanvas(mapW, mapH, fmt.Sprintf("event points at %s", ev.District.Slug()), func(p *painter) {
			if ev.Resolved {
				return
			}
			p.polyline([]Vector2.XY{pt(456, bandY+34), pt(456, bandY-2), pt(tx, bandY-2), pt(tx, ty)}, alpha(colGold, 0.7), 1.5)
			p.circle(tx, ty, 3, colGold)
		})
		place(design, pointer.AsControl(), 0, 0)
	}

	f := vm.Forecast
	head := colGood
	headIcon := "tick"
	if !f.Quiet {
		head, headIcon = colBlood, districtIconName(f.Turns)
	}
	tonight := vbox(2, hbox(sp1, text("TONIGHT", fsSmall, colDim), icon(headIcon, 14, head), text(f.Headline, fsBody, head)))
	for i, c := range f.Chips {
		if i < 2 {
			add(tonight, a.chip(c))
		}
	}
	var parts []string
	for _, p := range f.Parts {
		parts = append(parts, "+"+model.Tenths(p.Tenths))
	}
	add(tonight, text("Dreamer "+strings.Join(parts, " and "), 11, colDream))
	if len(f.Chips) > 2 {
		add(tonight, text(fmt.Sprintf("and %d more in the district", len(f.Chips)-2), 10, colDim))
	}
	border := colLine
	if !f.Quiet {
		border = colBlood
	}
	box := sized(framed(border, tonight), 264, 112)
	describe(box, "tonight "+f.Text)
	a.anchor("tonight", box.AsControl())
	place(design, box.AsControl(), 688, bandY+34)

	return fit(mapW, mapH, design)
}

// The Lid's cracks: one more for every ten points of the Dreamer, always the
// same ones in the same order.
var lidCracks = [][]float64{
	{56, 56, 44, 40, 48, 26, 38, 12},
	{56, 56, 72, 62, 78, 80, 96, 88},
	{56, 56, 40, 66, 26, 64, 12, 76},
	{56, 56, 62, 40, 76, 34, 82, 16},
	{56, 56, 52, 74, 60, 88, 54, 104},
	{44, 40, 30, 38, 18, 44},
	{72, 62, 86, 56, 100, 60},
	{40, 66, 36, 82, 26, 94},
	{62, 40, 58, 24, 66, 8},
	{78, 80, 74, 94, 82, 104},
}

func districtChanged(was, now model.DistrictView) bool {
	if was.Turned != now.Turned || len(was.Posted) != len(now.Posted) || len(was.Buildings) != len(now.Buildings) {
		return true
	}
	for n := range was.Needs {
		if was.Needs[n].Value != now.Needs[n].Value {
			return true
		}
	}
	for b := range was.Buildings {
		if was.Buildings[b].Condition != now.Buildings[b].Condition || was.Buildings[b].Warded != now.Buildings[b].Warded {
			return true
		}
	}
	for i := range was.Posted {
		if was.Posted[i].Steward != now.Posted[i].Steward || was.Posted[i].Plan != now.Posted[i].Plan {
			return true
		}
	}
	return false
}

// nightChanged is what a night can do to a district: turn it, restore it, or
// take or mark one of its people.
func nightChanged(was, now model.DistrictView) bool {
	if was.Turned != now.Turned || len(was.Residents) != len(now.Residents) {
		return true
	}
	for i := range was.Residents {
		if was.Residents[i].Dead != now.Residents[i].Dead || was.Residents[i].Scarred != now.Residents[i].Scarred || was.Residents[i].Exhausted != now.Residents[i].Exhausted {
			return true
		}
	}
	return false
}

func short(name string, n int) string {
	if len(name) <= n {
		return name
	}
	return strings.TrimSpace(name[:n-1]) + "."
}

// drawDistrict draws one district of the map: a region the mouse can hit,
// with its plaque, buildings, key figure, residents, output and stewards.
func (a *App) drawDistrict(d model.DistrictView, lens model.Lens, w, h float64) *Canvas {
	tint := levelCol(d.LensLevel)
	desc := fmt.Sprintf("district %s lens=%s %q level=%d neglect=%d canTurn=%v turned=%v selected=%v tonight=%v needs=%d/%d/%d out=%q",
		d.ID.Slug(), lens.Slug(), d.LensText, d.LensLevel, d.Neglect, d.CanTurn, d.Turned, d.Selected, d.TurnsTonight,
		d.Needs[0].Value, d.Needs[1].Value, d.Needs[2].Value, d.OutputText)
	region := newCanvas(w, h, desc, func(p *painter) {
		if d.Turned {
			// A hollow: the Dreamer's colour, crack lines, nothing lit.
			p.rect(0, 0, p.w, p.h, mix(colBack, colDream, 0.3))
			p.hatch(0, 0, p.w, p.h, 14, alpha(colDream, 0.45))
			p.polyline([]Vector2.XY{pt(p.w*0.2, 0), pt(p.w*0.32, p.h*0.3), pt(p.w*0.24, p.h*0.55), pt(p.w*0.4, p.h)}, colBack, 3)
			p.polyline([]Vector2.XY{pt(p.w, p.h*0.25), pt(p.w*0.7, p.h*0.4), pt(p.w*0.78, p.h*0.7), pt(p.w*0.6, p.h)}, colBack, 3)
			p.frame(1, 1, p.w-2, p.h-2, colDream, 2)
			p.glyph(districtIconName(d.ID), 8, 5, 16, colDream)
			p.text(30, 18, strings.ToUpper(d.Name), fsBody, colText)
			p.text(8, 36, fmt.Sprintf("TURNED, night %d", d.TurnedNight), fsSmall, colDream)
			p.text(8, p.h-24, "makes nothing,", 11, colText)
			p.text(8, p.h-10, "+15 Dreamer each dusk", 11, colText)
		} else {
			p.rect(0, 0, p.w, p.h, mix(colPanel, tint, 0.16))
			if d.CanTurn {
				// 40 is where a district can turn: hatching and a doubled outline say so without colour.
				p.hatch(0, 0, p.w, p.h, 12, alpha(colBlood, 0.22))
				p.frame(5, 5, p.w-10, p.h-10, alpha(colBlood, 0.8), 1)
			}
			p.frame(1, 1, p.w-2, p.h-2, mix(colLine, tint, 0.6), 2)
			p.glyph(districtIconName(d.ID), 8, 5, 16, tint)
			p.text(30, 18, d.Name, fsBody, colText)
			// What the lens says, right-aligned on the plaque.
			if lens == model.LensPeople {
				x := p.w - 8
				for _, part := range []struct {
					icon string
					n    int
					col  Color.RGBA
				}{{"dead", d.Dead, colBlood}, {"exhausted", d.Tired, colWarn}, {"person", d.Working, colText}} {
					s := fmt.Sprint(part.n)
					x -= 10
					p.text(x, 18, s, fsSmall, part.col)
					x -= 14
					p.glyph(part.icon, x, 7, 12, part.col)
					x -= 4
				}
			} else {
				tw := float64(p.font.MoreArgs().GetStringSize(d.LensText, 0, -1, fsSmall, 3, 0, 0).X)
				p.text(p.w-8-tw, 18, d.LensText, fsSmall, tint)
			}
			// Three need bars, each with its need's icon.
			for n, need := range d.Needs {
				x := 8 + float64(n)*60
				nc := needCol(need.Need)
				p.glyph(needIcon(need.Need), x, 24, 10, nc)
				p.rect(x+13, 27, 28, 5, colBack)
				p.rect(x+13, 27, 28*float64(need.Value)/100, 5, levelCol(need.Level))
				// A tick at the line below which a need breeds its family: where
				// the bar ends against it says so without colour.
				p.line(x+13+28*float64(content.T.EnemyNeedBelow)/100, 25, x+13+28*float64(content.T.EnemyNeedBelow)/100, 34, alpha(colText, 0.8), 1)
				if need.Breeds {
					p.frame(x+13, 27, 28, 5, colBlood, 1)
				}
				p.text(x+44, 33, fmt.Sprint(need.Value), 10, colText)
				if need.Focus {
					p.frame(x-2, 22, 60, 14, colGold, 1.5)
				}
			}
			tw := float64(p.font.MoreArgs().GetStringSize(d.OutputText, 0, -1, 11, 3, 0, 0).X)
			p.text(p.w-8-tw, 108, d.OutputText, 11, colGold)
		}
		if d.Selected {
			p.frame(0, 0, p.w, p.h, colGold, 2)
		}
		if d.TurnsTonight {
			p.rect(8, -9, 108, 16, colBlood)
			p.text(13, 3, "TURNS TONIGHT", 11, colText)
		}
	})
	region.clickable(func() { a.press(d.Press.ID) })
	region.AsControl().SetTooltipText(d.Tip)
	anchor := pt(w-10, h-8)
	a.register(d.Press, region.AsControl(), nil).at = &anchor
	// A steward dropped here is posted here.
	region.canDrop = func(data any) bool {
		i, ok := stewardOf(data)
		return ok && d.Drops[i].Enabled
	}
	region.onDrop = func(data any) {
		if i, ok := stewardOf(data); ok {
			a.press(d.Drops[i].ID)
		}
	}
	for i, drop := range d.Drops {
		hit := a.register(drop, region.AsControl(), nil)
		hit.at, hit.dragFrom = &anchor, fmt.Sprintf("steward:%d", i)
	}

	if !d.Turned {
		// Buildings, each in its own spot, drawn by state.
		for i, b := range d.Buildings {
			place(region, a.drawBuilding(d, b).AsControl(), 8+float64(i)*46, 40)
		}
		// The key figure, with the icon of their grievance.
		fig := newCanvas(30, 40, fmt.Sprintf("figure grievance=%d", d.Grievance), func(p *painter) {
			p.glyph("figure", 7, 0, 16, colText)
			p.glyph(needIcon(d.Grievance), 8, 20, 14, needCol(d.Grievance))
		})
		fig.AsControl().SetMouseFilter(Control.MouseFilterPass)
		fig.AsControl().SetTooltipText(fmt.Sprintf("%s %s. Their grievance is %s, the lowest need: it decides what they become at the heart of a hollow.", d.FigureTitle, d.FigureName, d.Grievance))
		place(region, fig.AsControl(), w-40, 42)
	}
	// Residents: full when working, dimmed when exhausted, crossed out when dead.
	for i, r := range d.Residents {
		y := 92.0
		if d.Turned {
			y = 46
		}
		place(region, a.drawResident(r).AsControl(), 8+float64(i)*22, y)
	}
	// Stewards posted here, each with what it will do at day's end.
	for i, p := range d.Posted {
		row := hbox(sp1, a.token(p.Steward, p.Armed, p.Arm, 16), tip(text(p.Plan, 10, colText), p.Name+" will do this at day's end."))
		place(region, row.AsControl(), 8, 114+float64(i)*18)
	}
	return region
}

func stewardOf(data any) (int, bool) {
	s, ok := data.(string)
	if !ok || !strings.HasPrefix(s, "steward:") {
		return 0, false
	}
	var i int
	if _, err := fmt.Sscanf(s, "steward:%d", &i); err != nil || i < 0 || i >= content.NumStewards {
		return 0, false
	}
	return i, true
}

// drawBuilding is a house shape drawn by state: ruined is dark and cracked
// with a hazard badge, kept has a lit window and a safe-room badge, worn is
// in between. A warded building wears a ring. Under it, its condition.
func (a *App) drawBuilding(d model.DistrictView, b model.BuildingView) *Canvas {
	c := newCanvas(44, 50, fmt.Sprintf("building %s %d %s warded=%v focus=%v", b.Name, b.Condition, b.State(), b.Warded, b.Focus), func(p *painter) {
		house := []Vector2.XY{pt(8, 30), pt(8, 13), pt(20, 3), pt(32, 13), pt(32, 30)}
		switch {
		case b.Ruined:
			p.poly(house, colBack)
			p.polyline(append(house, house[0]), colBlood, 1.5)
			p.polyline([]Vector2.XY{pt(22, 5), pt(17, 14), pt(23, 20), pt(18, 30)}, colBlood, 1.5)
			p.glyph("room-hazard", 30, 0, 12, colWarn)
		case b.Kept:
			p.poly(house, mix(colStone, colText, 0.25))
			p.rect(16, 16, 8, 8, colGold)
			p.glyph("room-haven", 30, 0, 12, colGood)
		default:
			p.poly(house, colStone)
			p.rect(17, 18, 6, 6, colBack)
		}
		if b.Warded {
			p.ring(20, 18, 19, colUpkeep, 1.5)
		}
		col := colWarn
		switch {
		case b.Ruined:
			col = colBlood
		case b.Kept:
			col = colGood
		}
		p.rect(5, 33, 30, 4, colBack)
		p.rect(5, 33, 30*float64(b.Condition)/100, 4, col)
		p.text(2, 47, short(b.Name, 8), 10, colDim)
		if b.Focus {
			p.frame(0, 0, p.w-2, p.h, colGold, 1.5)
		}
	})
	c.clickable(func() { a.press(b.Inspect.ID) })
	c.AsControl().SetTooltipText(b.Tip)
	a.register(b.Inspect, c.AsControl(), nil)
	return c
}

func (a *App) drawResident(r model.ResidentView) *Canvas {
	c := newCanvas(20, 20, fmt.Sprintf("resident %d %s scarred=%v job=%d", r.ID, r.Status(), r.Scarred, r.Job), func(p *painter) {
		col := colText
		switch {
		case r.Dead:
			col = alpha(colDim, 0.5)
		case r.Exhausted:
			col = colDim
		}
		p.glyph("person", 0, 0, 16, col)
		p.glyph(jobIcon(r.Job), 10, 10, 10, colGold)
		switch {
		case r.Dead:
			p.line(1, 1, 16, 17, colBlood, 2)
			p.line(16, 1, 1, 17, colBlood, 2)
		case r.Exhausted:
			p.glyph("exhausted", 11, -2, 8, colWarn)
		}
		if r.Scarred && !r.Dead {
			p.line(0, 9, 5, 4, colBlood, 1.5)
		}
	})
	c.clickable(func() { a.press(r.Inspect.ID) })
	c.AsControl().SetTooltipText(r.Tip)
	a.register(r.Inspect, c.AsControl(), nil)
	return c
}

// token is a steward: a disc that can be clicked to arm it, or dragged onto a
// district.
func (a *App) token(index int, armed bool, arm model.Action, size float64) *Canvas {
	letter := int(size * 0.62)
	c := newCanvas(size, size, fmt.Sprintf("steward token %d armed=%v", index, armed), func(p *painter) {
		p.circle(p.w/2, p.h/2, p.w/2, colGold)
		if armed {
			p.ring(p.w/2, p.h/2, p.w/2+2, colText, 2)
		}
		// The steward's initial tells the three apart.
		p.textMid(p.w/2, p.h*0.5+float64(letter)*0.36, content.StewardNames[index][8:9], letter, colBack)
	})
	c.clickable(func() { a.press(arm.ID) })
	c.AsControl().SetSizeFlagsHorizontal(Control.SizeShrinkBegin)
	c.AsControl().SetSizeFlagsVertical(Control.SizeShrinkCenter)
	c.AsControl().SetTooltipText(arm.Tip())
	c.drag = func() (any, node) {
		ghost := ColorRect.New()
		ghost.SetColor(alpha(colGold, 0.8))
		ghost.AsControl().SetCustomMinimumSize(pt(20, 20))
		return fmt.Sprintf("steward:%d", index), ghost
	}
	a.register(arm, c.AsControl(), nil)
	return c
}

// chip draws a cause: its icon, in its need's colour, and its own words.
// Clicking it leads to the piece of the city it names.
func (a *App) chip(c model.Chip) node {
	st := btnStyle{size: 11, icon: districtIconName(c.District), iconCol: colDim}
	switch {
	case c.Need.Valid():
		st.icon, st.iconCol = needIcon(c.Need), needCol(c.Need)
	case c.Building >= 0 && c.Value < content.T.RuinThreshold:
		st.icon, st.iconCol = "ruin", colBlood
	case c.Building >= 0 && c.Value >= content.T.HavenThreshold:
		st.icon, st.iconCol = "lit", colGold
	case c.Building >= 0:
		st.icon = "room-haven"
	}
	return a.btn(c.Go, st)
}

// flow is a row that wraps.
func flow(sep int, kids ...node) HFlowContainer.Instance {
	f := HFlowContainer.New()
	f.AsControl().AddThemeConstantOverride("h_separation", sep)
	f.AsControl().AddThemeConstantOverride("v_separation", sep)
	add(f, kids...)
	return f
}
