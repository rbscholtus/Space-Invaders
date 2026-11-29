// Package input turns the keys a player holds into the board's inputs
// (DESIGN §13). It is plain Go, so tests need no Ebitengine.
package input

import "github.com/rbscholtus/Space-Invaders/internal/invaders"

// Keys is what the player holds down this frame, after key mapping.
type Keys struct {
	Coin, Start1, Start2 bool
	Left, Right, Fire    bool
	Tilt                 bool
}

// Or returns the keys held in k or in o: the keyboard, touch, the mouse and
// gamepads together.
func (k Keys) Or(o Keys) Keys {
	return Keys{
		Coin: k.Coin || o.Coin, Start1: k.Start1 || o.Start1, Start2: k.Start2 || o.Start2,
		Left: k.Left || o.Left, Right: k.Right || o.Right, Fire: k.Fire || o.Fire,
		Tilt: k.Tilt || o.Tilt,
	}
}

// and returns the keys held in both k and o.
func (k Keys) and(o Keys) Keys {
	return Keys{
		Coin: k.Coin && o.Coin, Start1: k.Start1 && o.Start1, Start2: k.Start2 && o.Start2,
		Left: k.Left && o.Left, Right: k.Right && o.Right, Fire: k.Fire && o.Fire,
		Tilt: k.Tilt && o.Tilt,
	}
}

// andNot returns the keys held in k but not in o.
func (k Keys) andNot(o Keys) Keys {
	return Keys{
		Coin: k.Coin && !o.Coin, Start1: k.Start1 && !o.Start1, Start2: k.Start2 && !o.Start2,
		Left: k.Left && !o.Left, Right: k.Right && !o.Right, Fire: k.Fire && !o.Fire,
		Tilt: k.Tilt && !o.Tilt,
	}
}

// Latch keeps keys pressed for one purpose from acting for the next: a
// key held when the app changes mode (the settings card opens or closes)
// counts again only once it's released and pressed again. Space or Enter
// that closes the card doesn't then fire. The zero value latches nothing.
type Latch struct {
	held Keys
}

// Hold latches the keys held now.
func (l *Latch) Hold(k Keys) { l.held = l.held.Or(k) }

// Filter returns the keys held, without the latched ones, and lets go of
// the latched keys that were released.
func (l *Latch) Filter(k Keys) Keys {
	l.held = l.held.and(k)

	return k.andNot(l.held)
}

// CoinFrames is how long a coin holds the coin switch: a few frames, like a
// coin rolling past it. The game adds the credit on the switch's first frame
// (DESIGN §7.2, §13).
const CoinFrames = 5

// Controls keeps the state between frames: the coin pulse.
type Controls struct {
	coinWasDown bool
	coinLeft    int // frames the coin switch stays closed
}

// Update returns the board's inputs for one frame. Each new press of the
// coin key inserts one coin; holding it doesn't insert more.
func (c *Controls) Update(k Keys) invaders.Inputs {
	if k.Coin && !c.coinWasDown {
		c.coinLeft = CoinFrames
	}

	c.coinWasDown = k.Coin

	coin := c.coinLeft > 0
	if coin {
		c.coinLeft--
	}

	return invaders.Inputs{
		Coin:   coin,
		Start1: k.Start1,
		Start2: k.Start2,
		Fire:   k.Fire,
		Left:   k.Left,
		Right:  k.Right,
		Tilt:   k.Tilt,
	}
}
