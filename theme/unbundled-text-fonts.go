//go:build no_default_text_fonts

package theme

import "fyne.io/fyne/v2"

// The default text fonts are left out under no_default_text_fonts, so an app whose theme brings its own fonts is smaller.
var regular, bold, italic, bolditalic fyne.Resource
