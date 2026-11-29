package app

import (
	"testing"

	"github.com/rbscholtus/Space-Invaders/internal/app/font"
	"github.com/rbscholtus/Space-Invaders/internal/app/overlay"
)

// The pause's lines fit the picture, between the scores (rows 0–3) and the
// shields (row 23 on); drawing them clears only their band, and lights its
// text Bright, so it isn't dimmed with the paused game.
func TestPausedText(t *testing.T) {
	t.Parallel()

	if pauseClearFrom < 4 || pauseClearTo > 23 || pauseRow < pauseClearFrom || pauseRow+3 > pauseClearTo {
		t.Fatalf("rows %d–%d, text on %d and %d: want them between the scores and the shields",
			pauseClearFrom, pauseClearTo-1, pauseRow, pauseRow+2)
	}

	for _, touch := range []bool{false, true} {
		for _, line := range pauseLines(touch) {
			if font.Width(line) > screenW {
				t.Errorf("%q is %d pixels wide, more than %d", line, font.Width(line), screenW)
			}
		}

		pic := make([]byte, screenW*screenH)
		for i := range pic {
			pic[i] = 1
		}

		drawPaused(pic, screenW, touch)

		bright := 0

		for y := range screenH {
			row := y / font.CellHeight
			inBand := row >= pauseClearFrom && row < pauseClearTo

			for _, p := range pic[y*screenW : (y+1)*screenW] {
				switch {
				case !inBand && p != 1:
					t.Fatalf("touch %v: pixel row %d, outside the band, changed", touch, y)
				case inBand && p == 1:
					t.Fatalf("touch %v: pixel row %d, in the band, has a dimmable pixel", touch, y)
				case p == overlay.Bright:
					bright++
				}
			}
		}

		if bright == 0 {
			t.Errorf("touch %v: no bright text", touch)
		}
	}
}
