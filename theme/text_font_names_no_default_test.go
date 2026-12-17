//go:build no_default_text_fonts

package theme_test

// The default text fonts are the monospace font when the build leaves NotoSans out.
const (
	textFontName       = "DejaVuSansMono-Powerline.ttf"
	boldFontName       = textFontName
	italicFontName     = textFontName
	boldItalicFontName = textFontName
)
