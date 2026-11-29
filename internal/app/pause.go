package app

import (
	"github.com/rbscholtus/Space-Invaders/internal/app/font"
	"github.com/rbscholtus/Space-Invaders/internal/app/overlay"
)

// The player's pause (P, or a tap on the picture) says so, in the app's
// font over the picture, in the overlay's white middle, in the upper part
// of the invaders' field. The text is overlay.Bright, so it isn't dimmed
// with the paused game.

// The pause's character rows: PAUSED on pauseRow, how to resume two below,
// and the rows cleared behind them, [pauseClearFrom, pauseClearTo).
const (
	pauseRow       = 11
	pauseClearFrom = 10
	pauseClearTo   = 15
)

// pauseLines are what the pause says: on a touch screen, to tap.
func pauseLines(touch bool) [2]string {
	if touch {
		return [2]string{"PAUSED", "Tap the screen to resume"}
	}

	return [2]string{"PAUSED", "Click or press P to resume"}
}

// drawPaused clears the rows behind the text, so it reads over the game,
// and draws it centred and bright into the picture, width pixels wide.
func drawPaused(dst []byte, width int, touch bool) {
	band := dst[pauseClearFrom*font.CellHeight*width : pauseClearTo*font.CellHeight*width]
	clear(band)

	for i, line := range pauseLines(touch) {
		font.Draw(dst, width, (width-font.Width(line))/2, (pauseRow+2*i)*font.CellHeight, line)
	}

	for i, v := range band {
		if v != 0 {
			band[i] = overlay.Bright
		}
	}
}
