package components

import "github.com/egoist/mygo/ui"

var IconMicrosoft = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="#f25022" d="M1 1h6.6v6.6H1z"/><path fill="#7fba00" d="M8.4 1H15v6.6H8.4z"/><path fill="#00a4ef" d="M1 8.4h6.6V15H1z"/><path fill="#ffb900" d="M8.4 8.4H15V15H8.4z"/></svg>`))

func Badge(c *ui.Context, label string) ui.Element {
	b := ui.Box(c).Padding(3, 9).Radius(999).Center().
		Background(ui.RGBA(63, 140, 255, 0.20)).
		Border(1, ui.RGBA(63, 140, 255, 0.45))
	b.Children(func() {
		ui.Text(c, label).FontSize(11).FontWeight(600).TextColor(ui.Hex("#b9d3ff"))
	})
	return b
}
