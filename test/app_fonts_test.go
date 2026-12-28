package test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/painter"
)

// TestNewAppAndThemeChangesKeepParsedFonts checks that a new test app and a
// settings change keep the fonts already parsed, and that RefreshFonts, which
// a font change goes through, drops them.
func TestNewAppAndThemeChangesKeepParsedFonts(t *testing.T) {
	a := NewApp()
	a.Settings().(*testSettings).RefreshFonts()
	fyne.MeasureText("parsed", 14, fyne.TextStyle{})
	parsed := painter.ParsedFontCount()
	assert.Positive(t, parsed)

	a = NewApp()
	assert.Equal(t, parsed, painter.ParsedFontCount(), "NewApp dropped the parsed fonts")

	a.Settings().(*testSettings).apply()
	assert.Equal(t, parsed, painter.ParsedFontCount(), "a settings change dropped the parsed fonts")

	a.Settings().(*testSettings).RefreshFonts()
	assert.Zero(t, painter.ParsedFontCount(), "RefreshFonts kept the parsed fonts")
}
