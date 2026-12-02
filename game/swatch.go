package game

import (
	"fmt"
	"sort"

	"graphics.gd/variant/Color"

	"hollowward/game/model"
	"hollowward/internal/content"
)

// swatchScreen is the design system on one page: every colour token, every
// icon at both sizes, the type scale and the widgets. `make swatch` saves a
// picture of it. It exists so the icons can be judged as silhouettes and the
// colours checked together, and it is the page the colour-blind pass looks at.
func (a *App) swatchScreen() node {
	chipCol := func(name string, c Color.RGBA) node {
		return hbox(sp1, rect(18, 18, c), text(name, fsSmall, colText))
	}
	colours := hbox(sp3,
		chipCol("back", colBack), chipCol("panel", colPanel), chipCol("panel-high", colPanelHi), chipCol("line", colLine),
		chipCol("text", colText), chipCol("dim", colDim), chipCol("gold", colGold),
		chipCol("good", levelCol(model.Good)), chipCol("warn", levelCol(model.Warn)), chipCol("danger", levelCol(model.Danger)),
		chipCol("Dreamer", colDream), chipCol("water", colWater), chipCol("stone", colStone), chipCol("road", colRoad),
		chipCol("good to danger", mix(colGood, colBlood, 0.5)))

	lines := vbox(sp1)
	for n := content.Need(0); n < content.NumNeeds; n++ {
		f := content.FamilyOf(n)
		c := needCol(n)
		add(lines, hbox(sp2,
			icon(needIcon(n), 24, c), sized(text(n.String(), fsLead, c), 70, 0), icon("arrow", 14, colDim),
			icon(familyIcon(f), 24, c), sized(text(f.String(), fsLead, c), 70, 0), icon("arrow", 14, colDim),
			icon(materialIcon(f), 24, c), text(f.Material(), fsLead, c)))
	}

	names := make([]string, 0, len(glyphs))
	for name := range glyphs {
		names = append(names, name)
	}
	sort.Strings(names)
	icons := grid(10, sp2)
	for _, name := range names {
		add(icons, sized(vbox(2, hbox(sp1, icon(name, 24, colText), icon(name, 16, colText)), text(name, 10, colDim)), 112, 44))
	}

	jobs := hbox(sp3)
	for j := content.JobID(0); j < content.NumJobs; j++ {
		add(jobs, hbox(sp1, icon(jobIcon(j), 16, colText), text(content.Jobs[j].Name, fsSmall, colText)))
	}

	types := hbox(sp4)
	for _, size := range []int{fsSmall, fsBody, fsLead, fsHead, fsTitle} {
		add(types, text(fmt.Sprintf("Body %d", size), size, colText))
	}
	add(types, heading("The Dreamer 28", fsTitle, colDream), heading("Hollow Ward 48", fsHuge, colText))

	// One canvas that uses every drawing call, as the city map will.
	drawn := newCanvas(360, 70, "swatch drawing", func(p *painter) {
		p.rect(0, 0, p.w, p.h, colWater)
		p.hatch(0, 0, 80, p.h, 6, colRoad)
		p.poly(scaled([]float64{100, 60, 100, 30, 120, 10, 140, 30, 140, 60}, 0, 0, 1), colStone)
		p.circle(180, 35, 18, colDream)
		p.ring(180, 35, 26, colGold, 2)
		p.glyph("room-heart", 220, 20, 28, colBlood)
		p.text(260, 30, "drawn text", fsSmall, colText)
		p.textMid(300, 56, "centred", fsSmall, colGold)
	}).clickable(func() { a.toast("A toast: the rule's own reason, beside the control.", a.regions["page"].host) })

	on := model.Choice("swatch:on", "Chosen", "A choice that is on.")
	on.On = true
	off := model.Action{ID: "swatch:off", Label: "Refused", Reason: "Cannot afford it: Curfew.", Cost: content.Cost{content.Coin: 36}}
	cost := model.Choice("swatch:cost", "With costs", "Costs are icons.")
	cost.Cost, cost.Mats = content.Cost{content.Coin: 8, content.Timber: 12}, content.Materials{content.Hunger: 3, content.Riot: 1, content.Rot: 2}
	widgets := hbox(sp3,
		a.btn(model.Choice("swatch:plain", "A button", "An action."), btnStyle{}),
		a.btn(on, btnStyle{}), a.btn(off, btnStyle{}), a.btn(cost, btnStyle{}),
		a.btn(model.Choice("swatch:primary", "The primary action", "The one thing to do next."), btnStyle{primary: true, size: fsLead}),
		a.bar(meterSpec{value: 375, top: 1000, ghost: 196, col: colDream, w: 220, h: 14, ticks: 100, limit: true}),
		a.bar(meterSpec{value: 31, top: 100, col: colSupply, w: 80, h: 8}))

	return vbox(sp3,
		heading("Design system", fsTitle, colGold), colours, lines, jobs, types, widgets, drawn, panel(icons))
}
