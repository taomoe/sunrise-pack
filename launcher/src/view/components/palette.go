// Package components holds the launcher's reusable pieces: the palette and
// theme, the glass cards and panels, the tab bars, the primary action
// button, the pixel avatar and the scene behind the window.
//
// They are view functions as any other: they take a *ui.Context and build
// elements, so they hold no state of their own and run in tests without a
// window. The window's layout composes them (see package view).
package components

import "github.com/egoist/mygo/ui"

// The palette: a dark purple night with a sunset at the bottom of the
// window, glass cards over it, and a flat blue for the main action.
var (
	// Text, Muted and Faint are the three steps of text: the main one,
	// secondary text, and captions, counts and chevrons.
	Text  = ui.Hex("#f4f1ff")
	Muted = ui.RGBA(255, 255, 255, 0.55)
	Faint = ui.RGBA(255, 255, 255, 0.35)
	// OnBlue is text on the accent.
	OnBlue = ui.Hex("#ffffff")

	// Glass fills the cards of the sidebar, GlassHover lightens them under
	// the pointer, and GlassBorder outlines both.
	Glass       = ui.RGBA(255, 255, 255, 0.045)
	GlassHover  = ui.RGBA(255, 255, 255, 0.075)
	GlassBorder = ui.RGBA(255, 255, 255, 0.07)
	// Hairline is the border of panels and the divider of the window.
	Hairline = ui.RGBA(255, 255, 255, 0.10)
	// PanelFill fills the big content panels: a dark glass, so that what
	// they show stays readable over the bright part of the scene.
	PanelFill = ui.RGBA(10, 6, 20, 0.38)
	// RowFill fills the rows of the manager's lists, dark enough to stay
	// readable over the bright part of the scene; RowHover lightens them
	// under the pointer, and RowChosen marks the one in use.
	RowFill   = ui.RGBA(12, 8, 24, 0.52)
	RowHover  = ui.RGBA(20, 14, 38, 0.62)
	RowChosen = ui.RGBA(26, 19, 48, 0.68)

	// Blue colors the main action: flat, with no gradient.
	Blue        = ui.Hex("#3f8cff")
	BlueHover   = ui.Hex("#5b9dff")
	BluePressed = ui.Hex("#2f7ae8")
)

// White is a white at the given opacity: text and fills over the backdrop.
func White(a float32) ui.Color { return ui.RGBA(255, 255, 255, a) }

// Theme returns the window's theme: the dark theme in the design's colors.
func Theme() *ui.Theme {
	t := *ui.DarkTheme()
	t.Background = ui.Hex("#0b0716")
	t.Surface = ui.RGBA(255, 255, 255, 0.06)
	t.SurfaceHover = ui.RGBA(255, 255, 255, 0.12)
	t.SurfacePressed = ui.RGBA(255, 255, 255, 0.16)
	t.Border = Hairline
	t.Text = Text
	t.TextMuted = Muted
	t.Accent = Blue
	t.AccentHover = BlueHover
	t.AccentPressed = BluePressed
	t.AccentText = OnBlue
	// Keep the accent in a window that is not the active one: the UI is
	// drawn over a scene, as a launcher's panel is.
	t.InactiveAccent = Blue
	t.Selection = ui.RGBA(63, 140, 255, 0.35)
	t.Focus = ui.RGBA(63, 140, 255, 0.65)
	t.Scrollbar = ui.RGBA(255, 255, 255, 0.16)
	t.ScrollbarWidth = 8
	t.Radius = 9
	t.Spacing = 4
	t.FontSize = 13
	return &t
}
