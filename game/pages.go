package game

import (
	"fmt"
	"strings"

	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/ScrollContainer"
	"graphics.gd/variant/Color"
	"graphics.gd/variant/Object"
	"graphics.gd/variant/Vector2"

	"hollowward/game/model"
)

func scrolling(key string, a *App, w, h float64, kid node) ScrollContainer.Instance {
	sc := ScrollContainer.New()
	sc.SetHorizontalScrollMode(ScrollContainer.ScrollModeDisabled)
	sc.AsControl().SetCustomMinimumSize(pt(w, h))
	add(sc, kid)
	a.keepScroll(key, sc)
	return sc
}

// --- The dawn report ---

func (a *App) section(n int, title string, w, h float64, kids ...node) Control.Instance {
	body := vbox(sp1, kids...)
	box := vbox(sp1, hbox(sp2, heading(fmt.Sprint(n), fsHead, colGold), text(strings.ToUpper(title), fsSmall, colGold)),
		scrolling(fmt.Sprintf("report:%d", n), a, w-24, h-52, body))
	p := panel(box)
	p.AsControl().SetCustomMinimumSize(pt(w, h))
	p.AsControl().SetSize(pt(w, h))
	return p.AsControl()
}

// drawReport draws the dawn report: six sections, each built from what the
// night's events were, with a cause chip on everything the night made.
func (a *App) drawReport(r model.Report) node {
	design := Control.New()
	place(design, heading(fmt.Sprintf("NIGHT %d: WHAT HAPPENED, AND WHY", r.Night), fsHead, colGold).AsControl(), 12, 4)
	const w, h = 468.0, 184.0
	at := func(i int) (float64, float64) { return 8 + float64(i%2)*(w+8), 36 + float64(i/2)*(h+4) }

	// 1. What turned, and why.
	var one []node
	if r.Quiet {
		one = append(one, hbox(sp1, icon("tick", 16, colGood), text("A quiet night. Nothing turned.", fsLead, colGood)))
	} else {
		one = append(one, hbox(sp1, icon(districtIconName(r.Turned), 16, colBlood),
			text(fmt.Sprintf("The %s turned at Neglect %d.", r.Turned, r.Neglect), fsLead, colBlood)))
		chips := flow(sp1)
		for _, c := range r.Chips {
			add(chips, a.chip(c))
		}
		a.anchor("chips", chips.AsControl())
		one = append(one, chips)
	}
	if len(r.StillOpen) > 0 {
		one = append(one, para("Still turned this morning: the "+strings.Join(r.StillOpen, ", the ")+".", fsSmall, colDream, w-40))
	}
	x, y := at(0)
	place(design, a.section(1, "What turned, and why", w, h, one...), x, y)

	// 2. Who went in, and the way they took.
	var two []node
	if r.Stayed {
		two = append(two, text("Nobody went in.", fsLead, colText))
	} else {
		two = append(two, para(fmt.Sprintf("%s went into the %s.", strings.Join(r.Party, ", "), r.Went), fsBody, colText, w-40))
		path := flow(2)
		for i, st := range r.Path {
			if i > 0 {
				add(path, icon("arrow", 10, colDim))
			}
			cell := vbox(0, hbox(2, icon("room-"+string(st.Kind), 14, colText), text(short(st.Name, 18), 10, colText)))
			if st.Result != "" {
				add(cell, text(st.Result, 9, colDim))
			}
			tip(cell, fmt.Sprintf("%s (%s). Why: %s.", st.Name, model.KindWord(st.Kind), st.Chip.Text))
			describe(cell, "path "+st.Name+" "+string(st.Kind)+" "+st.Result)
			add(path, cell)
		}
		two = append(two, path, para(r.Outcome, fsSmall, colText, w-40))
	}
	x, y = at(1)
	place(design, a.section(2, "Who went in, and the way they took", w, h, two...), x, y)

	// 3. Loot and materials.
	var three []node
	for _, l := range r.Loot {
		col := colText
		if l.Need.Valid() {
			col = needCol(l.Need)
		}
		three = append(three, hbox(sp1, icon(l.Icon, 16, col), para(l.Text, fsBody, col, w-70)))
	}
	if len(three) == 0 {
		three = append(three, text("Nothing came home.", fsBody, colDim))
	}
	x, y = at(2)
	place(design, a.section(3, "Loot and materials", w, h, three...), x, y)

	// 4. The cost.
	var four []node
	for _, c := range r.Costs {
		col := levelCol(c.Level)
		four = append(four, vbox(0, hbox(sp1, icon(c.Icon, 14, col), sized(text(c.Name, fsBody, colText), 90, 0), text(strings.ToUpper(c.What), fsSmall, col)),
			hbox(0, gap(sp4, 0), para(c.Detail, 11, colDim, w-70))))
	}
	if len(four) == 0 {
		four = append(four, text("Nobody was hurt, and nobody is tired.", fsBody, colDim))
	}
	x, y = at(3)
	place(design, a.section(4, "The cost", w, h, four...), x, y)

	// 5. The Dreamer, before and after.
	five := []node{hbox(sp2, text(model.Tenths(r.Before), fsHead, colDream), icon("arrow", 16, colDream), text(model.Tenths(r.After), fsHead, colDream), text("of 100", fsSmall, colDim))}
	for _, p := range r.Parts {
		five = append(five, hbox(sp2, sized(text("+"+model.Tenths(p.Tenths), fsBody, colDream), 50, 0), para(p.Text, fsSmall, colText, w-110)))
	}
	if r.Line != "" {
		q := heading("“"+r.Line+"”", fsBody, colText)
		q.SetAutowrapMode(3)
		q.AsControl().SetCustomMinimumSize(pt(w-40, 0))
		five = append(five, q)
	}
	if r.OpenNow > 0 {
		five = append(five, para(fmt.Sprintf("Hollows open this morning: %d. Each adds 15.0 at dusk.", r.OpenNow), fsSmall, colWarn, w-40))
	}
	x, y = at(4)
	place(design, a.section(5, "The Dreamer", w, h, five...), x, y)

	// 6. New in the Ledger.
	var six []node
	for _, l := range r.LedgerNew {
		six = append(six, vbox(0, text(l.Text, fsBody, colText), hbox(0, gap(sp3, 0), a.chip(l.Chip))))
	}
	if len(six) == 0 {
		six = append(six, text("Nothing new.", fsBody, colDim))
	}
	six = append(six, text(fmt.Sprintf("%d new. The Ledger holds %d of %d.", len(r.LedgerNew), r.LedgerKnown, r.LedgerTotal), fsSmall, colDim))
	x, y = at(5)
	place(design, a.section(6, "New in the Ledger", w, h, six...), x, y)
	return fit(mapW, mapH, design)
}

