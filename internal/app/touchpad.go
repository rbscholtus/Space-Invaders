package app

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/rbscholtus/Space-Invaders/internal/app/cabinet"
	"github.com/rbscholtus/Space-Invaders/internal/app/font"
	"github.com/rbscholtus/Space-Invaders/internal/app/input"
)

// The touch buttons of the screen view on touch screens (DESIGN §13): the
// cabinet's controls, drawn in code beside or under the picture. Every
// finger counts, so moving and firing work together.

// padButton is one touch button: a cabinet control's id (the coin is
// cabinet.Coin1) and where it is.
type padButton struct {
	id    string
	label string
	r     image.Rectangle
}

// touchPad is the touch buttons; empty when not shown.
type touchPad struct {
	buttons []padButton
}

// at returns the id of the button under p, or "".
func (p touchPad) at(pt image.Point) string {
	for _, b := range p.buttons {
		if pt.In(b.r) {
			return b.id
		}
	}

	return ""
}

// The touch layout's proportions.
const (
	padPortraitShare  = 0.4  // of a portrait window's height, under the picture
	padLandscapeShare = 0.22 // of a landscape window's width, at least, each side of the picture
	padSmallShare     = 0.3  // of the pad's height, for the coin and start buttons
	padFill           = 0.8  // of a cell, for its button
	padLabelWidth     = 1.3  // a label's widest, as a share of the key's radius
)

// screenWithPad is the screen view with touch buttons: under the picture
// in a portrait window, either side of it in a landscape one. Left and
// right are for the left thumb, fire for the right; the start buttons
// (together, on the left) and the coin (on the right) are smaller, above
// them.
func screenWithPad(w, h int) layout {
	if h > w {
		padH := int(float64(h) * padPortraitShare)
		tube := fitTube(w, h-padH)
		pad := image.Rect(0, tube.Max.Y, w, h)
		smallH := int(float64(pad.Dy()) * padSmallShare)
		small := image.Rect(pad.Min.X, pad.Min.Y, pad.Max.X, pad.Min.Y+smallH)
		big := image.Rect(pad.Min.X, small.Max.Y, pad.Max.X, pad.Max.Y)
		half := big.Min.X + big.Dx()/2

		return layout{view: ViewScreen, tube: tube, pad: touchPad{buttons: append(
			sameSize(cells(small, padStart1, padStart2, padGap, padCoin)),
			append(
				cells(image.Rect(big.Min.X, big.Min.Y, half, big.Max.Y), padLeft, padRight),
				cells(image.Rect(half, big.Min.Y, big.Max.X, big.Max.Y), padFire)...)...,
		)}}
	}

	col := int(float64(w) * padLandscapeShare)
	tube := fitTube(w-2*col, h).Add(image.Pt(col, 0))
	col = tube.Min.X
	left, right := image.Rect(0, 0, col, h), image.Rect(tube.Max.X, 0, w, h)
	smallH := int(float64(h) * padSmallShare)

	top := func(r image.Rectangle) image.Rectangle { return image.Rect(r.Min.X, r.Min.Y, r.Max.X, smallH) }
	bottom := func(r image.Rectangle) image.Rectangle { return image.Rect(r.Min.X, smallH, r.Max.X, r.Max.Y) }

	// The start buttons together on the left, the coin at the right.
	buttons := sameSize(append(cells(top(left), padStart1, padStart2), cells(top(right), padGap, padCoin)...))
	buttons = append(buttons, cells(bottom(left), padLeft, padRight)...)
	buttons = append(buttons, cells(bottom(right), padFire)...)

	return layout{view: ViewScreen, tube: tube, pad: touchPad{buttons: buttons}}
}

// forMenu is the pad while the settings card shows: < and > change the
// value and FIRE, labelled NEXT, goes to the next item; the coin and start
// buttons, which do nothing there, are left out.
func (p touchPad) forMenu() touchPad {
	var out touchPad

	for _, b := range p.buttons {
		switch b.id {
		case cabinet.Left, cabinet.Right:
			out.buttons = append(out.buttons, b)
		case cabinet.Fire:
			b.label = "NEXT"
			out.buttons = append(out.buttons, b)
		}
	}

	return out
}

// The touch buttons.
var (
	padCoin   = padButton{id: cabinet.Coin1, label: "COIN"} //nolint:gochecknoglobals // read-only
	padStart1 = padButton{id: cabinet.Start1, label: "1P"}  //nolint:gochecknoglobals // read-only
	padStart2 = padButton{id: cabinet.Start2, label: "2P"}  //nolint:gochecknoglobals // read-only
	padLeft   = padButton{id: cabinet.Left, label: "<"}     //nolint:gochecknoglobals // read-only
	padRight  = padButton{id: cabinet.Right, label: ">"}    //nolint:gochecknoglobals // read-only
	padFire   = padButton{id: cabinet.Fire, label: "FIRE"}  //nolint:gochecknoglobals // read-only
	// padGap takes a cell and leaves it empty.
	padGap = padButton{} //nolint:gochecknoglobals // read-only
)

