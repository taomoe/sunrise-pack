package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func PageTransition(e ui.Element) ui.Element {
	e.Transition(ui.ElementTransition{
		Duration: 260 * time.Millisecond,
		Ease:     ui.EaseOut,
		Enter:    &ui.Motion{Y: 24, Opacity: 0},
		Exit:     &ui.Motion{Y: 16, Opacity: 0},
	})
	return e
}

func Rise(e ui.Element, i int) ui.Element {
	if i > 8 {
		i = 8
	}
	e.Transition(ui.ElementTransition{
		Animation: &ui.Animation{
			Duration: 240 * time.Millisecond,
			Ease:     ui.EaseOut,
			Delay:    time.Duration(i) * 35 * time.Millisecond,
		},
		ExitDelay: -1,
		Enter:     &ui.Motion{Y: 18, Opacity: 0},
		Exit:      &ui.Motion{Y: 10, Opacity: 0},
	})
	return e
}

func SectionTransition(e ui.Element, dir int) ui.Element {
	if dir == 0 {
		dir = 1
	}
	shift := float32(dir)
	e.Transition(ui.ElementTransition{
		Duration: 200 * time.Millisecond,
		Ease:     ui.EaseOut,
		Enter:    &ui.Motion{X: 16 * shift, Opacity: 0},
		Exit:     &ui.Motion{X: -10 * shift, Opacity: 0},
	})
	return e
}
