package game

import (
	"fmt"
	"math"
	"strings"

	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/ScrollContainer"
	"graphics.gd/variant/Color"
	"graphics.gd/variant/Object"
	"graphics.gd/variant/Vector2"

	"hollowward/game/model"
	"hollowward/internal/content"
	"hollowward/internal/sim"
)

// card is a panel that is also a button: an action drawn as whatever is put
// inside it. on gives it a gold border.
func (a *App) card(act model.Action, w, h float64, border Color.RGBA, kids ...node) node {
	b := Button.New()
	b.AsControl().SetFocusMode(Control.FocusNone)
	b.AsControl().SetTooltipText(act.Tip())
	describe(b, fmt.Sprintf("card %s enabled=%v on=%v", act.ID, act.Enabled, act.On))
	bg := colPanel
	if act.On {
		bg = colPanelHi
	}
	b.AsControl().AddThemeStyleboxOverride("normal", flat(bg, border, 2, 0).AsStyleBox())
	if !act.Enabled {
		b.AsControl().AddThemeStyleboxOverride("hover", flat(bg, border, 2, 0).AsStyleBox())
		b.AsControl().AddThemeStyleboxOverride("pressed", flat(bg, border, 2, 0).AsStyleBox())
	} else {
		b.AsControl().SetMouseDefaultCursorShape(Control.CursorPointingHand)
	}
	id := act.ID
	a.register(act, b.AsControl(), nil)
	if !a.dry {
		b.AsBaseButton().OnPressed(func() { a.press(id) })
	}
	inner := margin(sp2-2, vbox(1, kids...))
	quiet(inner)
	box := panel(b, inner)
	box.AsControl().AddThemeStyleboxOverride("panel", flat(Color.RGBA{}, Color.RGBA{}, 0, 0).AsStyleBox())
	box.AsControl().SetCustomMinimumSize(pt(w, h))
	return box
}

// --- Dusk ---

