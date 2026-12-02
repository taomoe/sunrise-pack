package components

import "github.com/egoist/mygo/ui"

// Placeholder is the block shown where there is no data yet: a title and a
// sub line under it, centered across its box.
//
//	ui.Column(c).Children(func() { components.Placeholder(c, false) })
//
// Vertical centers the block down its box too, for a panel that has nothing
// else in it; without it the block sits near the top, under the panel's
// padding and a little more.
func Placeholder(c *ui.Context, vertical bool) ui.Element {
	col := ui.Column(c).FillWidth().Gap(6).AlignItems(ui.Center)
	if vertical {
		col.Grow(1).Justify(ui.Center)
	} else {
		col.Padding(36, 0, 0, 0).Justify(ui.Start)
	}
	col.Children(func() {
		ui.Text(c, "还在施工中").FontSize(14).FontWeight(600).TextColor(White(0.88))
		ui.Text(c, "请耐心等待").FontSize(12).TextColor(White(0.40))
	})
	return col
}

// PlaceholderPanel is a Panel holding the placeholder.
func PlaceholderPanel(c *ui.Context, height float32, vertical bool) ui.Element {
	p := Panel(c, height)
	p.Children(func() { Placeholder(c, vertical) })
	return p
}

// Notice is a text block of a title over a muted line, as an empty state or
// a hint: the same look as Placeholder without its layout.
func Notice(c *ui.Context, title, sub string) ui.Element {
	col := ui.Column(c).Gap(4).AlignItems(ui.Center)
	col.Children(func() {
		ui.Text(c, title).FontSize(14).FontWeight(600).TextColor(White(0.88))
		ui.Text(c, sub).FontSize(12).TextColor(White(0.40))
	})
	return col
}

// EmptyPanel is a Panel with nothing in it but one centered line, as an
// overview tab holding no servers, worlds or screenshots.
func EmptyPanel(c *ui.Context, height float32, text string) ui.Element {
	p := Panel(c, height).Center()
	p.Children(func() {
		ui.Text(c, text).FontSize(14).FontWeight(600).TextColor(White(0.88))
	})
	return p
}
