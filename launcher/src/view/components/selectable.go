package components

import "github.com/egoist/mygo/ui"

func SelectableRow(e ui.Element, chosen bool) ui.Element {
	e.Cursor(ui.CursorPointer)
	e.Radius(14).Background(RowFill).Border(1, GlassBorder)
	if chosen {
		e.Background(RowChosen).BorderColor(ui.RGBA(63, 140, 255, 0.55))
	} else if e.Hovered() {
		e.Background(RowHover).BorderColor(White(0.14))
	}
	return e
}
