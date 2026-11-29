package app

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/rbscholtus/Space-Invaders/internal/app/font"
	"github.com/rbscholtus/Space-Invaders/internal/app/input"
	"github.com/rbscholtus/Space-Invaders/internal/app/menu"
)

// The settings card behind the coin door (DESIGN §13.1): Tab, as MAME's
// menu, a click or tap on the coin door's lock, or a double tap or click on
// the marquee opens it. While it shows, the game waits and the card has the controls. On a
// touch screen it shows in the screen view, and the touch buttons work it.

// The card's keys.
var menuKeys = []struct { //nolint:gochecknoglobals // read-only table
	key    ebiten.Key
	action menu.Action
}{
	{ebiten.KeyArrowUp, menu.Up},
	{ebiten.KeyW, menu.Up},
	{ebiten.KeyArrowDown, menu.Down},
	{ebiten.KeyS, menu.Down},
	{ebiten.KeySpace, menu.Down}, // FIRE: the next item, as the touch pad's NEXT
	{ebiten.KeyArrowLeft, menu.Left},
	{ebiten.KeyA, menu.Left},
	{ebiten.KeyArrowRight, menu.Right},
	{ebiten.KeyD, menu.Right},
	{ebiten.KeyTab, menu.Back},
}

// The card's gamepad buttons.
var menuButtons = []struct { //nolint:gochecknoglobals // read-only table
	button ebiten.StandardGamepadButton
	action menu.Action
}{
	{ebiten.StandardGamepadButtonLeftTop, menu.Up},
	{ebiten.StandardGamepadButtonLeftBottom, menu.Down},
	{ebiten.StandardGamepadButtonLeftLeft, menu.Left},
	{ebiten.StandardGamepadButtonLeftRight, menu.Right},
	{ebiten.StandardGamepadButtonRightBottom, menu.Down}, // A, FIRE: the next item
	{ebiten.StandardGamepadButtonRightRight, menu.Back},
	{ebiten.StandardGamepadButtonCenterLeft, menu.Back},
}

// openSettings shows the card with the settings as they are.
func (g *Game) openSettings() {
	if g.menu.IsOpen() {
		return
	}

	volume := int(g.stream.Volume()*100+menu.VolumeStep/2) / menu.VolumeStep * menu.VolumeStep

	g.menu.SetTouch(g.ptr.touched)
	g.menu.Open(menu.Values{
		Lives:       min(max(g.settings.DIPs.Lives, menu.MinLives), menu.MaxLives),
		BonusAt1000: g.settings.DIPs.BonusAt1000,
		View:        g.view.String(),
		Volume:      volume,
		Muted:       g.stream.Muted(),
	})
	g.keys = input.Keys{} // the board waits while the card shows
	g.changeMode()
}

// updateSettings works the card with this frame's controls: the keys and
// gamepad buttons, taps and clicks (when they lift, like every tap), and
// the touch buttons or the cabinet's < > and FIRE (when pressed; pad is
// what they hold). It applies what changed.
func (g *Game) updateSettings(pad input.Keys, gs gestures) {
	changed := false

	for _, k := range menuKeys {
		if inpututil.IsKeyJustPressed(k.key) {
			changed = g.menu.Do(k.action) || changed
		}
	}

	for _, id := range g.ptr.pads {
		for _, b := range menuButtons {
			if inpututil.IsStandardGamepadButtonJustPressed(id, b.button) {
				changed = g.menu.Do(b.action) || changed
			}
		}
	}

	for _, b := range []struct {
		now, was bool
		action   menu.Action
	}{
		{pad.Left, g.ptr.padWas.Left, menu.Left},
		{pad.Right, g.ptr.padWas.Right, menu.Right},
		{pad.Fire, g.ptr.padWas.Fire, menu.Down}, // NEXT
	} {
		if b.now && !b.was {
			changed = g.menu.Do(b.action) || changed
		}
	}

	g.ptr.padWas = pad
	g.keys = pad // the buttons held show pressed in

	switch {
	case gs.click == areaLock: // the lock opens the card, and closes it
		g.menu.Do(menu.Back)
	case gs.tapped:
		changed = g.tapSettings(gs.tap) || changed
	}

	if changed {
		g.applySettings(g.menu.Values())
	}

	if !g.menu.IsOpen() {
		g.changeMode()
	}
}

// tapSettings passes a tap or click on the picture to the card, as the
// character cell under it.
func (g *Game) tapSettings(pt image.Point) bool {
	t := g.lay.tube
	if !pt.In(t) {
		return false
	}

	col := (pt.X - t.Min.X) * screenW / t.Dx() / font.CellWidth
	row := (pt.Y - t.Min.Y) * screenH / t.Dy() / font.CellHeight

	return g.menu.Tap(col, row)
}

// applySettings makes the card's values the app's, and remembers them.
// The lives and the bonus go to the board's DIP switches, which the game
// reads from the next game on (DESIGN §7.5).
func (g *Game) applySettings(v menu.Values) {
	g.settings.DIPs.Lives, g.settings.DIPs.BonusAt1000 = v.Lives, v.BonusAt1000
	if g.board != nil {
		g.board.SetDIPs(g.settings.DIPs)
	}

	bonus := ""
	if v.BonusAt1000 {
		bonus = "1"
	}

	g.prefs.Set(prefLives, strconv.Itoa(v.Lives))
	g.prefs.Set(prefBonus, bonus)

	if view, err := ParseView(v.View); err == nil && view != g.view {
		g.view = view
		g.prefs.Set(prefView, v.View)
	}

	g.stream.SetVolume(float64(v.Volume) / 100)
	g.stream.SetMuted(v.Muted)
	saveSound(g.stream, g.prefs)
}
