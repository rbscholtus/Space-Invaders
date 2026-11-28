package platform

// Params are the browser's start-up options, from the page's URL query
// (?volume=30). On the desktop the command-line flags do this and
// URLParams returns Params with nothing given.
type Params struct {
	// Volume is 0–100, or -1 when not given.
	Volume int
	// Shader is how the picture is drawn ("crt" or "clean"), "" when not
	// given. The app checks the name.
	Shader string
	// View is "auto", "cabinet" or "screen", "" when not given. The app
	// checks the name.
	View string
	// Targets outlines where the controls answer (?targets).
	Targets bool
	// Lives is the lives DIP switch, 3–6, or 0 when not given (?lives=).
	Lives int
	// Bonus1000 puts the bonus life at 1000 points (?bonus1000).
	Bonus1000 bool
}
