package game

import (
	"fmt"
	"strings"

	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/ScrollContainer"

	"hollowward/game/model"
	"hollowward/internal/content"
)

// drawInspector draws the right-hand panel: short titled sections of rows.
func (a *App) drawInspector(in model.Inspector) node {
	head := hbox(sp2)
	if in.Icon != "" {
		add(head, icon(in.Icon, 22, colGold))
	}
	add(head, vbox(0, heading(strings.ToUpper(in.Title), fsHead, colText), text(in.Sub, fsSmall, colDim)))
	body := vbox(sp3, head)
	for _, sec := range in.Sections {
		box := vbox(sp1)
		title := hbox(sp2, text(strings.ToUpper(sec.Title), fsSmall, colGold))
		if sec.Note != "" {
			add(title, text(sec.Note, 11, colDim))
		}
		add(box, title)
		for _, r := range sec.Rows {
			add(box, a.drawRow(r))
		}
		add(body, box)
	}
	sc := ScrollContainer.New()
	sc.SetHorizontalScrollMode(ScrollContainer.ScrollModeDisabled)
	growV(grow(sc))
	add(sc, grow(body))
	a.keepScroll("inspector:"+in.Title, sc)
	a.anchor("inspector", sc.AsControl())
	return sc
}

const rowW = 282

func (a *App) drawRow(r model.Row) node {
	col := colText
	if r.Dim {
		col = colDim
	}
	line := hbox(sp1)
	if r.Icon != "" {
		ic := col
		switch {
		case r.Need.Valid():
			ic = needCol(r.Need)
		case r.Graded:
			ic = levelCol(r.Level)
		}
		add(line, icon(r.Icon, 14, ic))
	}
	valueCol := col
	if r.Graded {
		valueCol = levelCol(r.Level)
	}
	wide := r.Bar == nil && r.Value == ""
	switch {
	case r.Text != "" && wide:
		add(line, para(r.Text, 13, col, rowW-20))
	case r.Text != "":
		add(line, sized(text(r.Text, 13, col), 104, 0))
	}
	if r.Bar != nil {
		bc := levelCol(r.Bar.Level)
		if r.Bar.Need.Valid() {
			bc = needCol(r.Bar.Need)
		}
		add(line, a.bar(meterSpec{value: float64(r.Bar.Value), top: float64(r.Bar.Top), col: bc, w: 64, h: 8}))
	}
	if r.Value != "" {
		add(line, text(r.Value, 13, valueCol))
	}
	if r.Chip != nil && r.Text == "" {
		add(line, a.chip(*r.Chip))
	}
	box := vbox(1, line)
	if r.Chip != nil && r.Text != "" {
		add(box, hbox(0, gap(sp3, 0), a.chip(*r.Chip)))
	}
	if r.Note != "" {
		add(box, para(r.Note, 11, colDim, rowW))
	}
	if len(r.Actions) > 0 {
		acts := flow(sp1)
		for _, act := range r.Actions {
			add(acts, a.btn(act, btnStyle{size: fsSmall}))
		}
		add(box, acts)
	}
	if r.Focus {
		return framed(colGold, box)
	}
	return box
}

// drawBar draws the action bar: what can be done on the left, the forecast
// and the one thing to do next on the right.
func (a *App) drawBar(bar model.ActionBar) node {
	left := grow(flow(sp1))
	if bar.Note != "" {
		add(left, text(strings.ToUpper(bar.Note)+" ", 11, colDim))
	}
	for _, act := range bar.Actions {
		add(left, a.btn(act, btnStyle{size: fsSmall}))
	}
	for _, act := range bar.Extra {
		b := a.btn(act, btnStyle{size: fsSmall, icon: "upkeep", iconCol: colGold})
		a.anchorNode(act.ID, b) // the Workshop button: a note can point at it
		add(left, b)
	}
	a.anchor("decrees", left.AsControl())
	out := hbox(sp3, left)
	if bar.Forecast != "" {
		col := colText
		if bar.Warn {
			col = colWarn
		}
		note := para(bar.Forecast, fsSmall, col, 330)
		note.SetHorizontalAlignment(2)
		add(out, note)
	}
	for _, act := range bar.Second {
		add(out, a.btn(act, btnStyle{size: fsBody}))
	}
	if bar.Primary.ID != "" {
		add(out, a.btn(bar.Primary, btnStyle{primary: true, size: fsLead, minW: 150}))
		a.bindKey("Space", bar.Primary.ID)
	}
	return out
}

// drawWorkshop draws the Workshop drawer. Each chain is pillar 3 as a
// picture: starve a need, meet its family, take its material, make something.
func (a *App) drawWorkshop(w model.Workshop) node {
	body := vbox(sp3,
		hbox(sp3, heading("WORKSHOP", fsHead, colGold), spacer(), a.btn(w.Close, btnStyle{size: fsSmall})),
		para("Made from what the hollows drop. Read each chain left to right: starve a need, meet the family it breeds, take what that family drops. Upgrades last this tenure.", fsSmall, colDim, 500))
	arrow := func() node { return icon("arrow", 14, colDim) }
	for _, c := range w.Chains {
		box := vbox(sp1)
		for i, n := range c.Needs {
			f := content.FamilyOf(n)
			col := needCol(n)
			chain := hbox(sp2, icon(needIcon(n), 18, col), text("Starve "+n.String(), fsBody, col), arrow(),
				icon(familyIcon(f), 18, col), text(f.String(), fsBody, col), arrow(),
				icon(materialIcon(f), 18, col), text(fmt.Sprintf("%s (you hold %d)", f.Material(), c.Held[i]), fsBody, col))
			if i+1 < len(c.Needs) {
				add(chain, text("and", fsSmall, colDim))
			}
			describe(chain, fmt.Sprintf("chain %v held %d", n, c.Held[i]))
			add(box, chain)
		}
		for _, u := range c.Upgrades {
			row := hbox(sp2, gap(sp4, 0), arrow(), sized(text(u.Name, fsBody, colText), 150, 0))
			switch {
			case u.Ward:
				cost := hbox(sp1)
				for f, v := range u.Cost {
					if v > 0 {
						add(cost, icon(materialIcon(content.Family(f)), 14, needCol(content.Need(f))), text(fmt.Sprint(v), fsSmall, colText))
					}
				}
				add(row, sized(cost, 96, 0), para("Bought on a building: open a district and use Ward.", 11, colDim, 230))
			case u.Owned:
				add(row, sized(hbox(sp1, icon("tick", 14, colGood), text("made", fsSmall, colGood)), 96, 0), para(u.Text, 11, colDim, 230))
			default:
				add(row, sized(hbox(0, a.btn(u.Make, btnStyle{size: fsSmall})), 96, 0), para(u.Text, 11, colDim, 230))
			}
			add(box, row)
		}
		add(body, box)
	}
	sheet := framed(colGold, body)
	sheet.AsControl().SetCustomMinimumSize(pt(560, 0))
	sheet.AsControl().SetSizeFlagsHorizontal(Control.SizeShrinkEnd)
	sheet.AsControl().SetSizeFlagsVertical(Control.SizeShrinkCenter)
	wrap := margin(sp3, sheet)
	wrap.AsControl().AddThemeConstantOverride("margin_top", topBarH+sp3)
	wrap.AsControl().AddThemeConstantOverride("margin_bottom", actionBarH+sp3)
	wrap.AsControl().AddThemeConstantOverride("margin_right", inspectorW/2)
	wrap.AsControl().SetMouseFilter(Control.MouseFilterIgnore)
	return wrap
}