// drawDusk draws the dusk stage: the village as night falls, what the
// Dreamer said and why it rose, and the party picker.
func (a *App) drawDusk(d model.Dusk) node {
	design := Control.New()
	const k = 0.6 // the village, smaller
	dusk := mix(colBack, colWater, 0.45)
	ground := newCanvas(mapW*k, bandY*k+8, "dusk ground", func(p *painter) {
		p.rect(0, 0, p.w, p.h, dusk)
		p.rect(0, 0, 84*k, p.h, mix(colWater, colBack, 0.3))
		p.frame(wallL*k, wallT*k, (wallR-wallL)*k, (wallB-wallT)*k, colStone, 3)
		p.circle(lidX*k, lidY*k, lidR*k, colStone)
		p.circle(lidX*k, lidY*k, lidR*k-4, mix(colBack, colDream, 0.3+0.5*float64(d.After)/1000))
		for i := 0; i < d.Cracks && i < len(lidCracks); i++ {
			p.polyline(scaled(lidCracks[i], lidX*k-lidR*k, lidY*k-lidR*k, k), colDream, 1.5)
		}
	})
	place(design, ground.AsControl(), 0, 0)
	for _, dv := range d.Districts {
		b := districtBounds[dv.ID]
		w, h := b[2]*k, b[3]*k
		desc := fmt.Sprintf("dusk district %s open=%v just=%v chosen=%v", dv.ID.Slug(), dv.Open, dv.JustTurned, dv.Chosen)
		shade := 0.0
		if dv.Open {
			shade = 1
		}
		region := newCanvas(w, h, desc, nil)
		region.paint = func(p *painter) {
			p.rect(0, 0, p.w, p.h, mix(mix(colPanel, dusk, 0.5), mix(colBack, colDream, 0.4), shade))
			if dv.Open {
				p.hatch(0, 0, p.w, p.h, 9, alpha(colDream, 0.5*shade))
			}
			border, width := colLine, 1.5
			switch {
			case dv.Chosen:
				border, width = colGold, 3
			case dv.Open:
				border = colDream
			}
			p.frame(1, 1, p.w-2, p.h-2, border, width)
			p.glyph(districtIconName(dv.ID), 6, 5, 14, colText)
			p.text(24, 17, dv.Name, fsSmall, colText)
			switch {
			case dv.JustTurned:
				p.text(6, 34, "TURNED TONIGHT", 10, colDream)
			case dv.Open:
				p.text(6, 34, fmt.Sprintf("turned night %d", dv.Night), 10, colDream)
			}
			if dv.Chosen {
				p.text(6, 50, "the party goes here", 10, colGold)
			} else if dv.Open {
				p.text(6, 50, "click to choose", 10, colDim)
			}
		}
		if dv.Open {
			region.clickable(func() { a.press(dv.Pick.ID) })
			region.AsControl().SetTooltipText(dv.Pick.Tip())
			a.register(dv.Pick, region.AsControl(), nil)
		}
		if dv.JustTurned {
			// The turning: the district darkens into a hollow.
			a.glide(region, fmt.Sprintf("turning:%s:%d", dv.ID.Slug(), dv.Night), 1, func(v float64) {
				shade = v
				region.AsCanvasItem().QueueRedraw()
			})
		}
		place(design, region.AsControl(), b[0]*k, b[1]*k)
	}
	// The Dreamer's line, large, over the Lid.
	line := heading("“"+d.Line+"”", fsHead, colText)
	line.SetHorizontalAlignment(1)
	line.AsControl().SetCustomMinimumSize(pt(mapW*k-40, 0))
	line.SetAutowrapMode(3)
	line.AsControl().SetMouseFilter(Control.MouseFilterIgnore)
	back := framed(colDream, line)
	back.AsControl().SetMouseFilter(Control.MouseFilterIgnore)
	back.AsControl().AddThemeStyleboxOverride("panel", flat(alpha(colBack, 0.82), colDream, 1, 6).AsStyleBox())
	place(design, back.AsControl(), 14, bandY*k-34)

	// Why it rose, in labelled parts.
	rise := vbox(sp1, hbox(sp1, icon("dreamer", 16, colDream), text("THE DREAMER RISES", fsSmall, colDream)))
	for _, p := range d.Parts {
		add(rise, hbox(sp2, sized(text("+"+model.Tenths(p.Tenths), fsLead, colDream), 54, 0), para(p.Text, fsSmall, colText, 250)))
	}
	add(rise, a.bar(meterSpec{name: "dusk-dreamer", value: float64(d.After), top: 1000, col: colDream, w: 320, h: 12, ticks: 100, limit: true}),
		text(fmt.Sprintf("%s  to  %s  of 100", model.Tenths(d.Before), model.Tenths(d.After)), fsBody, colText))
	if !a.dry {
		a.was["dusk-dreamer"] = float64(d.After)
	}
	if d.Quiet {
		add(rise, text("A quiet night: nothing turned.", fsSmall, colGood))
	} else {
		add(rise, hbox(sp1, icon(districtIconName(d.Turned), 14, colBlood), text(fmt.Sprintf("The %s turned at Neglect %d", d.Turned, d.Neglect), fsSmall, colBlood)))
		for i, c := range d.Chips {
			if i < 3 {
				add(rise, a.chip(c))
			}
		}
	}
	a.anchor("rise", place(design, sized(panel(rise), 356, 282).AsControl(), mapW*k+16, 0))

	// The party: four slots, then every living citizen as a card.
	slots := hbox(sp2, text("PARTY", fsSmall, colDim))
	for i := 0; i < d.Max; i++ {
		name, col := "empty", colDim
		if i < len(d.Slots) {
			name, col = d.Slots[i], colGold
		}
		add(slots, framed(col, text(fmt.Sprintf("%d  %s", i+1, name), fsSmall, col)))
	}
	add(slots, text(fmt.Sprintf("%d of %d. Click a card to add or remove.", len(d.Slots), d.Max), fsSmall, colDim))
	a.anchor("party", place(design, slots.AsControl(), 8, 292))

	cards := grid(5, sp1)
	for _, c := range d.Cards {
		add(cards, a.partyCard(c))
	}
	sc := ScrollContainer.New()
	sc.SetHorizontalScrollMode(ScrollContainer.ScrollModeDisabled)
	add(sc, cards)
	sc.AsControl().SetSize(pt(mapW-8, 270))
	a.keepScroll("dusk-cards", sc)
	place(design, sc.AsControl(), 8, 326)
	return fit(mapW, mapH, design)
}

func statsLine(c model.CitizenCard) string {
	return fmt.Sprintf("HP %d/%d  Atk %d  Grd %d  Spd %d", c.HP, c.MaxHP, c.Attack, c.Guard, c.Speed)
}

