package components

import "github.com/egoist/mygo/ui"

// Icons are line and pixel SVGs drawn by the view.
var (
	// IconPlay is the triangle of the play button.
	IconPlay = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18" fill="currentColor"><path d="M6 3.2c0-.8.86-1.28 1.52-.86l7 4.8c.6.41.6 1.31 0 1.72l-7 4.8C6.86 14.08 6 13.6 6 12.8V3.2Z"/></svg>`))
	// IconFolder is the folder of the buttons that open a local one.
	IconFolder = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M1.9 4.3c0-.7.6-1.3 1.3-1.3h2.6l1.5 1.7h5.5c.7 0 1.3.6 1.3 1.3v5.7c0 .7-.6 1.3-1.3 1.3H3.2c-.7 0-1.3-.6-1.3-1.3V4.3Z"/></svg>`))
	// IconBox is the picture of a mod that ships no icon: a small crate.
	IconBox = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"><path d="M8 1.9l5.3 2.7v6.8L8 14.1l-5.3-2.7V4.6L8 1.9Z"/><path d="M2.7 4.6L8 7.3l5.3-2.7M8 7.3v6.8"/></svg>`))
	// IconUp is the arrow of an action that goes back to the top.
	IconUp = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M7 11.5V2.8M2.9 6.9 7 2.8l4.1 4.1"/></svg>`))
	// IconNext is the chevron of a row that opens something.
	IconNext = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M5 2.5 9.5 7 5 11.5"/></svg>`))
)

// Chevron is IconNext at the size and color the rows use.
func Chevron(c *ui.Context) ui.Element {
	return ui.Icon(c, IconNext).FontSize(14).TextColor(Faint)
}

// IconServer is the default icon of a server that ships none: a small rack.
var IconServer = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"><rect x="2.2" y="2.2" width="11.6" height="4.4" rx="1.2"/><rect x="2.2" y="9.4" width="11.6" height="4.4" rx="1.2"/><path d="M4.6 4.4h.01M4.6 11.6h.01"/></svg>`))

var defaultServerIcon []byte

// SetDefaultServerIcon gives ServerIcon the game's own missing-icon picture,
// textures/misc/unknown_server.png, for a server that ships none.
func SetDefaultServerIcon(data []byte) {
	if len(data) > 0 {
		defaultServerIcon = data
	}
}

// ServerIcon is the icon of a server row: its own picture, else the game's
// default one, else a plain rack.
func ServerIcon(c *ui.Context, data []byte, size float32) ui.Element {
	box := ui.Box(c).Size(size, size).Radius(8).Clip().Center().
		Background(ui.RGBA(10, 6, 20, 0.55)).Border(1, Hairline)
	box.Children(func() {
		if bmp := PictureBytes(data); bmp != nil {
			ui.Image(c, bmp).Size(size, size).Fit(ui.Cover)
			return
		}
		if bmp := PictureBytes(defaultServerIcon); bmp != nil {
			ui.Image(c, bmp).Size(size, size).Fit(ui.Cover)
			return
		}
		ui.Icon(c, IconServer).FontSize(size * 0.55).TextColor(White(0.30))
	})
	return box
}
