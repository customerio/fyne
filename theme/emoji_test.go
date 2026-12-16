package theme_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestSetDefaultEmojiFontAppliesTheSettingsAgain(t *testing.T) {
	a := test.NewTempApp(t)
	original := theme.DefaultEmojiFont()
	t.Cleanup(func() { theme.SetDefaultEmojiFont(original) })

	applied := 0
	a.Settings().AddListener(func(fyne.Settings) { applied++ })
	// The symbol font stands in for a fetched emoji font, because any font that parses will do.
	font := theme.DefaultSymbolFont()
	theme.SetDefaultEmojiFont(font)

	assert.Equal(t, font, theme.DefaultEmojiFont())
	assert.Equal(t, 1, applied)

	theme.SetDefaultEmojiFont(nil)
	assert.Nil(t, theme.DefaultEmojiFont())
	assert.Equal(t, 2, applied)
}

func TestSetDefaultEmojiFontKeepsTheFontWhenTheNewOneDoesNotParse(t *testing.T) {
	a := test.NewTempApp(t)
	original := theme.DefaultEmojiFont()
	t.Cleanup(func() { theme.SetDefaultEmojiFont(original) })
	font := theme.DefaultSymbolFont()
	theme.SetDefaultEmojiFont(font)

	applied := 0
	a.Settings().AddListener(func(fyne.Settings) { applied++ })
	theme.SetDefaultEmojiFont(&fyne.StaticResource{StaticName: "empty.otf"})
	theme.SetDefaultEmojiFont(&fyne.StaticResource{StaticName: "broken.otf", StaticContent: []byte("not a font")})

	assert.Equal(t, font, theme.DefaultEmojiFont())
	assert.Zero(t, applied)
}
