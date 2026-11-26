package game

import "hollowward/internal/sim"

// What the old screens still share, until each is redrawn from a view model.

// footer shows why the last command was refused, if it was.
func (a *App) footer(kids ...node) node {
	row := hbox(12)
	if a.message != "" {
		add(row, text(a.message, 14, colWarn))
	}
	add(row, spacer())
	add(row, kids...)
	return row
}

// previewLine draws one line of a preview: named if the Ledger knows it, and
// always with its cause.
func (a *App) previewLine(p sim.PreviewLine) node {
	col := colText
	if !p.Known {
		col = colDim
	}
	return tip(para("  "+p.String(), 13, col, 540), "Why: "+p.Cause.Describe()+".")
}