// --- The Ledger ---

func (a *App) entryCard(e model.EntryView) node {
	const w, h = 392.0, 104.0
	col := colText
	if e.Need.Valid() {
		col = needCol(e.Need)
	}
	var body node
	if e.Known {
		kids := vbox(2, hbox(sp1, icon(e.Icon, 16, col), text(e.Name, fsLead, colText)),
			para(e.Text, 11, colDim, w-30),
			text(fmt.Sprintf("First met in tenure %d, in the %s. Met %s.", e.Tenure, e.Where, times(e.Seen)), 10, colDim))
		if e.Chip != nil {
			add(kids, a.chip(*e.Chip))
		}
		body = framed(mix(colLine, col, 0.5), kids)
	} else {
		// A silhouette in its own slot: the gap is visible.
		sil := newCanvas(44, 44, "silhouette", func(p *painter) {
			p.circle(22, 22, 20, colPanelHi)
			p.textMid(22, 31, "?", fsTitle, colDim)
		})
		body = framed(colPanelHi, hbox(sp3, sil, vbox(2, text("?", fsLead, colDim), text(e.Slot, fsSmall, colDim), text("Not met yet.", 11, colDim))))
	}
	box := sized(panel(body), w, h)
	box.AsControl().AddThemeStyleboxOverride("panel", flat(Color.RGBA{}, Color.RGBA{}, 0, 0).AsStyleBox())
	describe(box, fmt.Sprintf("entry known=%v %s / %s", e.Known, e.Name, e.Slot))
	return box
}

