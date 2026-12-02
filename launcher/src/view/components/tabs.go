package components

import "github.com/egoist/mygo/ui"

// Itoa formats a small non-negative int, as the counts beside the tabs.
func Itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [8]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}

// Tab is one tab: its label, and a count drawn beside it as plain text.
type Tab struct {
	Label string
	// Count is drawn after the label as plain text; zero shows none.
	Count int
	// ShowZero draws a count of zero too, as a library section with
	// nothing in it yet.
	ShowZero bool
}

// TabBar is the window's main tabs: a row in which the chosen tab is filled
// and the others lighten under the pointer.
func TabBar(c *ui.Context, selected *int, key any, tabs []string) ui.Element {
	parts := ui.TabsBase(c.Key(key), selected, len(tabs))
	parts.List.Gap(2).AlignItems(ui.Center).Children(func() {
		for i, name := range tabs {
			tab := parts.Tab(i).Padding(8, 15).Radius(9).Cursor(ui.CursorPointer)
			if i == *selected {
				tab.Background(White(0.10)).Border(1, White(0.07)).TextColor(Text)
			} else {
				tab.TextColor(White(0.55))
				if tab.Hovered() {
					tab.Background(White(0.05)).TextColor(ui.Hex("#e9e3ff"))
				}
			}
			tab.Children(func() {
				ui.Text(c, name).FontSize(13).FontWeight(500)
			})
		}
	})
	return parts.List
}

// SegTabs is a segmented control, as the library's, in which each tab may
// show a count beside its label as plain text, without a filled pill.
func SegTabs(c *ui.Context, selected *int, key any, tabs []Tab) ui.Element {
	parts := ui.SegmentedBase(c.Key(key), selected, len(tabs))
	parts.Track.Padding(2).Gap(2).Radius(12).
		Background(ui.RGBA(0, 0, 0, 0.20)).Border(1, Hairline).
		Children(func() {
			for i, tab := range tabs {
				part := parts.Segment(i).Padding(6, 12).Gap(6).Radius(8).Cursor(ui.CursorPointer)
				chosen := i == *selected
				if chosen {
					part.Background(White(0.12)).Border(1, White(0.06)).TextColor(Text)
				} else {
					part.TextColor(White(0.55))
					if part.Hovered() {
						part.TextColor(Text)
					}
				}
				part.Children(func() {
					ui.Text(c, tab.Label).FontSize(12.5)
					if tab.Count > 0 || tab.ShowZero {
						count := ui.Text(c, Itoa(tab.Count)).FontSize(11).FontWeight(600)
						if chosen {
							count.TextColor(White(0.75))
						} else {
							count.TextColor(White(0.40))
						}
					}
				})
			}
		})
	return parts.Track
}
