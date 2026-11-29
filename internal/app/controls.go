package app

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/rbscholtus/Space-Invaders/internal/app/cabinet"
	"github.com/rbscholtus/Space-Invaders/internal/app/input"
	"github.com/rbscholtus/Space-Invaders/internal/platform"
)

// This file reads the controls besides the keyboard (DESIGN §13): the
// mouse and fingers on the cabinet's buttons or the touch buttons,
// gamepads, double taps, and zooming (§11.1).

const (
	// minTouchTarget is the smallest radius a control answers to, in CSS
	// pixels: Apple's 44 pt minimum touch target.
	minTouchTarget = 22
	// tapSlop is how far, in CSS pixels, a tap may move.
	tapSlop = 10
	// coinTapFrames is how long a tap on the instruction plate
	// holds the coin.
	coinTapFrames = 3

	zoomKeyStep   = 0.25 // Cmd/Ctrl with + or −
	zoomWheelStep = 0.05 // per step of the wheel
	maxWheelSteps = 3    // per frame, however fast the wheel turns
	// zoomOvershoot is how far past the closest zoom the player must go
	// to switch to the screen view, or back: a pinch wobbles.
	zoomOvershoot = 0.2
	// zoomSaveFrames: the zoom is saved this long after it last changed,
	// not every frame of a pinch.
	zoomSaveFrames = 30

	stickDeadZone = 0.5
)

// pointerState is the controls' state between frames.
type pointerState struct {
	tracker  *tracker
	contacts []contact
	touchIDs []ebiten.TouchID
	pads     []ebiten.GamepadID
	touched  bool // a touch screen: the browser says so, or a finger was seen

	coinLeft int  // frames the coin stays held after a tap on the plate
	coins    int  // coins inserted so far, for the browser tests
	coinWas  bool // the coin was held last frame

	latch   input.Latch // keys held at the last mode change (changeMode)
	keysRaw input.Keys  // the keyboard and gamepads this frame, before the latch
	padWas  input.Keys  // the touch or cabinet buttons held last frame, for the card
	focused bool        // the window was in front last frame
	focusAt uint64      // the tick it last came to the front

	zoom      float64 // zoomMin to zoomMax (view.go)
	over      float64 // zoom asked for past the closest, or out of the screen view
	zoomDirty int     // frames until the zoom is saved; 0: saved
}

// focusFrames: presses starting this soon after the window comes to the
// front are the click that brought it there, and do nothing.
const focusFrames = 3

// readControls reads every control for this frame, the keyboard, gamepads,
// the mouse and fingers, and gives them to the settings card when it
// shows, or else to the game (g.keys). A press belongs to the mode it
// started in: see changeMode.
func (g *Game) readControls() {
	if g.ptr.tracker == nil {
		g.ptr.tracker = newTracker(int(tapSlop * g.scale))
		g.ptr.touched = platform.TouchScreen()
	}

	g.ptr.keysRaw = keyboard().Or(g.gamepads())
	pad, gs := g.pointer()

	if focused := ebiten.IsFocused(); focused != g.ptr.focused {
		g.ptr.focused = focused
		g.ptr.focusAt = g.ticks
	}

	if g.ptr.focused && g.ticks-g.ptr.focusAt < focusFrames {
		g.changeMode()

		pad, gs = input.Keys{}, gestures{}
	}

	keys := g.ptr.latch.Filter(g.ptr.keysRaw).Or(pad)

	if g.menu.IsOpen() {
		g.updateSettings(pad, gs)
		g.saveZoomLater()

		return
	}

	g.handleKeys()
	g.useGestures(gs)

	if g.menu.IsOpen() { // just opened, by S, the lock or the marquee
		g.keys = input.Keys{}

		return
	}

	if g.ptr.coinLeft > 0 {
		g.ptr.coinLeft--
		keys.Coin = true
	}

	if keys.Coin && !g.ptr.coinWas {
		g.ptr.coins++
	}

	g.ptr.coinWas = keys.Coin
	g.keys = keys

	g.saveZoomLater()
}

