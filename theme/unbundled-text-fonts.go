//go:build no_default_text_fonts

package theme

// The default text fonts are the monospace font under no_default_text_fonts, so an app whose theme brings its own fonts is smaller and any theme that asks for them still gets a font.
var (
	regular    = monospace
	bold       = monospace
	italic     = monospace
	bolditalic = monospace
)
