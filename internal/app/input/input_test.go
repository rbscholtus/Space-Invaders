package input_test

import (
	"testing"

	"github.com/rbscholtus/Space-Invaders/internal/app/input"
	"github.com/rbscholtus/Space-Invaders/internal/invaders"
)

// TestCoinPulse: a press closes the coin switch for CoinFrames frames, even
// when the key is held longer or released sooner.
func TestCoinPulse(t *testing.T) {
	t.Parallel()

	for _, held := range []int{1, input.CoinFrames, 60} {
		var c input.Controls

		coinFrames := 0

		for frame := range 100 {
			if c.Update(input.Keys{Coin: frame < held}).Coin {
				coinFrames++
			}
		}

		if coinFrames != input.CoinFrames {
			t.Errorf("key held %d frames: coin switch closed %d frames, want %d", held, coinFrames, input.CoinFrames)
		}
	}
}

func TestEachPressIsACoin(t *testing.T) {
	t.Parallel()

	var c input.Controls

	pulses := 0
	wasCoin := false

	for frame := range 100 {
		down := frame%20 < 2 // press for 2 frames every 20
		coin := c.Update(input.Keys{Coin: down}).Coin

		if coin && !wasCoin {
			pulses++
		}

		wasCoin = coin
	}

	if pulses != 5 {
		t.Errorf("%d coin pulses for 5 presses", pulses)
	}
}

func TestKeysPassThrough(t *testing.T) {
	t.Parallel()

	var c input.Controls

	got := c.Update(input.Keys{Start1: true, Start2: true, Left: true, Right: true, Fire: true, Tilt: true})
	want := invaders.Inputs{Start1: true, Start2: true, Left: true, Right: true, Fire: true, Tilt: true}

	if got != want {
		t.Errorf("inputs %+v, want %+v", got, want)
	}
}

func TestOr(t *testing.T) {
	t.Parallel()

	a, b := input.Keys{Left: true, Coin: true}, input.Keys{Fire: true, Start2: true}
	if got := a.Or(b); got != (input.Keys{Left: true, Coin: true, Fire: true, Start2: true}) {
		t.Errorf("Or = %+v", got)
	}

	if got := (input.Keys{}).Or(input.Keys{}); got != (input.Keys{}) {
		t.Errorf("nothing Or nothing = %+v", got)
	}
}

// A key held when the mode changes counts only once it's released and
// pressed again; other keys are untouched.
func TestLatch(t *testing.T) {
	t.Parallel()

	var l input.Latch

	fire := input.Keys{Fire: true}
	fireLeft := input.Keys{Fire: true, Left: true}

	if got := l.Filter(fire); got != fire {
		t.Fatalf("nothing latched: %+v, want fire", got)
	}

	l.Hold(fire)

	if got := l.Filter(fireLeft); got != (input.Keys{Left: true}) {
		t.Errorf("fire latched, left pressed: %+v, want left only", got)
	}

	if got := l.Filter(fire); got != (input.Keys{}) {
		t.Errorf("fire still held: %+v, want nothing", got)
	}

	l.Filter(input.Keys{}) // released

	if got := l.Filter(fire); got != fire {
		t.Errorf("fire pressed again: %+v, want fire", got)
	}
}
