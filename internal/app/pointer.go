package app

import (
	"image"
	"math"

	"github.com/rbscholtus/Space-Invaders/internal/app/cabinet"
	"github.com/rbscholtus/Space-Invaders/internal/app/input"
)

// This file turns fingers and the mouse into the cabinet's controls and
// gestures (DESIGN §11.1, §13). It holds no Ebitengine state, so it can be
// tested directly: the game hands it what is held down each frame.

// mouseContact is the contact id of the mouse's left button.
const mouseContact = -1

// contact is a finger, or the mouse's left button, held down.
type contact struct {
	id int
	at image.Point // window pixels
}

// Areas a tap or double tap means something on (DESIGN §11.1).
const (
	areaPlate     = "plate"     // the instruction plate: a coin, with one tap
	areaMarquee   = "marquee"   // the settings (M5d)
	areaElsewhere = "elsewhere" // back to the frame
	areaLock      = "lock"      // the coin door's lock: the settings, with one tap
	areaScreen    = "screen"    // the picture: pause or resume, with one tap
)

// target is what's under a point: a control's id, or else an area.
type target struct {
	control string // a cabinet control's id (or a touch button's), "" if none
	area    string // areaPlate, areaScreen, areaMarquee, areaLock or areaElsewhere
}

// Gesture timing, in frames (60 a second), and the pinch's strength.
const (
	tapFrames    = 18  // a press shorter than 0.3 s can be a tap
	doubleFrames = 24  // a second tap within 0.4 s makes a double tap
	pinchGain    = 1.5 // zoom per e-fold of the fingers' distance
)

// gestures is what happened this frame, besides the controls held.
type gestures struct {
	tapped bool        // a tap or click ended (not on a control): every one, double taps' too
	tap    image.Point // where it went down
	click  string      // the area tapped or clicked once (the lock, the plate or the picture), or ""
	double string      // the area double-tapped or double-clicked, or ""
	zoom   float64     // how much the fingers zoomed in (out when negative)
}

// press is a contact being followed since it went down.
type press struct {
	start   image.Point
	frame   int
	control bool // it started on a control: it presses controls, never taps
	moved   bool // it moved too far to be a tap
	spent   bool // it was down when the mode changed: it does nothing (spend)
}

// tracker follows the contacts from frame to frame.
type tracker struct {
	slop    int // pixels a tap may move, and two taps may be apart (twice this)
	frame   int
	presses map[int]*press

	lastTap   image.Point
	lastArea  string
	lastFrame int // when the last tap ended; 0: none waiting
	pinch     float64
}

func newTracker(slop int) *tracker {
	return &tracker{slop: slop, presses: map[int]*press{}}
}

// update takes the contacts held this frame and what's under a point, and
// returns the controls held and the gestures.
func (t *tracker) update(contacts []contact, at func(image.Point) target) (input.Keys, gestures) {
	t.frame++

	var (
		keys input.Keys
		g    gestures
	)

	t.ended(contacts, at, &g)

	free := 0 // contacts that aren't on controls: a pinch's fingers

	for _, c := range contacts {
		p, ok := t.presses[c.id]
		if !ok {
			p = &press{start: c.at, frame: t.frame, control: at(c.at).control != ""}
			t.presses[c.id] = p
		}

		if d := c.at.Sub(p.start); d.X*d.X+d.Y*d.Y > t.slop*t.slop {
			p.moved = true
		}

		switch {
		case p.spent:
		case p.control:
			hold(&keys, at(c.at).control)
		default:
			free++
		}
	}

	g.zoom = t.pinchZoom(contacts, free)

	return keys, g
}

// ended finds the contacts that went up, and the taps and double taps
// among them.
func (t *tracker) ended(contacts []contact, at func(image.Point) target, g *gestures) {
	for id, p := range t.presses {
		if holding(contacts, id) {
			continue
		}

		delete(t.presses, id)

		if p.spent || p.control || p.moved || t.frame-p.frame > tapFrames {
			continue
		}

		g.tapped, g.tap = true, p.start
		area := at(p.start).area

		// One tap or click on the lock opens the settings, on the plate is
		// a coin, and on the picture pauses or resumes, each time.
		if area == areaLock || area == areaPlate || area == areaScreen {
			g.click = area

			continue
		}

		d := p.start.Sub(t.lastTap)

		if t.lastFrame > 0 && t.frame-t.lastFrame <= doubleFrames && area == t.lastArea &&
			d.X*d.X+d.Y*d.Y <= 4*t.slop*t.slop {
			g.double, t.lastFrame = area, 0

			continue
		}

		t.lastTap, t.lastArea, t.lastFrame = p.start, area, t.frame
	}
}

// spend makes every contact down now do nothing more, held or lifted: a
// press belongs to the mode it started in (DESIGN §13). It also forgets a
// tap waiting to become a double tap.
func (t *tracker) spend() {
	for _, p := range t.presses {
		p.spent = true
	}

	t.lastFrame = 0
}

// pinchZoom follows two fingers held away from the controls: how much
// further apart they moved this frame, as zoom.
func (t *tracker) pinchZoom(contacts []contact, free int) float64 {
	if free != 2 || len(contacts) != 2 {
		t.pinch = 0

		return 0
	}

	for _, c := range contacts {
		t.presses[c.id].moved = true // a pinch isn't a tap
	}

	d := math.Hypot(float64(contacts[0].at.X-contacts[1].at.X), float64(contacts[0].at.Y-contacts[1].at.Y))
	prev := t.pinch
	t.pinch = d

	if prev <= 0 || d <= 0 {
		return 0
	}

	return math.Log(d/prev) * pinchGain
}

func holding(contacts []contact, id int) bool {
	for _, c := range contacts {
		if c.id == id {
			return true
		}
	}

	return false
}

// hold presses the key a control stands for: a coin slot is the coin.
func hold(k *input.Keys, id string) {
	switch id {
	case cabinet.Left:
		k.Left = true
	case cabinet.Right:
		k.Right = true
	case cabinet.Fire:
		k.Fire = true
	case cabinet.Start1:
		k.Start1 = true
	case cabinet.Start2:
		k.Start2 = true
	case cabinet.Coin1, cabinet.Coin2:
		k.Coin = true
	}
}
