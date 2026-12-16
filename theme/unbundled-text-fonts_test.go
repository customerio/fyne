//go:build no_default_text_fonts

package theme_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

func TestTheDefaultThemeDrawsTextInMonospaceWithoutTheTextFonts(t *testing.T) {
	assert.Nil(t, theme.DefaultTextFont())
	assert.Nil(t, theme.DefaultTextBoldFont())
	assert.Nil(t, theme.DefaultTextItalicFont())
	assert.Nil(t, theme.DefaultTextBoldItalicFont())

	th := theme.DefaultTheme()
	mono := theme.DefaultTextMonospaceFont()
	assert.Equal(t, mono, th.Font(fyne.TextStyle{}))
	assert.Equal(t, mono, th.Font(fyne.TextStyle{Bold: true}))
	assert.Equal(t, mono, th.Font(fyne.TextStyle{Italic: true}))
	assert.Equal(t, mono, th.Font(fyne.TextStyle{Bold: true, Italic: true}))
	assert.Equal(t, theme.DefaultSymbolFont(), th.Font(fyne.TextStyle{Symbol: true}))
}