func times(n int) string {
	switch n {
	case 1:
		return "once"
	case 2:
		return "twice"
	}
	return fmt.Sprintf("%d times", n)
}

// drawCodex draws the Ledger: a book with tabs, every slot shown, the
// unknown ones as silhouettes.
func (a *App) drawCodex(c model.Codex) node {
	head := hbox(sp4, heading("THE LEDGER", fsTitle, colText),
		vbox(0, text("Passed from warden to warden. It grants nothing but knowledge.", fsSmall, colDim),
			text(fmt.Sprintf("%d of %d known. Wardens so far: %d; %d kept the lid on.", c.Known, c.Total, c.Wardens, c.Won), fsSmall, colGold)),
		spacer(), a.btn(c.Close, btnStyle{size: fsBody}))
	tabs := hbox(sp1)
	for _, t := range c.Tabs {
		add(tabs, a.btn(t, btnStyle{size: fsBody, minW: 130}))
	}
	body := vbox(sp3)
	for _, g := range c.Groups {
		col := colGold
		if g.Need.Valid() {
			col = needCol(g.Need)
		}
		cards := grid(3, sp1)
		for _, e := range g.Entries {
			add(cards, a.entryCard(e))
		}
		add(body, vbox(sp1, hbox(sp1, icon(g.Icon, 16, col), text(g.Title, fsBody, col)), cards))
	}
	if c.Tab == "notes" {
		add(body, text(fmt.Sprintf("PINNED AROUND THE KEEP, IN THE OLD WARDEN'S HAND: %d of %d read", len(c.Hand), c.HandAll), fsBody, colGold))
		for _, n := range c.Hand {
			q := heading("“"+n.Voice+"”", fsLead, colText)
			q.SetAutowrapMode(3)
			q.AsControl().SetCustomMinimumSize(pt(900, 0))
			add(body, vbox(2, q, hbox(sp1, gap(sp3, 0), icon("arrow", 12, colGold), para(n.Do, fsSmall, colGold, 860))))
		}
		if len(c.Hand) < c.HandAll {
			add(body, text("?   The rest turn up when you need them.", fsBody, colDim))
		}
		add(body, gap(0, sp2), text(fmt.Sprintf("THE OLD WARDEN'S NOTES: %d of %d found, in safe rooms", len(c.Notes), c.Pages), fsBody, colGold))
		for _, n := range c.Notes {
			q := heading("“"+n+"”", fsLead, colText)
			q.SetAutowrapMode(3)
			q.AsControl().SetCustomMinimumSize(pt(900, 0))
			add(body, q)
		}
		for i := len(c.Notes); i < c.Pages; i++ {
			add(body, text("?   A page not yet found.", fsBody, colDim))
		}
		if len(c.Closing) > 0 {
			add(body, gap(0, sp2), text("THE LAST PAGE", fsBody, colDream))
			for _, line := range c.Closing {
				add(body, para(line, fsBody, colText, 900))
			}
		}
	}
	sc := scrolling("ledger:"+c.Tab, a, 0, 0, grow(body))
	growV(grow(sc))
	return margin(sp4, vbox(sp3, head, tabs, sc))
}

// --- Title, letter, summary ---

func (a *App) drawTitle(t model.Title) node {
	box := vbox(sp3, gap(0, 110), heading("HOLLOW WARD", 64, colText), para(t.Line, fsLead, colDim, 620), gap(0, sp4))
	for i, act := range t.Actions {
		add(box, hbox(0, a.btn(act, btnStyle{size: fsHead, minW: 340, primary: i == 0})))
	}
	add(box, gap(0, sp2), text(t.Wardens, fsBody, colDim))
	if t.Message != "" {
		add(box, text(t.Message, fsBody, colWarn))
	}
	wrap := margin(0, box)
	wrap.AsControl().AddThemeConstantOverride("margin_left", 120)
	return wrap
}