// cells splits area into equal cells side by side, one per button, each
// button a square filling padFill of its cell, centred; a padGap's cell
// stays empty.
func cells(area image.Rectangle, buttons ...padButton) []padButton {
	out := make([]padButton, 0, len(buttons))

	for i, b := range buttons {
		if b.id == "" {
			continue
		}

		x0 := area.Min.X + area.Dx()*i/len(buttons)
		x1 := area.Min.X + area.Dx()*(i+1)/len(buttons)
		side := int(float64(min(x1-x0, area.Dy())) * padFill)
		cx, cy := (x0+x1)/2, area.Min.Y+area.Dy()/2
		b.r = image.Rect(cx-side/2, cy-side/2, cx+side/2, cy+side/2)
		out = append(out, b)
	}

	return out
}

// sameSize shrinks the buttons to the smallest of them, each keeping its
// centre: the coin and start buttons are one size, however their cells
// fall.
func sameSize(buttons []padButton) []padButton {
	side := 0
	for i, b := range buttons {
		if i == 0 || b.r.Dx() < side {
			side = b.r.Dx()
		}
	}

	for i, b := range buttons {
		c := b.r.Min.Add(b.r.Size().Div(2))
		buttons[i].r = image.Rect(c.X-side/2, c.Y-side/2, c.X+side/2, c.Y+side/2)
	}

	return buttons
}

// Touch button colours.
var (
	padKey     = color.RGBA{R: 0x30, G: 0x30, B: 0x38, A: 0xFF} //nolint:gochecknoglobals // read-only colour
	padPressed = color.RGBA{R: 0x80, G: 0x80, B: 0x90, A: 0xFF} //nolint:gochecknoglobals // read-only colour
	padRing    = color.RGBA{R: 0x70, G: 0x70, B: 0x80, A: 0xFF} //nolint:gochecknoglobals // read-only colour
)

// padView draws the touch buttons. It redraws them into its image only
// when the layout or the buttons held change: antialiased paths are slow
// to draw every frame, especially without a GPU (as Chippie found).
type padView struct {
	img    *ebiten.Image
	labels map[string]*ebiten.Image
	drawn  touchPad
	held   uint8 // bit i: button i was held when last drawn
	stale  bool
	op     ebiten.DrawImageOptions
}

// draw draws the pad over dst (the window's size), the buttons held
// pressed in.
func (v *padView) draw(dst *ebiten.Image, pad touchPad, keys input.Keys) {
	if len(pad.buttons) == 0 {
		return
	}

	b := dst.Bounds()
	if v.img == nil || v.img.Bounds().Size() != b.Size() {
		if v.img != nil {
			v.img.Deallocate()
		}

		v.img = ebiten.NewImage(b.Dx(), b.Dy())
		v.stale = true
	}

	var mask uint8

	for i, btn := range pad.buttons {
		if held(keys, btn.id) {
			mask |= 1 << i
		}
	}

	if v.stale || mask != v.held || !samePad(pad, v.drawn) {
		v.img.Clear()

		for i, btn := range pad.buttons {
			v.paint(btn, mask&(1<<i) != 0)
		}

		v.stale, v.held, v.drawn = false, mask, pad
	}

	dst.DrawImage(v.img, nil)
}

// paint draws one button: a round key with its label.
func (v *padView) paint(b padButton, pressed bool) {
	fill := padKey
	if pressed {
		fill = padPressed
	}

	cx, cy := float32(b.r.Min.X+b.r.Dx()/2), float32(b.r.Min.Y+b.r.Dy()/2)
	r := float32(b.r.Dx()) / 2
	vector.FillCircle(v.img, cx, cy, r, fill, true)
	vector.StrokeCircle(v.img, cx, cy, r-1, max(2, r/20), padRing, true)

	label := v.label(b.label)
	lb := label.Bounds()
	// Whole pixels of the game's font, as tall as a quarter of the key,
	// and no wider than most of it.
	scale := float64(max(1, min(int(r/2/float32(font.CellHeight)), int(padLabelWidth*r/float32(lb.Dx())))))

	v.op.GeoM.Reset()
	v.op.GeoM.Scale(scale, scale)
	v.op.GeoM.Translate(float64(cx)-float64(lb.Dx())*scale/2, float64(cy)-float64(lb.Dy())*scale/2)
	v.img.DrawImage(label, &v.op)
}

// label returns the text drawn in the game's font, white, made once.
func (v *padView) label(text string) *ebiten.Image {
	if img, ok := v.labels[text]; ok {
		return img
	}

	if v.labels == nil {
		v.labels = map[string]*ebiten.Image{}
	}

	w, h := font.Width(text), font.CellHeight
	lit := make([]byte, w*h)
	font.Draw(lit, w, 0, 0, text)

	rgba := image.NewRGBA(image.Rect(0, 0, w, h))

	for i, on := range lit {
		if on != 0 {
			copy(rgba.Pix[4*i:4*i+4], []byte{0xFF, 0xFF, 0xFF, 0xFF})
		}
	}

	img := ebiten.NewImageFromImage(rgba)
	v.labels[text] = img

	return img
}

func samePad(a, b touchPad) bool {
	if len(a.buttons) != len(b.buttons) {
		return false
	}

	for i := range a.buttons {
		if a.buttons[i] != b.buttons[i] {
			return false
		}
	}

	return true
}
