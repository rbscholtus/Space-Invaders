package app

import (
	"errors"
	"image"
	"testing"

	"github.com/rbscholtus/Space-Invaders/assets"
	"github.com/rbscholtus/Space-Invaders/internal/app/cabinet"
)

func realCabinet(t *testing.T) *cabinet.Cabinet {
	t.Helper()

	c, err := cabinet.Parse(assets.CabinetJSON)
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func TestParseView(t *testing.T) {
	t.Parallel()

	for _, v := range []View{ViewAuto, ViewCabinet, ViewScreen} {
		if got, err := ParseView(v.String()); err != nil || got != v {
			t.Errorf("ParseView(%q) = %v, %v", v, got, err)
		}
	}

	if _, err := ParseView("marquee"); !errors.Is(err, ErrView) {
		t.Errorf("ParseView(marquee): %v, want ErrView", err)
	}
}

// The view by window (DESIGN §11.1): the cabinet's frame, centred, unless
// the picture would be too small in it.
func TestComputeLayout(t *testing.T) {
	t.Parallel()

	cab := realCabinet(t)

	for _, tc := range []struct {
		name   string
		w, h   int // CSS pixels
		scale  float64
		choice View
		view   View
	}{
		{"laptop", 1440, 820, 2, ViewAuto, ViewCabinet},
		{"tablet upright", 820, 1180, 2, ViewAuto, ViewCabinet},
		{"phone", 390, 844, 3, ViewAuto, ViewCabinet},
		{"phone sideways: the picture alone", 844, 390, 3, ViewAuto, ViewScreen},
		{"phone sideways, cabinet chosen", 844, 390, 3, ViewCabinet, ViewCabinet},
		{"laptop, screen chosen", 1440, 820, 2, ViewScreen, ViewScreen},
	} {
		w, h := int(float64(tc.w)*tc.scale), int(float64(tc.h)*tc.scale)
		l := computeLayout(cab, w, h, tc.scale, viewSpec{choice: tc.choice})

		if l.view != tc.view {
			t.Errorf("%s: view %v, want %v", tc.name, l.view, tc.view)

			continue
		}

		if l.tube.Min.X < 0 || l.tube.Min.Y < 0 || l.tube.Max.X > w || l.tube.Max.Y > h {
			t.Errorf("%s: the picture %v is outside the %dx%d window", tc.name, l.tube, w, h)
		}

		// The picture keeps the game's shape, give or take rounding.
		if got, want := float64(l.tube.Dx())/float64(l.tube.Dy()), float64(screenW)/screenH; got < want*0.99 ||
			got > want*1.01 {
			t.Errorf("%s: the picture's shape is %.3f, want %.3f", tc.name, got, want)
		}

		if l.view != ViewCabinet {
			continue
		}

		// The whole frame is in the window, and it fills its width or height.
		if f := l.rect(cab.Frame); f.Min.X < -1 || f.Min.Y < -1 || f.Max.X > w+1 || f.Max.Y > h+1 ||
			(f.Dx() < w-2 && f.Dy() < h-2) {
			t.Errorf("%s: the frame %v doesn't fit the %dx%d window", tc.name, f, w, h)
		}
	}

	if l := computeLayout(nil, 800, 600, 1, viewSpec{choice: ViewCabinet}); l.view != ViewScreen {
		t.Errorf("without a cabinet: view %v, want the screen", l.view)
	}
}

// As the window gets narrower, the frame's top stays at the window's top
// and more of the cabinet shows below it, until all of it shows; then the
// room left is shared equally above and below.
func TestFrameInNarrowWindows(t *testing.T) {
	t.Parallel()

	cab := realCabinet(t)
	frameTop := func(l layout) int { return l.rect(cab.Frame).Min.Y }

	if l := fitRegion(cab, cab.Frame, 2000, 1000); frameTop(l) != 0 || l.rect(cab.Frame).Max.Y != 1000 {
		t.Errorf("wide window: the frame is at %v, want it from top to bottom", l.rect(cab.Frame))
	}

	// A little narrower than the frame: its top stays put, the cabinet's
	// bottom is below the window.
	if l := fitRegion(cab, cab.Frame, 760, 1000); frameTop(l) != 0 || l.cabinet.Max.Y <= 1000 {
		t.Errorf("a little narrower: frame top %d, cabinet bottom %d", frameTop(l), l.cabinet.Max.Y)
	}

	// Much narrower: the whole cabinet below the frame's top shows,
	// centred.
	l := fitRegion(cab, cab.Frame, 400, 1000)
	above, below := frameTop(l), 1000-l.cabinet.Max.Y

	if above <= 0 || below <= 0 || above-below > 1 || below-above > 1 {
		t.Errorf("much narrower: %d above the frame, %d below the cabinet; want equal", above, below)
	}
}

// The zoom slides the region shown from the whole cabinet, through the
// frame, to the limit: the picture alone, or with the buttons on a touch
// screen.
func TestZoom(t *testing.T) {
	t.Parallel()

	cab := realCabinet(t)
	whole := cabinet.Rect{W: cab.Width, H: cab.Height}

	for _, tc := range []struct {
		zoom  float64
		touch bool
		want  cabinet.Rect
	}{
		{0, false, cab.Frame},
		{zoomMin, false, whole},
		{zoomMin - 5, true, whole},
		{zoomMax, false, cab.Screen},
		{zoomMax, true, cab.Reach},
		{zoomMax + 5, false, cab.Screen},
	} {
		if got := zoomRegion(cab, tc.zoom, tc.touch); got != tc.want {
			t.Errorf("zoom %g, touch %v: %+v, want %+v", tc.zoom, tc.touch, got, tc.want)
		}
	}

	if half := zoomRegion(cab, zoomMax/2, false); half.W >= cab.Frame.W || half.W <= cab.Screen.W {
		t.Errorf("half way in: %+v, want between the frame and the screen", half)
	}

	// Zoomed in fully on a landscape desktop, the picture fills the height.
	if l := computeLayout(cab, 2880, 1640, 2, viewSpec{choice: ViewCabinet, zoom: zoomMax}); l.tube.Dy() < 1638 {
		t.Errorf("zoomed in: picture %v, want the window's height", l.tube)
	}

	// On a phone, zoomed in fully, every button is still in the window.
	w, h := 390*3, 844*3

	l := computeLayout(cab, w, h, 3, viewSpec{choice: ViewCabinet, zoom: zoomMax, touch: true})
	for _, c := range cab.Controls {
		if c.Kind != cabinet.Button {
			continue
		}

		if r := l.rect(c.Bounds()); !r.In(image.Rect(0, 0, w, h)) {
			t.Errorf("phone, zoomed in: %s at %v is out of the window", c.ID, r)
		}
	}
}

// The screen view on a touch screen leaves room for the touch buttons,
// under the picture or either side of it, none overlapping it.
func TestScreenWithPad(t *testing.T) {
	t.Parallel()

	for _, size := range []image.Point{{390 * 3, 844 * 3}, {844 * 3, 390 * 3}} {
		l := screenWithPad(size.X, size.Y)
		if len(l.pad.buttons) != 6 {
			t.Fatalf("%v: %d buttons, want 6", size, len(l.pad.buttons))
		}

		ids := map[string]bool{}

		for _, b := range l.pad.buttons {
			ids[b.id] = true

			if b.r.Overlaps(l.tube) || !b.r.In(image.Rectangle{Max: size}) || b.r.Dx() < 44*3 {
				t.Errorf("%v: %s at %v (picture %v)", size, b.id, b.r, l.tube)
			}

			if got := l.pad.at(b.r.Min.Add(b.r.Size().Div(2))); got != b.id {
				t.Errorf("%v: at the middle of %s: %q", size, b.id, got)
			}
		}

		if len(ids) != 6 {
			t.Errorf("%v: buttons %v, want six different ones", size, ids)
		}

		// The coin and start buttons are one size, and the start buttons
		// sit together on the left, the coin on the right.
		small := map[string]image.Rectangle{}

		for _, b := range l.pad.buttons {
			if b.id == cabinet.Coin1 || b.id == cabinet.Start1 || b.id == cabinet.Start2 {
				small[b.id] = b.r
			}
		}

		coin, one, two := small[cabinet.Coin1], small[cabinet.Start1], small[cabinet.Start2]
		if coin.Size() != one.Size() || one.Size() != two.Size() {
			t.Errorf("%v: coin %v, 1P %v, 2P %v: want one size", size, coin.Size(), one.Size(), two.Size())
		}

		if one.Max.X > two.Min.X || two.Max.X > coin.Min.X || two.Min.X-one.Max.X > one.Dx() ||
			one.Min.X > size.X/4 || coin.Max.X < size.X*3/4 {
			t.Errorf("%v: 1P %v, 2P %v, coin %v: want 1P and 2P together at the left, the coin at the right",
				size, one, two, coin)
		}
	}
}

func TestSavedZoom(t *testing.T) {
	t.Parallel()

	for v, want := range map[string]float64{"": 0, "0.50": 0.5, "-1.00": -1, "7": 0, "x": 0} {
		p := memPrefs{}
		if v != "" {
			p[prefZoom] = v
		}

		if got := savedZoom(p); got != want {
			t.Errorf("saved %q: %g, want %g", v, got, want)
		}
	}
}

func TestSavedView(t *testing.T) {
	t.Parallel()

	p := memPrefs{}
	if v := savedView(p, ViewAuto, false); v != ViewAuto {
		t.Errorf("nothing saved: %v", v)
	}

	p[prefView] = "screen"
	if v := savedView(p, ViewAuto, false); v != ViewScreen {
		t.Errorf("saved screen: %v", v)
	}

	if v := savedView(p, ViewCabinet, true); v != ViewCabinet {
		t.Errorf("given cabinet wins over the saved view: %v", v)
	}

	p[prefView] = "nonsense"
	if v := savedView(p, ViewAuto, false); v != ViewAuto {
		t.Errorf("a bad saved view is ignored: %v", v)
	}
}

// While the settings card shows, the pad is < and > and FIRE as NEXT.
func TestPadForMenu(t *testing.T) {
	t.Parallel()

	pad := screenWithPad(390*3, 844*3).pad.forMenu()

	got := map[string]string{}
	for _, b := range pad.buttons {
		got[b.id] = b.label
	}

	want := map[string]string{cabinet.Left: "<", cabinet.Right: ">", cabinet.Fire: "NEXT"}
	if len(got) != len(want) {
		t.Fatalf("buttons %v, want %v", got, want)
	}

	for id, label := range want {
		if got[id] != label {
			t.Errorf("%s labelled %q, want %q", id, got[id], label)
		}

		if _, ok := menuPad[id]; !ok {
			t.Errorf("%s does nothing on the card", id)
		}
	}
}
