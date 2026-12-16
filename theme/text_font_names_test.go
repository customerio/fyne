//go:build !no_default_text_fonts

package theme_test

// The default text fonts are NotoSans unless the build leaves them out.
const (
	textFontName       = "NotoSans-Regular.ttf"
	boldFontName       = "NotoSans-Bold.ttf"
	italicFontName     = "NotoSans-Italic.ttf"
	boldItalicFontName = "NotoSans-BoldItalic.ttf"
)
