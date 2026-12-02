package components

import "github.com/egoist/mygo/ui"

// Face paints a Minecraft-style head: hair, skin, two eyes and a mouth, in
// the pixel grid of the design's avatar.
func Face(p *ui.Painter, r ui.Rect) {
	// The head's pixels are 8x8 blocks of its box.
	px := func(x, y, w, h float32, col ui.Color) {
		p.FillPath((&ui.Path{}).
			MoveTo(r.X+r.W*x/8, r.Y+r.H*y/8).
			LineTo(r.X+r.W*(x+w)/8, r.Y+r.H*y/8).
			LineTo(r.X+r.W*(x+w)/8, r.Y+r.H*(y+h)/8).
			LineTo(r.X+r.W*x/8, r.Y+r.H*(y+h)/8).
			Close(), col)
	}
	p.Fill(r, ui.Hex("#2a1c14"), 0)
	px(0, 0, 8, 2, ui.Hex("#3b2a1d")) // hair
	px(1, 2, 6, 5, ui.Hex("#c98c5c")) // skin
	px(1, 2, 6, 1, ui.Hex("#8a5c36")) // brow
	px(2, 3, 1, 1, ui.Hex("#f4f1ff")) // eye whites
	px(5, 3, 1, 1, ui.Hex("#f4f1ff")) //
	px(2, 4, 1, 1, ui.Hex("#241a12")) // pupils
	px(5, 4, 1, 1, ui.Hex("#241a12")) //
	px(3, 5, 2, 1, ui.Hex("#8a5c36")) // nose
	px(3, 6, 2, 1, ui.Hex("#5c3a22")) // mouth
}

// Avatar is the square, rounded, pixel-drawn head a profile row shows.
func Avatar(c *ui.Context, size float32) ui.Element {
	return ui.Box(c).Size(size, size).Radius(12).Clip().
		Background(ui.Hex("#0e0b1c")).Border(1, Hairline).
		Draw(Face)
}

func ProfileAvatar(c *ui.Context, size float32, data []byte) ui.Element {
	box := ui.Box(c).Size(size, size).Clip().
		Background(ui.Hex("#0e0b1c")).Border(1, Hairline)
	box.Children(func() {
		if bmp := cachedPictureBytes(data); bmp != nil {
			ui.Image(c, bmp).Fill().Fit(ui.Cover)
			return
		}
		ui.Box(c).Fill().Draw(Face)
	})
	return box
}

// AvatarRow is a card linking to the account page: seen with a profile
// picture, a name and a line under it, and a chevron.
func AvatarRow(c *ui.Context, name, sub string) ui.Element {
	row := ui.Row(c).Padding(8, 12).Gap(12).AlignItems(ui.Center)
	RowCard(row)
	row.Children(func() {
		Avatar(c, 40)
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, name).FontSize(14).FontWeight(600).SingleLine().TextColor(White(0.95))
			ui.Text(c, sub).FontSize(11).TextColor(White(0.40))
		})
		Chevron(c)
	})
	return row
}

// InfoRow is a card with a small caption over a bold line, and a chevron:
// the game version of the sidebar.
func InfoRow(c *ui.Context, caption, value string) ui.Element {
	row := ui.Row(c).Padding(10, 12).Gap(12).AlignItems(ui.Center)
	RowCard(row)
	row.Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, caption).FontSize(11).TextColor(White(0.50))
			ui.Text(c, value).FontSize(13).FontWeight(600).SingleLine().TextColor(White(0.95))
		})
		Chevron(c)
	})
	return row
}