func (a *App) partyCard(c model.PartyCard) node {
	border, name := colLine, colText
	if c.Picked {
		border, name = colGold, colGold
	}
	if !c.Toggle.Enabled {
		name = colDim
	}
	head := hbox(sp1, icon(jobIcon(c.Job), 14, name), text(c.Name, fsBody, name))
	if c.Picked {
		add(head, icon("tick", 12, colGold))
	}
	if c.Exhausted {
		add(head, icon("exhausted", 10, colWarn))
	}
	marks := strings.Join(c.Traits, ", ")
	for _, sc := range c.Scars {
		marks += ", scar: " + sc
	}
	return a.card(c.Toggle, 184, 124, border,
		head,
		hbox(sp1, icon(districtIconName(c.Home), 10, colDim), text(c.JobName+", "+c.Home.String(), 10, colDim)),
		text(statsLine(c.CitizenCard), 11, colText),
		text(c.Ability, 11, colText),
		text(marks, 10, colDim),
		para(c.Tomorrow, 10, colWarn, 168))
}

// --- The hollow map ---

func roomCol(r model.RoomView) Color.RGBA {
	switch r.Kind {
	case sim.RoomHeart:
		return colBlood
	case sim.RoomHazard:
		return colWarn
	case sim.RoomHaven:
		return colGood
	}
	return colStone
}

// drawMap draws the hollow as a dungeon graph: one column per depth, the way
// in on the left and the heart on the right.
func (a *App) drawMap(m model.HollowMap) node {
	design := Control.New()
	place(design, heading(fmt.Sprintf("THE HOLLOW OF THE %s", strings.ToUpper(m.District.String())), fsHead, colDream).AsControl(), 12, 6)
	place(design, hbox(sp1, text("shallow", fsSmall, colDim), icon("arrow", 12, colDim), text("the heart", fsSmall, colBlood)).AsControl(), 780, 12)

	pos := make([]Vector2.XY, len(m.Rooms))
	for i, r := range m.Rooms {
		x := 70 + float64(r.Depth)*820/math.Max(float64(m.MaxDepth), 1)
		y := 70 + float64(r.Row+1)*330/float64(r.Rows+1)
		pos[i] = pt(x, y)
	}
	edges := newCanvas(mapW, 440, fmt.Sprintf("edges here=%d", m.Here), func(p *painter) {
		for i, r := range m.Rooms {
			for _, x := range r.Exits {
				col, width := colLine, 2.0
				if r.Here {
					col, width = colGold, 3
				}
				p.line(float64(pos[i].X), float64(pos[i].Y), float64(pos[x].X), float64(pos[x].Y), col, width)
			}
		}
	})
	place(design, edges.AsControl(), 0, 0)

	for i, r := range m.Rooms {
		size := 44.0
		if r.Kind == sim.RoomHeart {
			size = 64 // the heart is unmistakable
		}
		col := roomCol(r)
		desc := fmt.Sprintf("room %d %s here=%v reach=%v cleared=%v visited=%v", r.ID, r.Kind, r.Here, r.Reachable, r.Cleared, r.Visited)
		node := newCanvas(size, size, desc, func(p *painter) {
			c := col
			if r.Cleared && !r.Here {
				c = alpha(col, 0.4) // cleared rooms are dimmed
			}
			half := p.w / 2
			switch r.Kind { // each kind of room has its own shape
			case sim.RoomHazard:
				p.poly([]Vector2.XY{pt(half, 0), pt(p.w, half), pt(half, p.h), pt(0, half)}, c)
			case sim.RoomHaven:
				p.circle(half, half, half, c)
			case sim.RoomHeart:
				p.poly(scaled(glyphs["intent-special"].fill[0], 0, 0, p.w/24), c)
			default:
				p.rect(3, 3, p.w-6, p.h-6, c)
			}
			p.glyph("room-"+string(r.Kind), half-10, half-10, 20, colBack)
			if r.Reachable {
				p.ring(half, half, half+3, colGold, 2.5) // lit: a way deeper
			}
			if r.Here {
				p.ring(half, half, half+6, colText, 2)
			}
			if r.Cleared && !r.Here {
				p.glyph("tick", p.w-12, -2, 12, colGood)
			}
		})
		node.clickable(func() { a.press(r.Press.ID) })
		node.AsControl().SetTooltipText(r.Tip)
		a.register(r.Press, node.AsControl(), nil)
		place(design, node.AsControl(), float64(pos[i].X)-size/2, float64(pos[i].Y)-size/2)
		if r.Reachable {
			a.anchor("room", node.AsControl())
		}
		nameCol := colDim
		switch {
		case r.Here:
			nameCol = colText
		case r.Reachable:
			nameCol = colGold
		}
		label := para(r.Name, 11, nameCol, 116)
		label.SetHorizontalAlignment(1)
		label.AsControl().SetMouseFilter(Control.MouseFilterIgnore)
		place(design, label.AsControl(), float64(pos[i].X)-58, float64(pos[i].Y)+size/2+6)
		if r.Here {
			tag := hbox(2, icon("here", 10, colText), text("THE PARTY", 10, colText))
			quiet(tag)
			place(design, tag.AsControl(), float64(pos[i].X)-34, float64(pos[i].Y)-size/2-22)
		}
	}
	legend := hbox(sp3)
	for _, k := range []sim.RoomKind{sim.RoomEntry, sim.RoomFight, sim.RoomHazard, sim.RoomHaven, sim.RoomHeart} {
		add(legend, hbox(sp1, icon("room-"+string(k), 12, colDim), text(model.KindWord(k), 11, colDim)))
	}
	add(legend, text("A gold ring marks a way deeper. Ticked rooms are cleared.", 11, colDim))
	place(design, legend.AsControl(), 12, 442)

	strip := hbox(sp2)
	for _, pm := range m.Party {
		add(strip, a.memberCard(pm, 226))
	}
	place(design, strip.AsControl(), 12, 470)
	return fit(mapW, mapH, design)
}

