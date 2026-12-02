package components

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const skeletonTurn = 1400

func Skeleton(c *ui.Context, width, height, radius float32) ui.Element {
	box := ui.Box(c).Width(width).Height(height).Radius(radius).Shrink(0)
	box.Loop("skeleton", skeletonTurn*time.Millisecond, ui.Linear)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		ms := p.Now().UnixMilli() % skeletonTurn
		p.After(120 * time.Millisecond)
		phase := float32(ms) / skeletonTurn
		wave := 0.5 - 0.5*cosf(phase*6.2831853)
		base := White(0.055 + 0.075*wave)
		p.Fill(r, base, radius)
		if r.W > 24 && r.H > 4 {
			start := r.X - r.W*0.7 + 2.2*r.W*phase
			band := &ui.Path{}
			band.MoveTo(start, r.Y+r.H)
			band.LineTo(start+r.W*0.42, r.Y)
			band.LineTo(start+r.W*0.62, r.Y)
			band.LineTo(start+r.W*0.20, r.Y+r.H)
			band.Close()
			p.Clip(r, radius, func() { p.FillPath(band, White(0.05)) })
		}
	})
	return box
}

func SkeletonText(c *ui.Context, width, height float32) ui.Element {
	return Skeleton(c, width, height, height/2)
}
