// Package menu is the settings card behind the coin door (DESIGN §13.1):
// the lives, the bonus life, the view, the volume and the sound, and an
// About page. It is drawn in the app's font into the picture, like the ROM
// screen, so the colour overlay and the CRT show it as the monitor would.
// It is plain Go, without Ebitengine, so tests drive it.
package menu

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rbscholtus/Space-Invaders/internal/app/font"
)

// Values are the settings the card changes.
type Values struct {
	Lives       int    // 3–6
	BonusAt1000 bool   // bonus life at 1000 points instead of 1500
	View        string // "auto", "cabinet" or "screen"
	Volume      int    // 0–100, in steps of VolumeStep
	Muted       bool
}

// Limits and steps.
const (
	MinLives   = 3
	MaxLives   = 6
	VolumeStep = 10
	maxVolume  = 100
)

// The views, in the order the card offers them.
var views = []string{"auto", "cabinet", "screen"} //nolint:gochecknoglobals // read-only list

// Action is a key, a gamepad button or a tap, as the card sees it.
type Action int

// The actions.
const (
	Up     Action = iota
	Down          // the next item
	Left          // a smaller value
	Right         // a larger value
	Select        // a tap on a label: open About, close, or step the value
	Back          // the card → closed (on About, any action goes back)
)

// The card's items, top to bottom.
type item int

const (
	itemLives item = iota
	itemBonus
	itemView
	itemVolume
	itemSound
	itemAbout
	itemClose
	numItems
)

// Layout, in character cells (28 × 32 on the monitor). The overlay
// colours the title red (rows 4–7) and the notes green (rows 23–29).
const (
	columns    = 28
	rows       = 32
	titleRow   = 5
	firstItem  = 9 // the items' rows: 9, 11, ... 21
	itemStep   = 2
	notesRow   = 24
	valueLeft  = 17 // where "<" goes
	valueRight = 26 // where ">" goes
	aboutRow   = 4  // the About page's title, in the red band; its text starts below it
)

// Menu is the card's state. The zero value is closed.
type Menu struct {
	open  bool
	about bool // the About page is showing
	sel   item
	v     Values
	touch bool // the notes describe the touch controls
}

// Open shows the card with the current values, the first item chosen.
func (m *Menu) Open(v Values) {
	m.open, m.about, m.sel, m.v = true, false, itemLives, v
}

// SetTouch chooses the notes: for the touch controls, or for the keys.
func (m *Menu) SetTouch(on bool) { m.touch = on }

// IsOpen reports whether the card (or its About page) shows.
func (m *Menu) IsOpen() bool { return m.open }

// Page names what shows, for the browser tests: "settings", "about" or "".
func (m *Menu) Page() string {
	switch {
	case !m.open:
		return ""
	case m.about:
		return "about"
	}

	return "settings"
}

// Values returns the settings as the card has them.
func (m *Menu) Values() Values { return m.v }

// Do acts on a key or button. It reports whether a value changed.
func (m *Menu) Do(a Action) bool {
	if !m.open {
		return false
	}

	if m.about {
		m.about = false // any key or button goes back to the card

		return false
	}

	// On ABOUT and CLOSE, < and > act too, so the touch buttons alone (<,
	// > and NEXT) work the whole card.
	if (a == Left || a == Right) && m.sel >= itemAbout {
		a = Select
	}

	switch a {
	case Up:
		m.sel = (m.sel + numItems - 1) % numItems
	case Down:
		m.sel = (m.sel + 1) % numItems
	case Left:
		return m.change(m.sel, -1)
	case Right:
		return m.change(m.sel, 1)
	case Select:
		switch m.sel {
		case itemAbout:
			m.about = true
		case itemClose:
			m.open = false
		case itemLives, itemBonus, itemView, itemVolume, itemSound, numItems:
			return m.change(m.sel, 1)
		}
	case Back:
		m.open = false
	}

	return false
}