// memberCard is a citizen in the party: HP as a bar and a number, and what
// has happened to them as icons and words.
func (a *App) memberCard(m model.MemberView, w float64) node {
	border, name := colLine, colText
	switch {
	case m.Downed:
		border, name = colBlood, colBlood
	case m.Acting:
		border, name = colGold, colGold
	}
	head := hbox(sp1, icon(jobIcon(m.Job), 14, name), text(m.Name, fsBody, name), text(strings.ToLower(m.JobName), 11, colDim))
	if m.Acting {
		add(head, icon("here", 10, colGold), text("acting", 10, colGold))
	}
	if m.Downed {
		add(head, icon("downed", 14, colBlood))
	}
	hp := hbox(sp1, text("HP", 11, colDim), a.bar(meterSpec{name: fmt.Sprintf("hp:%d", m.ID), value: float64(m.HP), top: float64(m.MaxHP), col: colGood, w: 80, h: 8}),
		text(fmt.Sprintf("%d/%d", m.HP, m.MaxHP), 11, colText))
	status := strings.Join(m.Status, ", ")
	if status == "" {
		status = m.Ability + " ready"
	}
	status = fmt.Sprintf("Atk %d Grd %d Spd %d. %s", m.Attack, m.Guard, m.Speed, model.Capital(status))
	statusCol := colDim
	if m.Downed {
		statusCol = colBlood
	}
	kids := []node{head, hp, para(status, 10, statusCol, int(w)-20)}
	if m.Target.ID != "" {
		aim := m.Aim
		if !m.Target.Enabled {
			aim = m.Target.Reason
		}
		kids = append(kids, para(aim, 10, colGold, int(w)-20))
		card := a.card(m.Target, w, 84, colGold, kids...)
		if m.Downed {
			a.anchorNode("downed", card)
		}
		return card
	}
	box := framed(border, vbox(1, kids...))
	if m.Downed {
		a.anchor("downed", box.AsControl())
	}
	box.AsControl().SetCustomMinimumSize(pt(w, 84))
	tip(box, m.Tip)
	describe(box, fmt.Sprintf("member %d acting=%v downed=%v", m.ID, m.Acting, m.Downed))
	return box
}

// --- Combat ---

// drawCombat draws the fight: the order of play across the top, the party
// on the left, the enemies on the right with what each will do.
func (a *App) drawCombat(c model.Combat) node {
	design := Control.New()
	place(design, heading(strings.ToUpper(c.Room), fsHead, colBlood).AsControl(), 12, 4)
	place(design, text(fmt.Sprintf("in the hollow of the %s", c.Hollow), fsSmall, colDim).AsControl(), 12, 30)
	round := heading(fmt.Sprintf("ROUND %d OF %d", c.Round, c.Cap), fsHead, colText)
	place(design, round.AsControl(), 780, 4)

	// The initiative track: this round, fastest first.
	track := hbox(sp1, text("THIS ROUND", 10, colDim))
	for _, s := range c.Order {
		ic := "person"
		if s.Enemy {
			ic = "room-fight"
		}
		col, border, note := colText, colLine, ""
		switch {
		case s.Out:
			col, note = colDim, "down"
		case s.Done:
			col, note = colDim, "done"
		case s.Now:
			col, border, note = colGold, colGold, "now"
		}
		cell := hbox(2, icon(ic, 12, col), text(s.Name, 11, col))
		if note != "" {
			add(cell, text(note, 9, col))
		}
		box := framed(border, cell)
		box.AsControl().AddThemeStyleboxOverride("panel", flat(colPanel, border, 1, 3).AsStyleBox())
		describe(box, fmt.Sprintf("slot %s enemy=%v done=%v now=%v out=%v", s.Name, s.Enemy, s.Done, s.Now, s.Out))
		add(track, box)
	}
	tip(track, "Who acts in what order this round: fastest first, citizens before enemies on a tie. The hooked and the shoved go last.")
	place(design, track.AsControl(), 12, 52)

	// The party, on the left.
	party := vbox(sp1)
	for _, m := range c.Party {
		add(party, a.memberCard(m, 292))
	}
	place(design, party.AsControl(), 12, 92)

	// The enemies, on the right.
	for i, e := range c.Enemies {
		x := 320 + float64(i%2)*318
		y := 92 + float64(i/2)*236
		place(design, a.enemyCard(e).AsControl(), x, y)
	}
	return fit(mapW, mapH, design)
}

