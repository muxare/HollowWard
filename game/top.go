package game

import (
	"fmt"

	"graphics.gd/classdb/Control"

	"hollowward/game/model"
	"hollowward/internal/content"
)

// drawTop draws the top bar: the loop ribbon, the tenure track, the Dreamer
// meter, the stores and the Ledger button.
func (a *App) drawTop(vm model.TopBar) node {
	// The loop: four steps, the current one lit and marked.
	ribbon := hbox(sp1)
	for i, name := range model.LoopNames {
		if i > 0 {
			add(ribbon, icon("arrow", 10, colLine))
		}
		if i == vm.Loop {
			add(ribbon, icon("here", 10, colGold), text(name, fsBody, colGold))
		} else {
			add(ribbon, text(name, fsBody, colDim))
		}
	}
	describe(ribbon, "loop "+model.LoopNames[vm.Loop])
	tip(ribbon, "The loop: run the city by day; at dusk a district may turn; by night a party enters its hollow; at dawn you count the cost.")

	// The tenure: one pip a night.
	track := hbox(2)
	for _, p := range vm.Track {
		track.AsNode().AddChild(a.pip(p).AsNode())
	}
	add(track, gap(sp1, 0), text(fmt.Sprintf("night %d of %d", vm.Night, vm.Nights), fsSmall, colDim))
	left := vbox(2, ribbon, track)

	// The Dreamer.
	label := hbox(sp2, icon("dreamer", 16, colDream),
		text(fmt.Sprintf("The Dreamer  %s / %d", model.Tenths(vm.Dreamer), vm.DreamerMax/10), fsBody, colDream))
	if vm.Ghost > 0 {
		add(label, text(fmt.Sprintf("tonight +%s", model.Tenths(vm.Ghost)), fsSmall, colText))
	}
	meter := a.bar(meterSpec{name: "dreamer", value: float64(vm.Dreamer), top: float64(vm.DreamerMax), ghost: float64(vm.Ghost),
		col: colDream, w: 200, h: 14, ticks: 100, limit: true, expand: true})
	meter.AsControl().SetMouseFilter(Control.MouseFilterPass)
	dream := grow(vbox(sp1, label, meter))
	tip(dream, vm.DreamerTip)
	dream.AsControl().SetSizeFlagsStretchRatio(1)

	// The stores.
	res := hbox(sp3)
	for r := content.Resource(0); r < content.NumResources; r++ {
		add(res, hbox(sp1, icon(resourceIcon(r), 14, colText), text(fmt.Sprintf("%s %d", r, vm.Stores[r]), fsBody, colText)))
	}
	tip(res, "Districts make these each day, by how many residents are working and how well the district's needs are met.\nThey pay for decrees and for some answers to events.")
	mats := hbox(sp3)
	for f := content.Family(0); f < content.NumFamilies; f++ {
		add(mats, hbox(sp1, icon(materialIcon(f), 14, needCol(content.NeedOf(f))), text(fmt.Sprintf("%s %d", f.Material(), vm.Materials[f]), fsSmall, needCol(content.NeedOf(f)))))
	}
	tip(mats, "Dropped in the hollows: hungerbone by Hunger (bred by low Supply), ash-masks by Riot (low Order), blackcap by Rot (low Upkeep).\nThey buy upgrades. To get more of one, let its need fall.")
	stores := vbox(sp1, res, mats)

	led := vm.Ledger
	if vm.Badge > 0 {
		led.Label = fmt.Sprintf("Ledger +%d", vm.Badge)
	}
	book := a.btn(led, btnStyle{icon: "ledger", iconCol: colGold})
	a.anchorNode("ledger", book)
	a.anchor("dreamer", meter.AsControl())
	return hbox(sp4, left, dream, stores, book)
}

// pip is one night on the tenure track: what happened is drawn as a shape,
// not only as a colour.
func (a *App) pip(p model.Pip) node {
	box := gap(12, 22)
	box.SetMouseFilter(Control.MouseFilterPass)
	box.SetTooltipText(p.Tip)
	place := func(c Control.Instance, x, y float64) {
		c.SetPosition(pt(x, y))
		add(box, c)
	}
	switch {
	case p.Current:
		place(icon("here", 12, colGold), 0, 0)
	case p.Past && p.Turned.Valid():
		place(icon(districtIconName(p.Turned), 12, colBlood), 0, 0)
	case p.Past:
		place(icon("open", 10, colText), 1, 1)
	default:
		place(icon("dot", 10, colStone), 1, 1)
	}
	if p.Broke {
		place(icon("dead", 9, colBlood), 1.5, 13)
	} else if p.Past && p.Cleared {
		place(icon("tick", 9, colGood), 1.5, 13)
	} else if p.Past && p.Open > 0 {
		place(icon("room-heart", 8, colDream), 2, 13)
	}
	describe(box, fmt.Sprintf("pip %d past=%v current=%v turned=%d cleared=%v open=%d broke=%v", p.Night, p.Past, p.Current, p.Turned, p.Cleared, p.Open, p.Broke))
	return box
}
