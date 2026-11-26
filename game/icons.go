package game

import (
	"math"

	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Line2D"
	"graphics.gd/classdb/Polygon2D"
	"graphics.gd/variant/Color"
	"graphics.gd/variant/Float"
)

// The icon set. Every glyph is drawn in a 24 by 24 box from filled polygons
// and stroked lines, in one colour, so that it reads as a silhouette. icon()
// builds one from Polygon2D and Line2D nodes; painter.glyph draws the same
// shapes inside a canvas.

type glyph struct {
	fill [][]float64 // polygons: x, y, x, y, ...
	line [][]float64 // open strokes
}

// round is a regular polygon standing in for a circle.
func round(cx, cy, r float64, n int) []float64 {
	out := make([]float64, 0, 2*n)
	for i := 0; i < n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		out = append(out, cx+r*math.Cos(a), cy+r*math.Sin(a))
	}
	return out
}

// loop is round, closed, for stroking.
func loop(cx, cy, r float64, n int) []float64 {
	p := round(cx, cy, r, n)
	return append(p, p[0], p[1])
}

var glyphs = map[string]glyph{
	"dot": {fill: [][]float64{round(12, 12, 4, 8)}},

	// The three needs.
	"supply": {fill: [][]float64{{2, 9, 22, 9, 18, 19, 6, 19}, {8, 19, 16, 19, 17, 22, 7, 22}}, line: [][]float64{{9, 6, 10, 3}, {14, 6, 15, 3}}}, // a bowl
	"order":  {fill: [][]float64{{12, 2, 21, 5, 21, 12, 12, 22, 3, 12, 3, 5}}},                                                                    // a shield
	"upkeep": {fill: [][]float64{{3, 3, 17, 3, 17, 10, 3, 10}, {11, 10, 15, 10, 15, 22, 11, 22}}},                                                 // a hammer

	// The three families they breed.
	"hunger": {line: [][]float64{{2, 6, 22, 6}, {2, 6, 5, 13, 8, 6, 11, 13, 14, 6, 17, 13, 20, 6}, {2, 18, 5, 12, 8, 18, 11, 12, 14, 18, 17, 12, 20, 18, 22, 18}}}, // a jaw
	"riot":   {fill: [][]float64{{12, 1, 17, 8, 15, 13, 9, 13, 7, 8}, {10, 14, 14, 14, 13, 23, 11, 23}}},                                                           // a torch
	"rot":    {fill: [][]float64{round(7, 8, 4, 8), round(16, 6, 3, 8), round(13, 16, 5, 8), round(5, 18, 2.5, 8)}},                                                // spores

	// The three materials they drop.
	"bone": {fill: [][]float64{{6, 10, 18, 10, 18, 14, 6, 14}, round(5, 9, 3, 8), round(5, 15, 3, 8), round(19, 9, 3, 8), round(19, 15, 3, 8)}},
	"mask": {fill: [][]float64{round(8.5, 10, 2, 6), round(15.5, 10, 2, 6)}, line: [][]float64{{4, 4, 20, 4, 20, 13, 12, 22, 4, 13, 4, 4}, {9, 16, 15, 16}}},
	"cap":  {fill: [][]float64{{2, 13, 4, 7, 9, 3, 15, 3, 20, 7, 22, 13}, {9, 13, 15, 13, 16, 22, 8, 22}}},

	// The three resources.
	"coin":   {fill: [][]float64{round(12, 12, 9, 12)}},
	"grain":  {line: [][]float64{{12, 23, 12, 3}, {12, 8, 6, 3}, {12, 8, 18, 3}, {12, 13, 5, 8}, {12, 13, 19, 8}, {12, 18, 5, 13}, {12, 18, 19, 13}}},
	"timber": {fill: [][]float64{{1, 15, 19, 5, 23, 9, 5, 19}, {1, 21, 19, 11, 23, 15, 7, 23}}},

	// The seven jobs.
	"job-watchman": {fill: [][]float64{{4, 14, 5, 7, 12, 3, 19, 7, 20, 14}, {10, 14, 14, 14, 14, 21, 10, 21}}},                     // a helm
	"job-smith":    {fill: [][]float64{{2, 6, 22, 6, 17, 12, 15, 12, 15, 16, 20, 20, 4, 20, 9, 16, 9, 12, 5, 12}}},                 // an anvil
	"job-priest":   {fill: [][]float64{{9, 10, 15, 10, 15, 22, 9, 22}, {12, 1, 15, 6, 12, 9, 9, 6}}},                               // a candle
	"job-dockhand": {line: [][]float64{{12, 2, 12, 16, 9, 20, 5, 20, 3, 16}, {8, 6, 16, 6}}},                                       // a hook
	"job-miller":   {line: [][]float64{loop(12, 12, 9, 10), {12, 3, 12, 21}, {3, 12, 21, 12}, {6, 6, 18, 18}, {18, 6, 6, 18}}},     // a wheel
	"job-merchant": {fill: [][]float64{{9, 3, 15, 3, 14, 7, 20, 14, 18, 21, 6, 21, 4, 14, 10, 7}}},                                 // a purse
	"job-labourer": {fill: [][]float64{{7, 14, 17, 14, 16, 22, 12, 23, 8, 22}}, line: [][]float64{{12, 14, 12, 2}, {9, 2, 15, 2}}}, // a shovel

	// The five kinds of room.
	"room-entry":  {fill: [][]float64{{5, 22, 5, 9, 8, 4, 16, 4, 19, 9, 19, 22, 15, 22, 15, 11, 9, 11, 9, 22}}},              // a doorway
	"room-fight":  {line: [][]float64{{4, 4, 20, 20}, {20, 4, 4, 20}, {4, 9, 9, 4}, {15, 4, 20, 9}}},                         // crossed blades
	"room-hazard": {fill: [][]float64{{12, 2, 23, 21, 1, 21}}},                                                               // a warning
	"room-haven":  {fill: [][]float64{{12, 2, 22, 11, 19, 11, 19, 22, 14, 22, 14, 15, 10, 15, 10, 22, 5, 22, 5, 11, 2, 11}}}, // a house
	"room-heart":  {fill: [][]float64{{12, 22, 2, 11, 2, 6, 6, 2, 10, 3, 12, 7, 14, 3, 18, 2, 22, 6, 22, 11}}},               // a heart

	// The four kinds of intent.
	"intent-strike":  {fill: [][]float64{{2, 10, 14, 10, 14, 4, 23, 12, 14, 20, 14, 14, 2, 14}}},                                    // an arrow
	"intent-guard":   {line: [][]float64{{12, 3, 20, 6, 20, 12, 12, 21, 4, 12, 4, 6, 12, 3}}},                                       // a shield, open
	"intent-buff":    {line: [][]float64{{4, 13, 12, 5, 20, 13}, {4, 20, 12, 12, 20, 20}}},                                          // rising
	"intent-special": {fill: [][]float64{{12, 1, 14, 9, 22, 6, 16, 12, 22, 18, 14, 15, 12, 23, 10, 15, 2, 18, 8, 12, 2, 6, 10, 9}}}, // a burst

	// People and what has happened to them.
	"steward":   {fill: [][]float64{round(12, 7, 4.5, 10), {4, 22, 6, 14, 12, 12, 18, 14, 20, 22}}},
	"person":    {fill: [][]float64{round(12, 6, 4, 8), {6, 22, 7, 13, 12, 11, 17, 13, 18, 22}}},
	"figure":    {fill: [][]float64{{3, 20, 3, 7, 8, 12, 12, 4, 16, 12, 21, 7, 21, 20}}}, // a crown: the key figure
	"downed":    {fill: [][]float64{round(5, 16, 3.5, 8), {9, 13, 22, 13, 22, 19, 9, 19}}},
	"dead":      {line: [][]float64{{4, 4, 20, 20}, {20, 4, 4, 20}}},
	"scar":      {line: [][]float64{{5, 20, 19, 4}, {8, 10, 13, 15}, {11, 7, 16, 12}}},
	"exhausted": {line: [][]float64{{5, 5, 19, 5, 5, 19, 19, 19}}}, // a z
	"ward":      {line: [][]float64{loop(12, 12, 9, 12), loop(12, 12, 3, 8)}},
	"ruin":      {line: [][]float64{{13, 2, 9, 9, 14, 13, 10, 22}}}, // a crack
	"lit":       {fill: [][]float64{{8, 8, 16, 8, 16, 16, 8, 16}}},  // a lit window
	"tick":      {line: [][]float64{{4, 13, 10, 19, 21, 5}}},
	"open":      {line: [][]float64{loop(12, 12, 8, 10)}},
	"ledger":    {fill: [][]float64{{4, 3, 11, 5, 11, 21, 4, 19}, {13, 5, 20, 3, 20, 19, 13, 21}}},
	"dreamer":   {line: [][]float64{{2, 12, 7, 6, 17, 6, 22, 12, 17, 18, 7, 18, 2, 12}, loop(12, 12, 3, 8)}}, // an eye
	"arrow":     {line: [][]float64{{3, 12, 20, 12}, {14, 6, 20, 12, 14, 18}}},
	"here":      {fill: [][]float64{{12, 2, 20, 12, 12, 22, 4, 12}}}, // a diamond: you are here
	"key":       {line: [][]float64{loop(7, 12, 4.5, 8), {11, 12, 22, 12}, {18, 12, 18, 17}, {21, 12, 21, 16}}},

	// The six districts.
	"d-market":    {fill: [][]float64{{2, 9, 5, 3, 19, 3, 22, 9, 20, 9, 20, 22, 4, 22, 4, 9}}},                                          // an awning
	"d-watch":     {fill: [][]float64{{6, 22, 6, 5, 9, 5, 9, 2, 15, 2, 15, 5, 18, 5, 18, 22}}},                                          // a tower
	"d-docks":     {fill: [][]float64{{2, 10, 22, 10, 18, 21, 6, 21}}, line: [][]float64{{12, 10, 12, 2}}},                              // a hull
	"d-temple":    {fill: [][]float64{{12, 2, 22, 10, 19, 10, 19, 22, 5, 22, 5, 10, 2, 10}}},                                            // a pediment
	"d-mills":     {fill: [][]float64{round(12, 12, 3, 8)}, line: [][]float64{loop(12, 12, 9.5, 12), {12, 2, 12, 22}, {2, 12, 22, 12}}}, // a wheel
	"d-tenements": {fill: [][]float64{{3, 22, 3, 10, 9, 10, 9, 5, 15, 5, 15, 2, 21, 2, 21, 22}}},                                        // stacked floors
}

// icon builds a glyph as nodes: a Polygon2D for each filled shape and a
// Line2D for each stroke, inside a control of the given size.
func icon(name string, size float64, col Color.RGBA) Control.Instance {
	g, ok := glyphs[name]
	if !ok {
		g = glyphs["dot"]
	}
	c := gap(int(size), int(size))
	c.SetMouseFilter(Control.MouseFilterIgnore)
	describe(c, "icon "+name)
	k := size / 24
	for _, poly := range g.fill {
		p := Polygon2D.New()
		p.SetPolygon(scaled(poly, 0, 0, k))
		p.SetColor(col)
		add(c, p)
	}
	for _, ln := range g.line {
		l := Line2D.New()
		l.SetPoints(scaled(ln, 0, 0, k))
		l.SetWidth(Float.X(max(1.5, size/11)))
		l.SetDefaultColor(col)
		l.SetAntialiased(true)
		add(c, l)
	}
	return c
}