// keyboard reads the keyboard as mapped in DESIGN §13.
func keyboard() input.Keys {
	down := ebiten.IsKeyPressed

	return input.Keys{
		Coin:   down(ebiten.Key5) || down(ebiten.KeyC),
		Start1: down(ebiten.Key1),
		Start2: down(ebiten.Key2),
		Left:   down(ebiten.KeyArrowLeft) || down(ebiten.KeyA),
		Right:  down(ebiten.KeyArrowRight) || down(ebiten.KeyD),
		Fire:   down(ebiten.KeySpace) || down(ebiten.KeyArrowUp) || down(ebiten.KeyW),
		Tilt:   down(ebiten.KeyT),
	}
}

// gamepads reads every gamepad with the standard layout (DESIGN §13): the
// d-pad or the left stick move, A fires, Select is the coin, Start starts
// one player and Y two.
func (g *Game) gamepads() input.Keys {
	var k input.Keys

	g.ptr.pads = ebiten.AppendGamepadIDs(g.ptr.pads[:0])

	for _, id := range g.ptr.pads {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}

		b := func(btn ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, btn) }
		x := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)

		k = k.Or(input.Keys{
			Left:   b(ebiten.StandardGamepadButtonLeftLeft) || x < -stickDeadZone,
			Right:  b(ebiten.StandardGamepadButtonLeftRight) || x > stickDeadZone,
			Fire:   b(ebiten.StandardGamepadButtonRightBottom),
			Coin:   b(ebiten.StandardGamepadButtonCenterLeft),
			Start1: b(ebiten.StandardGamepadButtonCenterRight),
			Start2: b(ebiten.StandardGamepadButtonRightTop),
		})
	}

	return k
}

// changeMode is called when the settings card opens or closes, and as the
// window comes to the front: the presses down now, fingers, the mouse and
// keys, do nothing more until they're released and pressed again. So the
// click on CLOSE doesn't then pause the game, Space on CLOSE doesn't fire,
// and the click that brings the window to the front does nothing.
func (g *Game) changeMode() {
	g.ptr.tracker.spend()
	g.ptr.latch.Hold(g.ptr.keysRaw)
	g.ptr.padWas = input.Keys{}
}

// pointer reads the fingers, or the mouse when no finger is down. It
// returns the controls they hold and their gestures.
func (g *Game) pointer() (input.Keys, gestures) {
	g.ptr.touchIDs = ebiten.AppendTouchIDs(g.ptr.touchIDs[:0])
	g.ptr.contacts = g.ptr.contacts[:0]

	for _, id := range g.ptr.touchIDs {
		x, y := ebiten.TouchPosition(id)
		g.ptr.contacts = append(g.ptr.contacts, contact{id: int(id), at: image.Pt(x, y)})
	}

	if len(g.ptr.touchIDs) > 0 {
		g.ptr.touched = true
	} else if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		g.ptr.contacts = append(g.ptr.contacts, contact{id: mouseContact, at: image.Pt(x, y)})
	}

	return g.ptr.tracker.update(g.ptr.contacts, g.target)
}

// useGestures acts on the game's gestures: a tap on the plate is a coin,
// on the picture pauses or resumes, on the lock opens the settings, and
// so on (DESIGN §11.1, §13), and zooming.
func (g *Game) useGestures(gs gestures) {
	switch gs.click {
	case areaPlate:
		g.ptr.coinLeft = coinTapFrames
	case areaScreen:
		// On the ROM screen it doesn't pause: it opens the picker (on touch
		// screens the tap-to-pick input takes the tap instead).
		switch {
		case g.board != nil || g.paused:
			g.paused = !g.paused
		default:
			g.openFiles()
		}
	case areaLock:
		g.openSettings()
	}

	switch gs.double {
	case areaElsewhere:
		g.resetView()
	case areaMarquee:
		g.openSettings()
	}

	g.zoomBy(gs.zoom)

	if _, dy := ebiten.Wheel(); dy != 0 {
		g.zoomBy(min(max(dy, -maxWheelSteps), maxWheelSteps) * zoomWheelStep)
	}
}

