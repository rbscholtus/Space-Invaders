package app

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/rbscholtus/Space-Invaders/internal/app/cabinet"
	"github.com/rbscholtus/Space-Invaders/internal/app/font"
	"github.com/rbscholtus/Space-Invaders/internal/app/input"
	"github.com/rbscholtus/Space-Invaders/internal/app/menu"
)

// The settings card behind the coin door (DESIGN §13.1): S, a click or tap
// on the coin door's lock, or a double tap or click on the marquee opens
// it. While it shows, the game waits and the card has the controls. On a
// touch screen it shows in the screen view, and the touch buttons work it.

// The touch buttons' actions on the card (touchPad.forMenu).
var menuPad = map[string]menu.Action{ //nolint:gochecknoglobals // read-only table
	cabinet.Left:  menu.Left,
	cabinet.Right: menu.Right,
	cabinet.Fire:  menu.Down, // NEXT
}

// The card's keys.
var menuKeys = []struct { //nolint:gochecknoglobals // read-only table
	key    ebiten.Key
	action menu.Action
}{
	{ebiten.KeyArrowUp, menu.Up},
	{ebiten.KeyW, menu.Up},
	{ebiten.KeyArrowDown, menu.Down},
	{ebiten.KeyArrowLeft, menu.Left},
	{ebiten.KeyA, menu.Left},
	{ebiten.KeyArrowRight, menu.Right},
	{ebiten.KeyD, menu.Right},
	{ebiten.KeyEnter, menu.Select},
	{ebiten.KeySpace, menu.Select},
	{ebiten.KeyEscape, menu.Back},
	{ebiten.KeyS, menu.Back},
	{ebiten.KeyBackspace, menu.Back},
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
	{ebiten.StandardGamepadButtonRightBottom, menu.Select},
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
}

// updateSettings reads the keys, gamepads, clicks, taps and touch buttons
// for the card, and applies what changed.
func (g *Game) updateSettings() {
	changed := false

	for _, k := range menuKeys {
		if inpututil.IsKeyJustPressed(k.key) {
			changed = g.menu.Do(k.action) || changed
		}
	}

	g.ptr.pads = ebiten.AppendGamepadIDs(g.ptr.pads[:0])
	for _, id := range g.ptr.pads {
		for _, b := range menuButtons {
			if inpututil.IsStandardGamepadButtonJustPressed(id, b.button) {
				changed = g.menu.Do(b.action) || changed
			}
		}
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		changed = g.tapSettings(image.Pt(ebiten.CursorPosition())) || changed
	}

	g.ptr.touchIDs = inpututil.AppendJustPressedTouchIDs(g.ptr.touchIDs[:0])
	for _, id := range g.ptr.touchIDs {
		changed = g.tapSettings(image.Pt(ebiten.TouchPosition(id))) || changed
	}

	g.holdPad()

	if changed {
		g.applySettings(g.menu.Values())
	}
}

// tapSettings passes a click or tap to the card: on a touch button, its
// action; on the picture, the character cell under it.
func (g *Game) tapSettings(pt image.Point) bool {
	if a, ok := menuPad[g.lay.pad.at(pt)]; ok {
		return g.menu.Do(a)
	}

	t := g.lay.tube
	if !pt.In(t) {
		return false
	}

	col := (pt.X - t.Min.X) * screenW / t.Dx() / font.CellWidth
	row := (pt.Y - t.Min.Y) * screenH / t.Dy() / font.CellHeight

	return g.menu.Tap(col, row)
}

// holdPad shows the touch buttons under a finger pressed in. Only the
// pad's buttons count: the board isn't running.
func (g *Game) holdPad() {
	var keys input.Keys

	g.ptr.touchIDs = ebiten.AppendTouchIDs(g.ptr.touchIDs[:0])
	for _, id := range g.ptr.touchIDs {
		hold(&keys, g.lay.pad.at(image.Pt(ebiten.TouchPosition(id))))
	}

	g.keys = keys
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