func (a *App) drawLetter(l model.Letter) node {
	page := vbox(sp3, heading("THE LAST WARDEN'S LETTER", fsHead, colGold), gap(0, sp1))
	for _, line := range l.Lines {
		p := heading(line, fsLead+2, colText)
		p.SetAutowrapMode(3)
		p.AsControl().SetCustomMinimumSize(pt(640, 0))
		add(page, p)
	}
	add(page, gap(0, sp3), hbox(0, a.btn(l.Go, btnStyle{size: fsHead, minW: 240, primary: true})))
	sheet := framed(colLine, margin(sp5, page))
	sheet.AsControl().SetSizeFlagsHorizontal(Control.SizeShrinkCenter)
	sheet.AsControl().SetSizeFlagsVertical(Control.SizeShrinkCenter)
	return sheet
}

func (a *App) drawSummary(s model.Summary) node {
	col := colBlood
	if s.Won {
		col = colGood
	}
	stats := hbox(sp5)
	for _, st := range s.Stats {
		add(stats, text(st, fsLead, colText))
	}
	// The tenure, night by night.
	track := hbox(sp1)
	for _, p := range s.Track {
		cell := sized(vbox(0, text(fmt.Sprint(p.Night), 10, colDim), a.pip(p)), 24, 40)
		add(track, cell)
	}
	legend := hbox(sp3, hbox(sp1, icon("open", 10, colText), text("quiet", 10, colDim)),
		hbox(sp1, icon("d-market", 10, colBlood), text("the district that turned", 10, colDim)),
		hbox(sp1, icon("tick", 10, colGood), text("a heart was cleared", 10, colDim)),
		hbox(sp1, icon("room-heart", 10, colDream), text("a hollow was left open", 10, colDim)),
		hbox(sp1, icon("dead", 10, colBlood), text("the lid broke", 10, colDim)))
	// The Dreamer over the tenure, as a line.
	chart := newCanvas(430, 250, fmt.Sprintf("dreamer chart %v", s.Series), func(p *painter) {
		l, t, w, h := 34.0, 10.0, p.w-44, p.h-40
		p.rect(l, t, w, h, colBack)
		for v := 0; v <= 100; v += 25 {
			y := t + h - h*float64(v)/100
			p.line(l, y, l+w, y, alpha(colLine, 0.8), 1)
			p.text(4, y+4, fmt.Sprint(v), 10, colDim)
		}
		p.line(l, t, l+w, t, colBlood, 2)
		p.text(l+w-90, t+12, "the lid breaks", 10, colBlood)
		nights := float64(max(len(s.Track), 2))
		pts := []Vector2.XY{pt(l, t+h)}
		for i, v := range s.Series {
			pts = append(pts, pt(l+w*float64(i+1)/nights, t+h-h*float64(v)/float64(max(s.Max, 1))))
		}
		p.polyline(pts, colDream, 2.5)
		for _, q := range pts[1:] {
			p.circle(float64(q.X), float64(q.Y), 3, colDream)
		}
		for n := 5; n <= int(nights); n += 5 {
			p.text(l+w*float64(n)/nights-6, t+h+16, fmt.Sprint(n), 10, colDim)
		}
		p.text(l+w/2-16, t+h+30, "night", 10, colDim)
	})
	story := vbox(sp2)
	for _, line := range s.Chronicle {
		add(story, para(line, fsBody, colText, 700))
	}
	sc := scrolling("chronicle", a, 720, 250, story)
	growV(grow(sc))
	return margin(sp4, vbox(sp3,
		heading(strings.ToUpper(s.Head), fsHuge, col), stats,
		panel(vbox(sp1, text("THE TENURE, NIGHT BY NIGHT", fsSmall, colGold), track, legend)),
		growV(hbox(sp3, panel(vbox(sp1, text("THE DREAMER OVER THE TENURE", fsSmall, colGold), chart)),
			grow(panel(vbox(sp1, text("THE CHRONICLE", fsSmall, colGold), sc))))),
		hbox(sp3, text(s.Note, fsBody, colDim), spacer(), a.btn(s.Ledger, btnStyle{size: fsLead}), a.btn(s.Next, btnStyle{size: fsLead, primary: true}))))
}

