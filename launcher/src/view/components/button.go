package components

import "github.com/egoist/mygo/ui"

// PlayButton is the window's main action: a tall, flat blue button with the
// play triangle and a label. It reports a click, and while busy it shows the
// darker blue of a press and takes no new clicks.
func PlayButton(c *ui.Context, label string, busy bool) (ui.Element, bool) {
	b := ui.ButtonBase(c).Height(54).Radius(16).Gap(8).Center().
		Border(1, White(0.15)).
		Background(Blue).TextColor(OnBlue).
		Shadow(0, 10, 30, 0, ui.RGBA(63, 140, 255, 0.35)).
		Cursor(ui.CursorPointer).Label(label)
	switch {
	case busy:
		b.Background(BluePressed)
	case b.Pressed():
		b.Background(BluePressed)
	case b.Hovered():
		b.Background(BlueHover)
	}
	clicked := b.Clicked() && !busy
	b.Children(func() {
		ui.Icon(c, IconPlay).FontSize(17)
		ui.Text(c, label).FontSize(15).FontWeight(700).LetterSpacing(0.6).SingleLine()
	})
	return b, clicked
}

// buttonBox is the look every small button shares, so that the actions
// standing side by side, as 详情 and 选择, are the same size.
func buttonBox(c *ui.Context, label string) ui.Element {
	return ui.ButtonBase(c).Padding(6, 14).Height(29).Radius(9).Gap(6).Center().
		Cursor(ui.CursorPointer).Label(label)
}

// PrimaryButton is the blue button of dialogs and forms, the theme's accent
// one size down from PlayButton.
func PrimaryButton(c *ui.Context, label string) (ui.Element, bool) {
	b := buttonBox(c, label).Background(Blue).Border(1, White(0.15)).TextColor(OnBlue)
	switch {
	case b.Pressed():
		b.Background(BluePressed)
	case b.Hovered():
		b.Background(BlueHover)
	}
	b.Children(func() { ui.Text(c, label).FontSize(12.5).FontWeight(600).SingleLine() })
	return b, b.Clicked()
}

// GhostButton is a quiet button: a translucent fill and a hairline border,
// lighter under the pointer, as the actions of a section head.
func GhostButton(c *ui.Context, label string) (ui.Element, bool) {
	b := buttonBox(c, label).Background(White(0.06)).Border(1, Hairline).TextColor(White(0.70))
	if b.Hovered() {
		b.Background(White(0.12)).TextColor(Text)
	}
	b.Children(func() { ui.Text(c, label).FontSize(12.5).SingleLine() })
	return b, b.Clicked()
}

// GhostIconButton is GhostButton with an icon in front of its label, as the
// action that opens a folder.
func GhostIconButton(c *ui.Context, icon *ui.SVG, label string) (ui.Element, bool) {
	b := buttonBox(c, label).Background(White(0.06)).Border(1, Hairline).TextColor(White(0.70))
	if b.Hovered() {
		b.Background(White(0.12)).TextColor(Text)
	}
	b.Children(func() {
		ui.Icon(c, icon).FontSize(13).Shrink(0)
		ui.Text(c, label).FontSize(12.5).SingleLine()
	})
	return b, b.Clicked()
}

// IconButton is a button showing only an icon, for a toolbar: give it a
// label so that assistive technology can name it, and a tooltip.
func IconButton(c *ui.Context, icon *ui.SVG, label string) (ui.Element, bool) {
	b := ui.ButtonBase(c).Size(32, 32).Radius(9).Center().
		TextColor(White(0.70)).Cursor(ui.CursorPointer).Label(label).Tooltip(label)
	if b.Hovered() {
		b.Background(White(0.10)).TextColor(Text)
	}
	b.Children(func() { ui.Icon(c, icon).FontSize(16) })
	return b, b.Clicked()
}

func DialogButton(c *ui.Context, label string) (ui.Element, bool) {
	b := buttonBox(c, label).Background(White(0.08)).Border(1, Hairline).TextColor(White(0.80))
	if b.Hovered() {
		b.Background(White(0.14)).TextColor(Text)
	}
	b.Children(func() { ui.Text(c, label).FontSize(12.5).SingleLine() })
	return b, b.Clicked()
}

func DialogPrimary(c *ui.Context, label string) (ui.Element, bool) {
	b := buttonBox(c, label).Background(Blue).Border(1, White(0.15)).TextColor(OnBlue)
	switch {
	case b.Pressed():
		b.Background(BluePressed)
	case b.Hovered():
		b.Background(BlueHover)
	}
	b.Children(func() { ui.Text(c, label).FontSize(12.5).FontWeight(600).SingleLine() })
	return b, b.Clicked()
}
