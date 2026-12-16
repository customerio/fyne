package theme_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestSetEmojiFontAppliesTheSettingsAgain(t *testing.T) {
	a := test.NewTempApp(t)
	original := theme.DefaultEmojiFont()
	t.Cleanup(func() { theme.SetEmojiFont(original) })

	applied := 0
	a.Settings().AddListener(func(fyne.Settings) { applied++ })
	font := &fyne.StaticResource{StaticName: "fetched.otf"}
	theme.SetEmojiFont(font)

	assert.Equal(t, font, theme.DefaultEmojiFont())
	assert.Equal(t, 1, applied)

	theme.SetEmojiFont(nil)
	assert.Nil(t, theme.DefaultEmojiFont())
	assert.Equal(t, 2, applied)
}
