package components

import "github.com/egoist/mygo/ui"

func ProgressRing(c *ui.Context, size, thickness float32, fraction float32) ui.Element {
	box := ui.Box(c).Size(size, size).Shrink(0).Role(ui.RoleProgress)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius := r.W/2 - thickness/2
		p.FillPath((&ui.Path{}).Circle(cx, cy, radius), White(0.16))
		share := fraction
		if share < 0 {
			share = 0
		}
		if share > 1 {
			share = 1
		}
		if share > 0.0005 {
			from := float32(-1.5707963)
			to := from + share*6.2831853
			p.StrokePath(arcPath(cx, cy, radius, from, to), thickness, ui.Hex("#9dc0ff"))
		}
	})
	return box
}

func CancelButton(c *ui.Context, size float32) (ui.Element, bool) {
	b := ui.ButtonBase(c).Size(size, size).Radius(size / 2).Center().
		Cursor(ui.CursorPointer).Label("取消下载").Tooltip("取消下载")
	b.Background(ui.RGBA(255, 255, 255, 0.10)).Border(1, White(0.18))
	if b.Hovered() {
		b.Background(ui.RGBA(255, 110, 110, 0.22)).BorderColor(ui.RGBA(255, 140, 140, 0.55))
	}
	b.Children(func() {
		ui.Icon(c, IconClose).FontSize(size * 0.42).TextColor(White(0.85))
	})
	return b, b.Clicked()
}

var IconClose = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M4.4 4.4 11.6 11.6M11.6 4.4 4.4 11.6"/></svg>`))

func ProgressBar(c *ui.Context, fraction float32) ui.Element {
	track := ui.Box(c).FillWidth().Height(3).Radius(2).Shrink(0)
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, White(0.12), 2)
		share := fraction
		if share < 0 {
			share = 0
		}
		if share > 1 {
			share = 1
		}
		if share > 0.0005 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * share, H: r.H}, ui.Hex("#9dc0ff"), 2)
		}
	})
	return track
}