// --- Hints ---

// anchor names a control so that a hint can point at it.
func (a *App) anchor(name string, c Control.Instance) {
	if !a.dry {
		a.anchors[name] = anchorRef{ctl: c, region: a.building}
	}
}

// anchorNode is anchor for something built as a node.
func (a *App) anchorNode(name string, n node) {
	if c, ok := Object.As[Control.Instance](n.AsNode()); ok {
		a.anchor(name, c)
	}
}

type anchorRef struct {
	ctl    Control.Instance
	region string
}

// drawHint draws a note in the old warden's hand: a line of their story in
// the display face, the one thing to try in plain words, and a line to the
// element it is about.
func (a *App) drawHint(h model.Hint) node {
	layer := Control.New()
	layer.SetMouseFilter(Control.MouseFilterIgnore)
	voice := heading("“"+h.Voice+"”", fsBody+1, colText)
	voice.SetAutowrapMode(3)
	voice.AsControl().SetCustomMinimumSize(pt(288, 0))
	box := framed(colGold, vbox(sp1,
		hbox(sp1, icon("key", 12, colGold), text("IN THE OLD WARDEN'S HAND", 10, colGold)),
		voice,
		hbox(sp1, icon("arrow", 12, colGold), para(h.Do, fsSmall, colGold, 268)),
		hbox(sp2, a.btn(h.Stop, btnStyle{size: 11}), spacer(), a.btn(h.Dismiss, btnStyle{size: fsSmall, primary: true}))))
	box.AsControl().AddThemeStyleboxOverride("panel", flat(colBack, colGold, 2, 8).AsStyleBox())
	describe(box, "note "+h.Slug+" at "+h.Anchor)
	pointer := newCanvas(0, 0, "hint pointer "+h.Anchor, nil)
	pointer.paint = func(p *painter) {
		if a.hintRect == ([4]float64{}) {
			return
		}
		// A frame round what the note is about. A line from the note to it
		// was tried first, and crossed whatever lay between.
		r := a.hintRect
		p.frame(r[0]-3, r[1]-3, r[2]-r[0]+6, r[3]-r[1]+6, colGold, 2)
		p.frame(r[0]-6, r[1]-6, r[2]-r[0]+12, r[3]-r[1]+12, alpha(colGold, 0.35), 1)
	}
	add(layer, pointer, box)
	if !a.dry {
		a.hintBox, a.hintLine, a.hintAnchor = box.AsControl(), pointer, h.Anchor
	}
	return layer
}

// placeHint docks the note in the corner above the action bar, over the foot
// of the inspector, where it covers nothing on the stage, and frames the
// element it is about. It runs every frame, because the anchor's place
// is only known once the screen has been laid out.
func (a *App) placeHint() {
	r := a.regions["hint"]
	if !r.shown || a.hintBox == Control.Nil {
		return
	}
	screen := a.AsControl().Size()
	size := a.hintBox.Size()
	pos := pt(float64(screen.X-size.X)-sp3, float64(screen.Y-size.Y)-actionBarH-sp3)
	var rect [4]float64
	if ref, ok := a.anchors[a.hintAnchor]; ok && ref.ctl.AsNode().IsInsideTree() {
		lo := globalPoint(ref.ctl, pt(0, 0))
		hi := globalPoint(ref.ctl, ref.ctl.Size())
		rect = [4]float64{float64(lo.X), float64(lo.Y), float64(hi.X), float64(hi.Y)}
	}
	if a.hintBox.Position() != pos || a.hintRect != rect {
		a.hintBox.SetPosition(pos)
		a.hintRect = rect
		a.hintLine.AsCanvasItem().QueueRedraw()
	}
}
