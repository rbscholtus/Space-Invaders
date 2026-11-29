package app

import (
	"encoding/json"
	"image"

	"github.com/rbscholtus/Space-Invaders/internal/app/input"
	"github.com/rbscholtus/Space-Invaders/internal/invaders"
	"github.com/rbscholtus/Space-Invaders/internal/platform"
)

// The app's state and layout, published on the page for the browser tests
// (window.invadersState and window.invadersLayout): what it shows and
// where, so the tests don't read pixels or repeat the layout maths.

// publishState puts the app's state on the page, when it changes: the
// mode, the ROM screen's message, the HI-SCORE, the shader, the controls
// held, how many coins went in, the settings, whether it's paused and what
// the picture shows.
func (g *Game) publishState() {
	hiScore := 0
	if g.board != nil {
		hiScore = g.board.HiScore()
	}

	state, err := json.Marshal(struct {
		Mode    string `json:"mode"`
		Message string `json:"message"`
		HiScore int    `json:"hiscore"`
		Shader  string `json:"shader"`
		Held    string `json:"held"`
		Coins   int    `json:"coins"`
		Menu    string `json:"menu"`
		Lives   int    `json:"lives"`
		Bonus   int    `json:"bonus"`
		Volume  int    `json:"volume"`
		Paused  bool   `json:"paused"`
		Picture string `json:"picture"`
	}{
		g.flow.Mode().String(), g.flow.Message(), hiScore, g.monitor.Mode().String(),
		heldNames(g.keys), g.ptr.coins, g.menu.Page(), g.settings.DIPs.Lives, bonusAt(g.settings.DIPs),
		int(g.stream.Volume()*100 + 0.5), g.paused, g.picture,
	})
	if err != nil || string(state) == g.state {
		return
	}

	g.state = string(state)
	platform.PublishState(g.state)
}

// bonusAt is the score the bonus life comes at.
func bonusAt(d invaders.DIPs) int {
	if d.BonusAt1000 {
		return 1000
	}

	return 1500
}

// heldNames lists the controls held, as "left fire".
func heldNames(k input.Keys) string {
	s := ""

	for _, c := range []struct {
		on   bool
		name string
	}{
		{k.Coin, "coin"},
		{k.Start1, "start1"},
		{k.Start2, "start2"},
		{k.Left, "left"},
		{k.Right, "right"},
		{k.Fire, "fire"},
	} {
		if c.on {
			if s != "" {
				s += " "
			}

			s += c.name
		}
	}

	return s
}

// frame is where the cabinet's frame is in the cabinet view.
func (g *Game) frame() image.Rectangle {
	if g.lay.view != ViewCabinet {
		return image.Rectangle{}
	}

	return g.lay.rect(g.cabinet.cab.Frame)
}

// cssRect is a rectangle in CSS pixels.
type cssRect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

func (g *Game) css(r image.Rectangle) cssRect {
	return cssRect{
		float64(r.Min.X) / g.scale, float64(r.Min.Y) / g.scale,
		float64(r.Dx()) / g.scale, float64(r.Dy()) / g.scale,
	}
}

// publishLayout puts the layout on the page, when it changes: the view,
// the zoom, where the picture, the cabinet and its frame are, whether the
// art has loaded, and where to tap: the controls and the cabinet's areas
// (CSS pixels).
func (g *Game) publishLayout() {
	lay, err := json.Marshal(struct {
		View    string             `json:"view"`
		Chosen  string             `json:"chosen"`
		Zoom    float64            `json:"zoom"`
		Touch   bool               `json:"touch"`
		Tube    cssRect            `json:"tube"`
		Cabinet cssRect            `json:"cabinet"`
		Frame   cssRect            `json:"frame"`
		Art     bool               `json:"art"`
		Targets map[string]cssRect `json:"targets"`
	}{
		g.lay.view.String(), g.view.String(), g.ptr.zoom, g.ptr.touched,
		g.css(g.lay.tube), g.css(g.lay.cabinet), g.css(g.frame()), g.cabinet.loaded(),
		g.targets(),
	})
	if err != nil || string(lay) == g.layout {
		return
	}

	g.layout = string(lay)
	platform.PublishLayout(g.layout)
}

// targets are where the controls and the cabinet's areas are: the
// cabinet's in the cabinet view, the touch buttons in the screen view.
func (g *Game) targets() map[string]cssRect {
	t := map[string]cssRect{}

	for _, b := range g.lay.pad.buttons {
		t[b.id] = g.css(b.r)
	}

	cab := g.cabinet.cab
	if g.lay.view != ViewCabinet || cab == nil {
		return t
	}

	for _, c := range cab.Controls {
		t[c.ID] = g.css(g.lay.rect(c.Bounds()))
	}

	t[areaPlate] = g.css(g.lay.rect(cab.Plate))
	t[areaMarquee] = g.css(g.lay.rect(cab.Marquee))

	return t
}
