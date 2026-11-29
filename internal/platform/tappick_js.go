//go:build js && wasm

package platform

import (
	"strconv"
	"syscall/js"
)

// romAccept is the tap-to-pick input's accept list. Without one, phones
// offer the camera and the photo library first; with only types that
// aren't pictures, they open the file browser. It lists the types ROM
// files come as there: a MAME zip, loose files without a known type
// (invaders.g, the chip names), and invaders.h, a C header to Android
// and iOS. The desktop picker (pick_js.go) has none, as desktop browsers
// grey out files that don't match, and offer no camera anyway.
const romAccept = ".zip,application/zip,application/x-zip-compressed,application/octet-stream,text/*"

// tapPick is the transparent file input that TapToPick puts over the
// page: made on first use, then moved, shown and hidden.
var tapPick struct { //nolint:gochecknoglobals // one page, one input
	input    js.Value
	onChange js.Func
	ch       chan Picked
}

// CanTapToPick reports whether TapToPick is needed: on phones and tablets
// (a coarse primary pointer), where PickFiles isn't offered.
func CanTapToPick() bool { return !CanPickFiles() }

// TapToPick puts a transparent file input over the rectangle (CSS pixels),
// so that a tap there opens the browser's file picker inside the tap
// itself, as phones require; an empty rectangle hides it. The chosen files
// arrive on TapPicks.
func TapToPick(x, y, w, h float64) {
	if tapPick.ch == nil {
		makeTapPick()
	}

	style := tapPick.input.Get("style")
	if w <= 0 || h <= 0 {
		style.Set("display", "none")

		return
	}

	px := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) + "px" }
	style.Set("left", px(x))
	style.Set("top", px(y))
	style.Set("width", px(w))
	style.Set("height", px(h))
	style.Set("display", "block")
}

// TapPicks delivers the files chosen through TapToPick. See TapToPick.
func TapPicks() <-chan Picked {
	if tapPick.ch == nil {
		makeTapPick()
	}

	return tapPick.ch
}

func makeTapPick() {
	tapPick.ch = make(chan Picked, 1)
	doc := js.Global().Get("document")

	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("multiple", true)
	input.Set("accept", romAccept)
	input.Set("title", "Open your ROM files")

	style := input.Get("style")
	for k, v := range map[string]string{
		"position": "fixed", "opacity": "0", "zIndex": "10", "display": "none",
		"cursor": "pointer", "touchAction": "manipulation",
	} {
		style.Set(k, v)
	}

	tapPick.onChange = js.FuncOf(func(js.Value, []js.Value) any {
		files := input.Get("files")
		list := make([]js.Value, files.Get("length").Int())

		for i := range list {
			list[i] = files.Index(i)
		}

		input.Set("value", "") // so choosing the same files again is a change

		if len(list) > 0 {
			go func() { tapPick.ch <- readPicked(list) }()
		}

		return nil
	})

	input.Call("addEventListener", "change", tapPick.onChange)
	doc.Get("body").Call("appendChild", input)
	tapPick.input = input
}
