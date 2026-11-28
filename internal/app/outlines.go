package app

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/rbscholtus/Space-Invaders/internal/app/cabinet"
)

// Outlines show where the controls and areas answer to the mouse and
// touch, to check them by eye (F3, -targets, ?targets): cyan where a
// control answers (at least minTouchTarget from its centre), red its
// drawn size and the picture, yellow the areas a click or double tap
// means something on, green the frame and magenta the touch screens'
// closest zoom (Reach).

// Outline colours.
var (
	outlineHit   = color.RGBA{R: 0x30, G: 0xE0, B: 0xFF, A: 0xFF} //nolint:gochecknoglobals // read-only colour
	outlineDrawn = color.RGBA{R: 0xFF, G: 0x30, B: 0x30, A: 0xFF} //nolint:gochecknoglobals // read-only colour
	outlineArea  = color.RGBA{R: 0xFF, G: 0xE0, B: 0x30, A: 0xFF} //nolint:gochecknoglobals // read-only colour
	outlineFrame = color.RGBA{R: 0x40, G: 0xFF, B: 0x60, A: 0xFF} //nolint:gochecknoglobals // read-only colour
	outlineReach = color.RGBA{R: 0xFF, G: 0x40, B: 0xFF, A: 0xFF} //nolint:gochecknoglobals // read-only colour
)

// drawOutlines draws the outlines over everything else.
func (g *Game) drawOutlines(dst *ebiten.Image) {
	width := float32(max(1, 2*g.scale))
	stroke := func(r image.Rectangle, c color.Color) {
		vector.StrokeRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), width, c, true)
	}

	stroke(g.lay.tube, outlineDrawn)

	for _, b := range g.lay.pad.buttons {
		stroke(b.r, outlineHit)
	}

	cab := g.cabinet.cab
	if g.lay.view != ViewCabinet || cab == nil {
		return
	}

	l := g.lay
	stroke(l.rect(cab.Frame), outlineFrame)
	stroke(l.rect(cab.Reach), outlineReach)
	stroke(l.rect(cab.Plate), outlineArea)
	stroke(l.rect(cab.Marquee), outlineArea)

	minR := minTouchTarget * g.scale / l.k

	for _, c := range cab.Controls {
		stroke(l.rect(c.Bounds()), outlineDrawn)

		if !c.Round() {
			b := c.Bounds()
			gx, gy := max(0, minR-b.W/2), max(0, minR-b.H/2) // as HitTest grows a slot
			stroke(l.rect(cabinet.Rect{X: b.X - gx, Y: b.Y - gy, W: b.W + 2*gx, H: b.H + 2*gy}), outlineHit)

			continue
		}

		cx, cy := c.Centre()
		x, y := float64(l.cabinet.Min.X)+cx*l.k, float64(l.cabinet.Min.Y)+cy*l.k
		vector.StrokeCircle(dst, float32(x), float32(y), float32(max(c.R, minR)*l.k), width, outlineHit, true)
	}
}