// Tap acts on a tap or click at a character cell of the picture: on an
// item's "<" or ">" it changes the value, elsewhere on its row it chooses
// it (and opens About, or closes). Anywhere on the About page goes back.
// It reports whether a value changed.
func (m *Menu) Tap(col, row int) bool {
	if !m.open {
		return false
	}

	if m.about {
		m.about = false

		return false
	}

	if row < firstItem || (row-firstItem)%itemStep != 0 {
		return false
	}

	it := item((row - firstItem) / itemStep)
	if it >= numItems {
		return false
	}

	m.sel = it

	switch {
	case it >= itemAbout:
		return m.Do(Select)
	case col <= valueLeft+1 && col >= valueLeft-1:
		return m.change(it, -1)
	case col >= valueRight-1:
		return m.change(it, 1)
	}

	return false
}

// Draw draws the card, or the About page, into a picture width pixels
// wide, one byte per pixel (1 = lit), which it clears first.
func (m *Menu) Draw(dst []byte, width int) {
	clear(dst)

	lines := m.Lines()
	for i, line := range lines {
		if line != "" {
			font.Draw(dst, width, 0, i*font.CellHeight, line)
		}
	}
}

// Lines returns the text, one string per character row (rows long), at
// most columns wide.
func (m *Menu) Lines() []string {
	out := make([]string, rows)
	if !m.open {
		return out
	}

	if m.about {
		copy(out[aboutRow:], About())

		return out
	}

	out[titleRow] = centre("SETTINGS")

	for it := range numItems {
		mark := " "
		if it == m.sel {
			mark = ">"
		}

		out[firstItem+int(it)*itemStep] = mark + " " + m.row(it)
	}

	how := []string{"< or > changes or chooses,", "Space goes down, Tab closes."}
	if m.touch {
		how = []string{"< or > changes or chooses,", "NEXT moves down."}
	}

	copy(out[notesRow:], append([]string{"Lives and the bonus apply", "from the next game.", ""}, how...))

	return out
}

// row is an item's label and value, as "LIVES          < 3      >".
func (m *Menu) row(it item) string {
	label, value := "", ""

	switch it {
	case itemLives:
		label, value = "LIVES", strconv.Itoa(m.v.Lives)
	case itemBonus:
		label, value = "BONUS LIFE AT", "1500"
		if m.v.BonusAt1000 {
			value = "1000"
		}
	case itemView:
		label, value = "VIEW", strings.ToUpper(m.v.View)
	case itemVolume:
		label, value = "VOLUME", strconv.Itoa(m.v.Volume)
	case itemSound:
		label, value = "SOUND", "ON"
		if m.v.Muted {
			value = "OFF"
		}
	case itemAbout:
		return "ABOUT"
	case itemClose, numItems:
		return "CLOSE"
	}

	// "> " takes columns 0–1; "<" sits at valueLeft and ">" at valueRight.
	return fmt.Sprintf("%-*s< %-*s>", valueLeft-2, label, valueRight-valueLeft-2, value)
}

func centre(s string) string {
	return strings.Repeat(" ", (columns-len(s))/2) + s
}

// About returns the About page's lines (DESIGN §19).
func About() []string {
	lines := []string{centre("1978 INVASION"), centre("A Space Invaders emulator"), "", ""}

	for _, p := range []string{
		"Code: BSD 3-Clause. Sound ported from MAME (BSD 3-Clause). Colour overlay from MAME's layout (CC0).",
		"Cabinet art our own, made with Google Gemini; lettering in the Go fonts (BSD). The pixel font is our own.",
		"Space Invaders is a trademark of Taito. Not affiliated with Taito or Midway. No ROMs included.",
		"github.com/rbscholtus/ Space-Invaders",
	} {
		lines = append(append(lines, font.Wrap(p, columns)...), "")
	}

	return append(lines, centre("Press or tap to go back"))
}

// change steps an item's value by dir (-1 or 1), stopping at the ends,
// and reports whether it changed.
func (m *Menu) change(it item, dir int) bool {
	old := m.v

	switch it {
	case itemLives:
		m.v.Lives = min(max(m.v.Lives+dir, MinLives), MaxLives)
	case itemBonus:
		m.v.BonusAt1000 = !m.v.BonusAt1000
	case itemView:
		i := (indexOf(views, m.v.View) + dir + len(views)) % len(views)
		m.v.View = views[i]
	case itemVolume:
		m.v.Volume = min(max(m.v.Volume+dir*VolumeStep, 0), maxVolume)
	case itemSound:
		m.v.Muted = !m.v.Muted
	case itemAbout, itemClose, numItems:
	}

	return m.v != old
}

func indexOf(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}

	return 0
}
