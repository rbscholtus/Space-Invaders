package menu

import (
	"strings"
	"testing"
)

func start() *Menu {
	m := &Menu{}
	m.Open(Values{Lives: 3, View: "auto", Volume: 50})

	return m
}

func TestKeysChangeValues(t *testing.T) {
	t.Parallel()

	m := start()

	if !m.Do(Right) || m.Values().Lives != 4 {
		t.Fatalf("Right on LIVES: %d, want 4", m.Values().Lives)
	}

	for range 5 {
		m.Do(Right)
	}

	if m.Values().Lives != MaxLives {
		t.Errorf("lives past the top: %d, want %d", m.Values().Lives, MaxLives)
	}

	if m.Do(Right) {
		t.Error("a change at the top reported a change")
	}

	m.Do(Down)

	if m.Do(Right); !m.Values().BonusAt1000 {
		t.Error("Right on BONUS: still 1500")
	}

	m.Do(Down)

	if m.Do(Left); m.Values().View != "screen" {
		t.Errorf("Left on VIEW from auto: %q, want screen (it wraps)", m.Values().View)
	}

	m.Do(Down)

	if m.Do(Left); m.Values().Volume != 40 {
		t.Errorf("Left on VOLUME: %d, want 40", m.Values().Volume)
	}

	m.Do(Down)

	if m.Do(Select); !m.Values().Muted {
		t.Error("Select on SOUND: not muted")
	}
}

func TestAboutAndClosing(t *testing.T) {
	t.Parallel()

	m := start()
	m.Do(Up) // wraps round to CLOSE
	m.Do(Up) // ABOUT

	if m.Do(Select); m.Page() != "about" {
		t.Fatalf("Select on ABOUT: %q", m.Page())
	}

	if m.Do(Back); m.Page() != "settings" {
		t.Errorf("Back from About: %q, want the card", m.Page())
	}

	if m.Do(Back); m.IsOpen() || m.Page() != "" {
		t.Error("Back from the card: still open")
	}

	m = start()
	m.Do(Up)

	if m.Do(Select); m.IsOpen() {
		t.Error("Select on CLOSE: still open")
	}
}

// The touch buttons alone (<, > and NEXT, which is Down) work the whole
// card: < or > opens About and closes, and any of them leaves About.
func TestButtonsOnly(t *testing.T) {
	t.Parallel()

	for _, a := range []Action{Left, Right} {
		m := start()
		for range itemAbout {
			m.Do(Down)
		}

		if m.Do(a); m.Page() != "about" {
			t.Fatalf("%d on ABOUT: %q, want about", a, m.Page())
		}

		if m.Do(Down); m.Page() != "settings" {
			t.Errorf("NEXT on About: %q, want the card", m.Page())
		}

		m.Do(Down) // CLOSE

		if m.Do(a); m.IsOpen() {
			t.Errorf("%d on CLOSE: still open", a)
		}
	}
}

// A tap on an item's "<" or ">" changes it; on ABOUT or CLOSE it acts.
func TestTaps(t *testing.T) {
	t.Parallel()

	m := start()

	if !m.Tap(valueRight, firstItem) || m.Values().Lives != 4 {
		t.Errorf("tap > on LIVES: %d", m.Values().Lives)
	}

	if !m.Tap(valueLeft, firstItem) || m.Values().Lives != 3 {
		t.Errorf("tap < on LIVES: %d", m.Values().Lives)
	}

	if m.Tap(5, firstItem+1) || m.Tap(5, 0) {
		t.Error("a tap between rows changed something")
	}

	m.Tap(5, firstItem+int(itemAbout)*itemStep)

	if m.Page() != "about" {
		t.Fatalf("tap on ABOUT: %q", m.Page())
	}

	m.Tap(3, 3)

	if m.Tap(5, firstItem+int(itemClose)*itemStep); m.IsOpen() {
		t.Error("tap on CLOSE: still open")
	}
}

// Every line fits the monitor, the rows line up, and About fits a page.
func TestLinesFit(t *testing.T) {
	t.Parallel()

	m := start()
	lines := m.Lines()

	m.SetTouch(true)

	touch := m.Lines()
	if !strings.Contains(strings.Join(touch[notesRow:], " "), "NEXT") {
		t.Errorf("the touch notes don't name NEXT: %q", touch[notesRow:])
	}

	for i, l := range touch {
		if len(l) > columns {
			t.Errorf("touch row %d is %d wide: %q", i, len(l), l)
		}
	}

	if len(lines) != rows {
		t.Fatalf("%d rows, want %d", len(lines), rows)
	}

	for i, l := range lines {
		if len(l) > columns {
			t.Errorf("row %d is %d wide: %q", i, len(l), l)
		}
	}

	lives := lines[firstItem]
	if !strings.HasPrefix(lives, "> LIVES") || lives[valueLeft] != '<' || lives[valueRight] != '>' {
		t.Errorf("LIVES row %q: want > LIVES, < at %d and > at %d", lives, valueLeft, valueRight)
	}

	if bonus := lines[firstItem+itemStep]; bonus[valueLeft] != '<' || bonus[valueRight] != '>' {
		t.Errorf("BONUS row %q", bonus)
	}

	if n := len(About()); aboutRow+n > rows {
		t.Errorf("About is %d lines from row %d: more than %d", n, aboutRow, rows)
	}

	for _, l := range About() {
		if len(l) > columns {
			t.Errorf("About line %q is too wide", l)
		}
	}

	pic := make([]byte, 224*256)
	m.Draw(pic, 224)

	lit := 0
	for _, p := range pic {
		lit += int(p)
	}

	if lit == 0 {
		t.Error("Draw drew nothing")
	}
}
