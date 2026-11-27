//go:build !(js && wasm)

package platform

// CanTapToPick is false on the desktop: drop the files, or use -roms. See
// tappick_js.go.
func CanTapToPick() bool { return false }

// TapToPick does nothing on the desktop. See tappick_js.go.
func TapToPick(_, _, _, _ float64) {}

// TapPicks never delivers on the desktop. See tappick_js.go.
func TapPicks() <-chan Picked { return nil }
