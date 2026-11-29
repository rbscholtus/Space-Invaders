package app

import (
	"image"
	"testing"

	"github.com/rbscholtus/Space-Invaders/internal/app/cabinet"
	"github.com/rbscholtus/Space-Invaders/internal/app/input"
)

// A test board: a strip at the left is the fire button, one at the bottom
// the instruction plate, a band across the picture, and the rest is
// elsewhere.
func testTarget(p image.Point) target {
	switch {
	case p.X < 100:
		return target{control: cabinet.Fire}
	case p.Y > 900:
		return target{area: areaPlate}
	case p.Y >= 600 && p.Y < 800:
		return target{area: areaScreen}
	}

	return target{area: areaElsewhere}
}

// run feeds the tracker frames of contacts and returns the last keys and
// every double tap seen.
func run(t *tracker, frames ...[]contact) (input.Keys, []string, float64) {
	var (
		keys    input.Keys
		doubles []string
		zoom    float64
	)

	for _, f := range frames {
		var g gestures

		keys, g = t.update(f, testTarget)
		if g.double != "" {
			doubles = append(doubles, g.double)
		}

		zoom += g.zoom
	}

	return keys, doubles, zoom
}

func at(x, y int) []contact { return []contact{{id: 1, at: image.Pt(x, y)}} }

func TestTrackerHoldsControls(t *testing.T) {
	t.Parallel()

	tr := newTracker(10)

	if keys, _, _ := run(tr, at(50, 50)); !keys.Fire {
		t.Error("a finger on the fire button: not firing")
	}

	if keys, _, _ := run(tr, nil); keys.Fire {
		t.Error("the finger lifted: still firing")
	}

	// A finger that starts elsewhere and slides onto the button presses
	// nothing: it might be a pinch or a stray touch.
	if keys, _, _ := run(tr, at(500, 50), at(50, 50)); keys.Fire {
		t.Error("slid onto the button: firing")
	}
}

func TestTrackerDoubleTap(t *testing.T) {
	t.Parallel()

	tap := [][]contact{at(500, 500), at(500, 500), nil}

	// Two quick taps are a double tap; one isn't.
	frames := append(append(append([][]contact{}, tap...), nil, nil), tap...)
	if _, doubles, _ := run(newTracker(10), frames...); len(doubles) != 1 || doubles[0] != areaElsewhere {
		t.Errorf("two taps: %v, want one double tap elsewhere", doubles)
	}

	if _, doubles, _ := run(newTracker(10), tap...); len(doubles) != 0 {
		t.Errorf("one tap: %v", doubles)
	}

	// Too slow, too far apart, or on different areas: no double tap.
	slow := append(append([][]contact{}, tap...), make([][]contact, doubleFrames+2)...)
	slow = append(slow, tap...)

	far := append(append([][]contact{}, tap...), at(800, 500), nil)
	other := append(append([][]contact{}, tap...), at(500, 950), nil)

	for name, frames := range map[string][][]contact{"slow": slow, "far": far, "other areas": other} {
		if _, doubles, _ := run(newTracker(10), frames...); len(doubles) != 0 {
			t.Errorf("%s: %v, want no double tap", name, doubles)
		}
	}

	// A press held too long, or dragged, isn't a tap.
	long := append(make([][]contact, 0), tap[:1]...)
	for range tapFrames + 2 {
		long = append(long, at(500, 500))
	}

	long = append(long, nil)
	long = append(long, tap...)

	if _, doubles, _ := run(newTracker(10), long...); len(doubles) != 0 {
		t.Errorf("a long press then a tap: %v", doubles)
	}
}