// target is what's under a window point: a control, or an area of the
// cabinet a double tap means something on.
func (g *Game) target(pt image.Point) target {
	l := g.lay
	if l.view == ViewScreen || g.cabinet.cab == nil {
		if id := l.pad.at(pt); id != "" {
			return target{control: id}
		}

		if pt.In(l.tube) {
			return target{area: areaScreen}
		}

		return target{area: areaElsewhere}
	}

	cab := g.cabinet.cab
	x := float64(pt.X-l.cabinet.Min.X) / l.k
	y := float64(pt.Y-l.cabinet.Min.Y) / l.k

	if c, ok := cab.HitTest(x, y, minTouchTarget*g.scale/l.k); ok {
		if c.Kind == cabinet.Lock {
			return target{area: areaLock}
		}

		return target{control: c.ID}
	}

	switch {
	case pt.In(l.tube):
		return target{area: areaScreen}
	case cab.Plate.Contains(x, y):
		return target{area: areaPlate}
	case cab.Marquee.Contains(x, y):
		return target{area: areaMarquee}
	}

	return target{area: areaElsewhere}
}

// handleZoomKeys zooms with Cmd or Ctrl and +, − or 0, reporting whether
// a modifier was held (then - and = aren't the volume).
func (g *Game) handleZoomKeys() bool {
	if !ebiten.IsKeyPressed(ebiten.KeyControl) && !ebiten.IsKeyPressed(ebiten.KeyMeta) {
		return false
	}

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEqual):
		g.zoomBy(zoomKeyStep)
	case inpututil.IsKeyJustPressed(ebiten.KeyMinus):
		g.zoomBy(-zoomKeyStep)
	case inpututil.IsKeyJustPressed(ebiten.Key0), inpututil.IsKeyJustPressed(ebiten.KeyDigit0):
		g.resetView()
	}

	return true
}

// zoomBy zooms in by d (out when negative). Past the closest zoom it
// switches to the screen view, and zooming out of that comes back to the
// cabinet at its closest, each after a little overshoot.
func (g *Game) zoomBy(d float64) {
	if d == 0 || g.cabinet.cab == nil {
		return
	}

	g.ptr.zoomDirty = zoomSaveFrames
	inScreen := g.lay.view == ViewScreen

	switch {
	case inScreen && d > 0, !inScreen && g.ptr.zoom >= zoomMax && d > 0:
		g.ptr.over = max(g.ptr.over, 0) + d
	case inScreen:
		g.ptr.over = min(g.ptr.over, 0) + d
	default:
		g.ptr.over = 0
		g.ptr.zoom = min(max(g.ptr.zoom+d, zoomMin), zoomMax)

		return
	}

	switch {
	case !inScreen && g.ptr.over > zoomOvershoot:
		g.setView(ViewScreen)
	case inScreen && g.ptr.over < -zoomOvershoot:
		g.setView(ViewCabinet)
		g.ptr.zoom = zoomMax
	default:
		return
	}

	g.ptr.over = 0
}

// resetView goes back to the view the window's size picks, and the frame.
func (g *Game) resetView() {
	g.view = ViewAuto
	g.prefs.Set(prefView, "")
	g.ptr.zoom, g.ptr.over = 0, 0
	g.ptr.zoomDirty = zoomSaveFrames
}

// setView chooses the view and remembers it.
func (g *Game) setView(v View) {
	g.view = v
	g.prefs.Set(prefView, v.String())
}

// saveZoomLater remembers the zoom once it has stopped changing.
func (g *Game) saveZoomLater() {
	if g.ptr.zoomDirty == 0 {
		return
	}

	g.ptr.zoomDirty--

	if g.ptr.zoomDirty == 0 {
		g.prefs.Set(prefZoom, strconv.FormatFloat(g.ptr.zoom, 'f', 2, 64))
	}
}
