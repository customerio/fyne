package painter

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// emojiFixture reads the emoji font from the theme's source, because a web build embeds none.
func emojiFixture(t *testing.T) fyne.Resource {
	data, err := os.ReadFile("../../theme/font/EmojiOneColor.otf")
	if err != nil {
		t.Fatal(err)
	}
	return &fyne.StaticResource{StaticName: "EmojiOneColor.otf", StaticContent: data}
}

func TestSetDefaultEmojiFontPutsTheFontInTheFaceChain(t *testing.T) {
	original := theme.DefaultEmojiFont()
	t.Cleanup(func() {
		theme.SetDefaultEmojiFont(original)
		ClearFontCache()
	})
	fixture := emojiFixture(t)
	theme.SetDefaultEmojiFont(fixture)
	// No app is running here, so nothing applies the settings and the test clears the cache itself.
	ClearFontCache()

	face := CachedFontFace(fyne.TextStyle{}, nil, nil).Fonts.ResolveFace('😀')

	assert.NotNil(t, face)
	assert.Same(t, loadMeasureFont(fixture).Font, face.Font)
}
