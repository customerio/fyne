package painter_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/painter"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestSetDefaultEmojiFontReplacesTheCachedFaces(t *testing.T) {
	test.NewTempApp(t)
	original := theme.DefaultEmojiFont()
	t.Cleanup(func() { theme.SetDefaultEmojiFont(original) })

	theme.SetDefaultEmojiFont(nil)
	before := painter.CachedFontFace(fyne.TextStyle{}, nil, nil)
	assert.Same(t, before, painter.CachedFontFace(fyne.TextStyle{}, nil, nil))

	withEmojiFont(t)
	assert.NotSame(t, before, painter.CachedFontFace(fyne.TextStyle{}, nil, nil))
}
