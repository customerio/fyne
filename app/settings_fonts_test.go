package app

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/painter"
)

func TestRefreshFontsClearsTheFontCacheBeforeTheLoopRuns(t *testing.T) {
	before := painter.CachedFontFace(fyne.TextStyle{}, nil, nil)
	assert.Same(t, before, painter.CachedFontFace(fyne.TextStyle{}, nil, nil))

	// No driver has added its settings listener, as before the loop starts, so only RefreshFonts can clear the cache.
	(&settings{}).RefreshFonts()

	assert.NotSame(t, before, painter.CachedFontFace(fyne.TextStyle{}, nil, nil))
}
