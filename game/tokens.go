package game

import (
	"graphics.gd/classdb/Font"
	"graphics.gd/classdb/FontFile"
	"graphics.gd/classdb/Resource"
	"graphics.gd/classdb/ResourceLoader"
	"graphics.gd/variant/Color"
	"graphics.gd/variant/Float"

	"hollowward/game/model"
	"hollowward/internal/content"
)

// The design tokens. Every screen takes its spacing, type sizes and colours
// from here.

// Spacing, in canvas units.
const (
	sp1 = 4
	sp2 = 8
	sp3 = 12
	sp4 = 16
	sp5 = 24
)

// The type scale.
const (
	fsSmall = 12
	fsBody  = 14
	fsLead  = 16
	fsHead  = 20
	fsTitle = 28
	fsHuge  = 48
)

// The shell's fixed measures at 1280 by 720.
const (
	topBarH    = 56
	actionBarH = 64
	inspectorW = 320
	mapW       = 960
	mapH       = 600
)

// Surfaces, text and the accent.
var (
	colBack    = rgb(0x12, 0x10, 0x16)
	colPanel   = rgb(0x1e, 0x1b, 0x26)
	colPanelHi = rgb(0x2a, 0x26, 0x35)
	colLine    = rgb(0x3a, 0x35, 0x48)
	colText    = rgb(0xd8, 0xd2, 0xc4)
	colDim     = rgb(0x8c, 0x86, 0x7a)
	colGold    = rgb(0xc9, 0xa2, 0x27)
)

// State colours. They say how things stand, and are always paired with a
// number, an icon or a word.
var (
	colGood  = rgb(0x5a, 0x96, 0x66)
	colWarn  = rgb(0xc7, 0x7b, 0x2b)
	colBlood = rgb(0x9c, 0x24, 0x2e) // danger
)

// Need colours. A need, the enemy family it breeds and the material that
// family drops share one colour everywhere.
var (
	colSupply = rgb(0xcf, 0xbd, 0x9f) // Supply, Hunger, hungerbone: bone
	colOrder  = rgb(0x7f, 0x9f, 0xc4) // Order, Riot, ash-masks: ash blue
	colUpkeep = rgb(0x45, 0xa5, 0xa0) // Upkeep, Rot, blackcap: verdigris
)

// The Dreamer's colour is used for nothing else.
var colDream = rgb(0x7a, 0x5c, 0xb8)

// Water and stone, for the map.
var (
	colWater = rgb(0x1f, 0x2c, 0x3d)
	colStone = rgb(0x4a, 0x45, 0x58)
	colRoad  = rgb(0x2c, 0x28, 0x33)
)

func rgb(r, g, b uint8) Color.RGBA {
	return Color.RGBA{R: Float.X(r) / 255, G: Float.X(g) / 255, B: Float.X(b) / 255, A: 1}
}

// alpha is a colour made see-through.
func alpha(c Color.RGBA, a float64) Color.RGBA { c.A = Float.X(a); return c }

// mix blends two colours: 0 is a, 1 is b.
func mix(a, b Color.RGBA, t float64) Color.RGBA {
	f := Float.X(t)
	return Color.RGBA{R: a.R + (b.R-a.R)*f, G: a.G + (b.G-a.G)*f, B: a.B + (b.B-a.B)*f, A: a.A + (b.A-a.A)*f}
}

// needCol is the colour of a need, its family and its material.
func needCol(n content.Need) Color.RGBA {
	switch n {
	case content.Supply:
		return colSupply
	case content.Order:
		return colOrder
	case content.Upkeep:
		return colUpkeep
	}
	return colDim
}

// needIcon, familyIcon and materialIcon name the glyphs of a need's line.
func needIcon(n content.Need) string {
	return [...]string{"supply", "order", "upkeep"}[max(min(int(n), 2), 0)]
}

func familyIcon(f content.Family) string {
	return [...]string{"hunger", "riot", "rot"}[max(min(int(f), 2), 0)]
}

func materialIcon(f content.Family) string {
	return [...]string{"bone", "mask", "cap"}[max(min(int(f), 2), 0)]
}

func resourceIcon(r content.Resource) string {
	return [...]string{"coin", "grain", "timber"}[max(min(int(r), 2), 0)]
}

func districtIconName(d content.DistrictID) string {
	if !d.Valid() {
		return "dot"
	}
	return "d-" + d.Slug()
}

func jobIcon(j content.JobID) string { return "job-" + content.Jobs[j].Slug }

// levelCol is the colour of a state.
func levelCol(l model.Level) Color.RGBA {
	switch l {
	case model.Danger:
		return colBlood
	case model.Warn:
		return colWarn
	}
	return colGood
}

// The display face, for headings and the Dreamer's voice. Body text uses the
// engine's built-in face.
var displayFont Font.Instance

func loadFonts() {
	const path = "res://fonts/IMFellEnglish-Regular.ttf"
	if !ResourceLoader.Exists(path, "") {
		return // not imported yet: the engine's first pass over the project
	}
	if f := Resource.Load[FontFile.Instance](path); f != FontFile.Nil {
		displayFont = f.AsFont()
	}
}
