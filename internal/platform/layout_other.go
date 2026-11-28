//go:build !(js && wasm)

package platform

// PublishLayout does nothing on the desktop. See layout_js.go.
func PublishLayout(string) {}

// TouchScreen is false on the desktop: a touch, when one comes, turns on
// the touch layout.
func TouchScreen() bool { return false }
