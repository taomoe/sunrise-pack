package components

import "github.com/egoist/mygo/ui"

// Card styles a glass card: rounded corners, a translucent fill and a
// hairline border.
func Card(e ui.Element) ui.Element {
	return e.Radius(16).Background(Glass).Border(1, GlassBorder)
}

// Hover lightens an element while the pointer is over it, as the design's
// row-card does. Call it after Card.
func Hover(e ui.Element) ui.Element {
	if e.Hovered() {
		e.Background(GlassHover).BorderColor(White(0.14))
	}
	return e
}

// RowCard is a card that takes the pointer and lightens under it: the
// account, version and other rows of the sidebar.
func RowCard(e ui.Element) ui.Element {
	e.Cursor(ui.CursorPointer)
	Card(e)
	return Hover(e)
}

// Heading is a section title, as "新闻" and "概览".
func Heading(c *ui.Context, s string) ui.Element {
	return ui.Text(c, s).FontSize(15).FontWeight(600).LetterSpacing(0.4).TextColor(Text)
}

// SectionHead is a heading with a muted description on the right, as the
// title of a page does.
func SectionHead(c *ui.Context, title, desc string) ui.Element {
	row := ui.Row(c).PaddingY(4).AlignItems(ui.Center).Justify(ui.SpaceBetween)
	row.Children(func() {
		Heading(c, title)
		ui.Text(c, desc).FontSize(12).TextColor(White(0.40))
	})
	return row
}

// Panel is a large glass panel: a dark tint, so that what it shows stays
// readable over the bright part of the scene.
func Panel(c *ui.Context, height float32) ui.Element {
	return ui.Box(c).FillWidth().Height(height).Radius(16).Padding(16).
		Background(PanelFill).Border(1, GlassBorder)
}
