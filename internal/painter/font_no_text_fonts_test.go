//go:build no_default_text_fonts

package painter_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/painter"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestTextMeasuresWithoutTheDefaultTextFonts(t *testing.T) {
	// The test theme draws with the default text fonts, so the default theme stands in for an app that brings its own.
	test.NewTempApp(t).Settings().SetTheme(theme.DefaultTheme())

	for _, style := range []fyne.TextStyle{{}, {Bold: true}, {Italic: true}, {Bold: true, Italic: true}} {
		faces := painter.CachedFontFace(style, nil, nil)
		size, _ := painter.MeasureString(faces.Fonts, "Hello", 14, style)
		assert.Positive(t, size.Width)
	}
}
