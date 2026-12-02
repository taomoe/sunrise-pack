package view

import (
	"github.com/egoist/mygo/ui"

	"launcher/view/components"
)

type Modal struct {
	Title    string
	Message  string
	Field    string
	Code     string
	Error    string
	Hint     string
	Link     string
	Confirm  string
	Cancel   string
	NoCancel bool
	Wide     bool
	Prompt   bool
	Open     bool
	OnOK     func(value string)
	OnCopy   func()
	OnClose  func()
}

func (m *Modal) hasField() bool { return m.Prompt }

func (m *Modal) ok() {
	if m.Code != "" {
		if m.OnCopy != nil {
			m.OnCopy()
		}
		return
	}
	m.Open = false
	if m.OnOK != nil {
		m.OnOK(m.Field)
	}
}

func (m *Modal) close() {
	m.Open = false
	if m.OnClose != nil {
		m.OnClose()
	}
}

func (m *Modal) Dialog(c *ui.Context) {
	if !m.Open {
		return
	}
	width, height := c.Size()
	if width <= 0 || height <= 0 {
		width, height = 1024, 640
	}
	ui.DialogBase(c, &m.Open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(4, 2, 10, 0.55))
		if m.Wide {
			panel.Width(width * 0.95).Height(height * 0.9)
		} else {
			panel.Width(min(float32(400), width*0.92)).MaxHeight(height * 0.9)
		}
		panel.Radius(18).
			Background(ui.RGBA(18, 13, 34, 0.96)).
			Border(1, components.White(0.12)).
			Shadow(0, 24, 60, 0, ui.RGBA(0, 0, 0, 0.55))
		panel.Children(func() {
			body := ui.Scroll(c).Grow(1).PaddingX(14)
			body.Children(func() {
				ui.Column(c).Gap(12).PaddingY(16).Children(func() {
					components.Heading(c, m.Title)
					if m.Message != "" {
						ui.Text(c, m.Message).FontSize(12.5).Wrap().TextColor(components.White(0.55))
					}
					if m.Code != "" {
						code := ui.Box(c).FillWidth().Padding(12, 14).Radius(10).Center().
							Background(components.White(0.07)).Border(1, components.White(0.12))
						code.Children(func() {
							ui.Text(c, m.Code).FontSize(21).FontWeight(700).LetterSpacing(4).TextColor(components.Text)
						})
					}
					if m.hasField() {
						field := ui.TextInput(c, &m.Field)
						field.Padding(9, 12).Radius(9).FontSize(13).
							Background(components.White(0.06)).
							Border(1, components.White(0.12))
						if field.Submitted() {
							m.ok()
						}
					}
					if m.Hint != "" {
						ui.Text(c, m.Hint).FontSize(11.5).Wrap().TextColor(components.White(0.50))
					}
					if m.Error != "" {
						ui.Text(c, m.Error).FontSize(11.5).Wrap().TextColor(ui.Hex("#ff8e8e"))
					}
				})
			})
			ui.Row(c).Gap(8).Justify(ui.End).Padding(0, 14, 16, 14).Children(func() {
				if !m.NoCancel {
					if _, clicked := components.DialogButton(c, m.cancelLabel()); clicked {
						m.close()
					}
				}
				if _, clicked := components.DialogPrimary(c, m.confirmLabel()); clicked {
					if m.Link != "" {
						c.OpenURL(m.Link)
					}
					m.ok()
				}
			})
		})
	})
}

func (m *Modal) cancelLabel() string {
	if m.Cancel != "" {
		return m.Cancel
	}
	return "取消"
}

func (m *Modal) confirmLabel() string {
	if m.Confirm != "" {
		return m.Confirm
	}
	return "确定"
}