// A click or a tap on the plate inserts a coin, and on the picture pauses
// or resumes, every one: a double tap there is two taps, not a double tap.
func TestTapOnPlateAndPicture(t *testing.T) {
	t.Parallel()

	for name, id := range map[string]int{"mouse": mouseContact, "finger": 1} {
		for _, y := range []int{700, 950} {
			area := testTarget(image.Pt(500, y)).area
			if got := taps(id, 500, y); len(got) != 2 || got[0] != area || got[1] != area {
				t.Errorf("%s: two taps on %s: %v, want two taps and no double tap", name, area, got)
			}
		}

		// Elsewhere, a double click or tap is a double tap.
		if got := taps(id, 500, 500); len(got) != 1 || got[0] != "double:"+areaElsewhere {
			t.Errorf("%s: two taps elsewhere: %v, want one double tap", name, got)
		}
	}
}

func TestTrackerPinch(t *testing.T) {
	t.Parallel()

	two := func(d int) []contact {
		return []contact{{id: 1, at: image.Pt(500-d, 500)}, {id: 2, at: image.Pt(500+d, 500)}}
	}

	_, doubles, zoom := run(newTracker(10), two(50), two(70), two(100), nil)
	if zoom <= 0 || len(doubles) != 0 {
		t.Errorf("fingers apart: zoom %g, doubles %v; want zooming in, no taps", zoom, doubles)
	}

	if _, _, zoom := run(newTracker(10), two(100), two(50)); zoom >= 0 {
		t.Errorf("fingers together: zoom %g, want zooming out", zoom)
	}

	// A finger on a control and one elsewhere: moving and firing, not a
	// pinch.
	mixed := func(x int) []contact {
		return []contact{{id: 1, at: image.Pt(50, 50)}, {id: 2, at: image.Pt(x, 500)}}
	}

	if keys, _, zoom := run(newTracker(10), mixed(300), mixed(600)); zoom != 0 || !keys.Fire {
		t.Errorf("firing while another finger moves: zoom %g, fire %v", zoom, keys.Fire)
	}
}

// taps makes two quick taps at (x, y) with the contact id and returns the gestures
// seen: the area of each tap that acts at once, and "double:" and the area
// for a double tap.
func taps(id, x, y int) []string {
	press := []contact{{id: id, at: image.Pt(x, y)}}
	tr := newTracker(10)

	var seen []string

	for _, f := range [][]contact{press, press, nil, press, press, nil} {
		_, g := tr.update(f, testTarget)
		if g.click != "" {
			seen = append(seen, g.click)
		}

		if g.double != "" {
			seen = append(seen, "double:"+g.double)
		}
	}

	return seen
}

// Every tap is reported with where it went down, both of a double tap
// too; a press on a control is none.
func TestEveryTapReported(t *testing.T) {
	t.Parallel()

	tr := newTracker(10)
	tapsSeen := 0

	for _, f := range [][]contact{at(500, 500), nil, at(500, 500), nil, at(50, 50), nil} {
		_, g := tr.update(f, testTarget)
		if g.tapped {
			tapsSeen++

			if g.tap != image.Pt(500, 500) {
				t.Errorf("a tap at %v, want (500, 500)", g.tap)
			}
		}
	}

	if tapsSeen != 2 {
		t.Errorf("%d taps, want 2 (the double tap's, not the fire button's)", tapsSeen)
	}
}

// After spend, the presses down do nothing: held on a control, they hold
// nothing; lifted, they're no tap. New presses work.
func TestSpend(t *testing.T) {
	t.Parallel()

	tr := newTracker(10)
	both := []contact{{id: 1, at: image.Pt(50, 50)}, {id: 2, at: image.Pt(500, 700)}}

	if keys, _ := tr.update(both, testTarget); !keys.Fire {
		t.Fatal("a finger on the fire button: not firing")
	}

	tr.spend()

	if keys, _ := tr.update(both, testTarget); keys.Fire {
		t.Error("spent: still firing")
	}

	if _, g := tr.update(nil, testTarget); g.tapped || g.click != "" {
		t.Errorf("spent fingers lifted: tap %v, click %q", g.tapped, g.click)
	}

	if keys, _ := tr.update(both[:1], testTarget); !keys.Fire {
		t.Error("a new press on the fire button after spend: not firing")
	}
}
