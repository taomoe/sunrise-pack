//go:build !js

package components

import "github.com/egoist/mygo/ui"

// Scene paints the window's background: a night sky turning to sunset, two
// ridges of hills, and a dark veil over all of it so that the interface stays
// readable. Draw it on the root of the view, under
// everything else.
func Scene(p *ui.Painter, r ui.Rect) {
	p.FillGradient(r, ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#05030e"), At: 0},
			{Color: ui.Hex("#0e0920"), At: 0.22},
			{Color: ui.Hex("#231040"), At: 0.44},
			{Color: ui.Hex("#48205a"), At: 0.61},
			{Color: ui.Hex("#863c62"), At: 0.75},
			{Color: ui.Hex("#d4785b"), At: 0.88},
			{Color: ui.Hex("#f6b477"), At: 1},
		},
	}, 0)

	stars(p, r)

	// A violet glow from the top left corner, a cool veil over the whole
	// window, and a gentle darkening towards the edges.
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0, Y: 0},
		Radius: r.W * 0.7,
		Stops: []ui.GradientStop{
			{Color: ui.RGBA(124, 92, 255, 0.16), At: 0},
			{Color: ui.Transparent, At: 1},
		},
	}, 0)
	p.FillGradient(r, ui.LinearGradient{
		Angle: 155,
		Stops: []ui.GradientStop{
			{Color: ui.RGBA(28, 21, 50, 0.44), At: 0},
			{Color: ui.RGBA(11, 7, 22, 0.62), At: 1},
		},
	}, 0)
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: 0.5, Y: 0.38},
		Stops: []ui.GradientStop{
			{Color: ui.Transparent, At: 0.52},
			{Color: ui.RGBA(4, 2, 10, 0.55), At: 1},
		},
	}, 0)

	// The ridges: the far one first, the near one over it.
	ridge(p, r, 0.30, ui.Hex("#2c1942"), ui.Hex("#1c0f2e"), []float32{
		0.62, 0.47, 0.38, 0.52, 0.44, 0.57, 0.41, 0.49, 0.35, 0.46, 0.56,
	})
	ridge(p, r, 0.19, ui.Hex("#1c0f2f"), ui.Hex("#120a20"), []float32{
		0.48, 0.62, 0.52, 0.66, 0.50, 0.60, 0.46, 0.58, 0.50,
	})
}

// stars scatters a fixed set of faint stars in the upper part of the sky.
func stars(p *ui.Painter, r ui.Rect) {
	field := []struct {
		x, y, radius, alpha float32
	}{
		{0.12, 0.10, 1.6, 0.90}, {0.24, 0.06, 1.1, 0.60}, {0.31, 0.14, 1.5, 0.75},
		{0.43, 0.09, 1.1, 0.50}, {0.56, 0.15, 1.1, 0.65}, {0.64, 0.05, 2.0, 0.80},
		{0.72, 0.12, 1.1, 0.55}, {0.83, 0.07, 1.6, 0.80}, {0.92, 0.16, 1.1, 0.50},
		{0.06, 0.20, 1.1, 0.45}, {0.47, 0.04, 1.5, 0.70}, {0.77, 0.21, 1.1, 0.40},
		{0.18, 0.25, 1.0, 0.30}, {0.69, 0.27, 1.0, 0.28},
	}
	for _, s := range field {
		p.FillPath((&ui.Path{}).Circle(r.X+r.W*s.x, r.Y+r.H*s.y, s.radius), White(s.alpha))
	}
}

// ridge fills a ridge of hills along the bottom of the window: height is
// its share of the window, and steps are the y of each plateau as a share
// of the ridge's height, from left to right.
func ridge(p *ui.Painter, r ui.Rect, height float32, from, to ui.Color, steps []float32) {
	h := r.H * height
	y0 := r.Y + r.H*(1-height)
	step := r.W / float32(len(steps))

	path := (&ui.Path{}).MoveTo(r.X, r.Y+r.H)
	path.LineTo(r.X, y0+h*steps[0])
	for i, s := range steps {
		y := y0 + h*s
		path.LineTo(r.X+float32(i)*step, y)
		path.LineTo(r.X+float32(i+1)*step, y)
	}
	path.LineTo(r.X+r.W, r.Y+r.H)
	path.Close()

	p.FillPathGradient(path, ui.LinearGradient{Angle: 180, From: from, To: to})
}