func targetText(it model.IntentView) string {
	if it.Target == "" {
		return ""
	}
	return " at " + it.Target
}

// enemyCard draws one enemy. Its intents are the largest thing on it: what
// it does next, and after that, each with an icon, a name and a target.
func (a *App) enemyCard(e model.EnemyView) Control.Instance {
	const w, h = 310.0, 228.0
	col := needCol(content.NeedOf(e.Family))
	if e.Dead {
		box := framed(colLine, hbox(sp1, icon("dead", 14, colDim), text(e.Name+": dead", fsBody, colDim)))
		box.AsControl().SetCustomMinimumSize(pt(w, 40))
		describe(box, "enemy dead "+e.Name)
		return box.AsControl()
	}
	intents := vbox(2)
	for i, it := range e.Intents {
		ic, size := colWarn, fsLead
		if i > 0 {
			ic, size = colDim, fsBody
		}
		row := hbox(sp1, sized(text(strings.ToUpper(it.When), 10, colDim), 34, 0), icon("intent-"+it.Class, float64(size)+4, ic), text(it.Label+targetText(it), size, ic))
		tip(row, it.Text)
		add(intents, row)
	}
	a.anchor("intent", intents.AsControl())
	// The body: a shape sized by kind, in its family's colour. The boss is clearly larger.
	size := 30.0 + 12*float64(e.Tier)
	body := newCanvas(84, 84, fmt.Sprintf("enemy %d tier=%d boss=%v family=%d", e.Index, e.Tier, e.Boss, e.Family), func(p *painter) {
		cx, cy := p.w/2, p.h/2
		if e.Boss {
			p.poly(scaled(glyphs["intent-special"].fill[0], cx-size/2, cy-size/2, size/24), col)
			p.glyph("figure", cx-10, cy-10, 20, colBack)
		} else {
			p.poly(scaled(round(cx, cy, size/2, 3+2*e.Tier), 0, 0, 1), col)
			p.glyph(familyIcon(e.Family), cx-8, cy-8, 16, colBack)
		}
	})
	stats := vbox(2, text(e.Name, fsLead, colText),
		hbox(sp1, text("HP", 11, colDim), a.bar(meterSpec{name: fmt.Sprintf("foe:%s:%d", e.Name, e.Index), value: float64(e.HP), top: float64(e.MaxHP), col: colBlood, w: 110, h: 9}), text(fmt.Sprintf("%d/%d", e.HP, e.MaxHP), 11, colText)),
		text(fmt.Sprintf("Atk %d  Grd %d  Spd %d", e.Attack, e.Guard, e.Speed), 10, colDim))
	if len(e.Status) > 0 {
		add(stats, text(strings.Join(e.Status, ", "), 10, colGood))
	}
	kids := []node{intents, hbox(sp2, body, stats), para("Why it exists: "+e.Chip.Text+".", 10, colDim, int(w)-24)}
	border := colLine
	if e.Aimed {
		kids = append([]node{hbox(sp1, icon("here", 10, colGold), text("TARGET (Space)", 10, colGold))}, kids...)
	}
	if strings.HasPrefix(e.Press.ID, "act:") {
		border = colGold
		aim := e.Aim
		if !e.Press.Enabled {
			aim = e.Press.Reason
		}
		kids = append(kids, text(aim, fsSmall, colGold))
	}
	box := a.card(e.Press, w, h, border, kids...)
	out, _ := Object.As[Control.Instance](box.AsNode())
	return out
}
