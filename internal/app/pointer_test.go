package app

import (
	"image"
	"testing"

	"github.com/rbscholtus/Space-Invaders/internal/app/cabinet"
	"github.com/rbscholtus/Space-Invaders/internal/app/input"
)

// A test board: the left half of the window is the fire button, a strip at
// the bottom is the instruction plate, and the rest is elsewhere.
func testTarget(p image.Point) target {
	switch {
	case p.X < 100:
		return target{control: cabinet.Fire}
	case p.Y > 900:
		return target{area: areaPlate}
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

// A click or a tap on the plate inserts a coin, every one: a double tap
// is two coins, not a double tap.
func TestTapOnPlate(t *testing.T) {
	t.Parallel()

	for name, id := range map[string]int{"mouse": mouseContact, "finger": 1} {
		click := func(x, y int) [][]contact {
			return [][]contact{{{id: id, at: image.Pt(x, y)}}, {{id: id, at: image.Pt(x, y)}}, nil}
		}

		tr := newTracker(10)
		clicks := 0

		for _, f := range append(click(500, 950), click(500, 950)...) {
			_, g := tr.update(f, testTarget)
			if g.click == areaPlate {
				clicks++
			}

			if g.double != "" {
				t.Errorf("%s: two taps on the plate: a double tap too", name)
			}
		}

		if clicks != 2 {
			t.Errorf("%s: two taps on the plate: %d coins, want 2", name, clicks)
		}

		// Elsewhere, a double click or tap is a double tap.
		if _, doubles, _ := run(newTracker(10), append(click(500, 500), click(500, 500)...)...); len(doubles) != 1 {
			t.Errorf("%s: a double tap elsewhere: %v", name, doubles)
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
