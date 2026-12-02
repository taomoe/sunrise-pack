package components

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

func Spinner(c *ui.Context, size float32) ui.Element {
	box := ui.Box(c).Size(size, size).Shrink(0).Role(ui.RoleProgress).Label("加载中")
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		const turn = 900
		ms := p.Now().UnixMilli() % turn
		phase := float32(ms) / turn
		p.After(time.Duration(turn-ms) * time.Millisecond)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		width := float32(2.2)
		radius := r.W/2 - width/2
		p.FillPath((&ui.Path{}).Circle(cx, cy, radius), White(0.16))
		const segments = 20
		length := 9
		start := phase * segments
		for i := 0; i < length; i++ {
			t := start + float32(i)
			from := t / segments * 6.2831853
			to := (t + 1.15) / segments * 6.2831853
			alpha := 0.12 + 0.88*float32(i)/float32(length-1)
			path := arcPath(cx, cy, radius, from-1.5707963, to-1.5707963)
			p.StrokePath(path, width, ui.Hex("#9dc0ff").Alpha(alpha))
		}
	})
	return box
}

func arcPath(cx, cy, radius, from, to float32) *ui.Path {
	path := &ui.Path{}
	sweep := to - from
	if sweep < 0 {
		sweep = -sweep
	}
	steps := int(math.Ceil(float64(sweep / 0.12)))
	if steps < 2 {
		steps = 2
	}
	if steps > 360 {
		steps = 360
	}
	for i := 0; i <= steps; i++ {
		at := from + (to-from)*float32(i)/float32(steps)
		x := cx + radius*cosf(at)
		y := cy + radius*sinf(at)
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	return path
}

func cosf(v float32) float32 { return float32(math.Cos(float64(v))) }

func sinf(v float32) float32 { return float32(math.Sin(float64(v))) }
