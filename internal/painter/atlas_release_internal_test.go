package painter

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

type discardTexture struct{}

func (discardTexture) FlushGlyphs()                      {}
func (discardTexture) UploadGlyph(*image.RGBA, int, int) {}
func (discardTexture) ResizeAtlas(int)                   {}

// refreshThemeOverride draws text through atlas after each of n rescopes, as a
// ThemeOverride refreshed n times does, calling released with each scope's
// font cache item once that scope is released.
func refreshThemeOverride(t *testing.T, atlas *GlyphAtlas, text *canvas.Text, n int, released func(*FontCacheItem)) {
	// Use a font distinct from the root theme so each scope allocates and releases its own faces.
	th := scopeFontTheme{theme.DefaultTheme(), theme.DefaultSymbolFont()}
	scope := rescope(text, th, "")
	for range n {
		_, ok := atlas.TextQuads(nil, text, fyne.Position{}, 1, 0, 1000, discardTexture{})
		require.True(t, ok)
		item := CachedFontFace(text.TextStyle, nil, text)
		scope = rescope(text, th, scope)
		if released != nil {
			released(item)
		}
	}
	_, ok := atlas.TextQuads(nil, text, fyne.Position{}, 1, 0, 1000, discardTexture{})
	require.True(t, ok)
}

func TestGlyphAtlasForgetsTheFontsOfReleasedThemeScopes(t *testing.T) {
	ClearFontCache()
	atlas := &GlyphAtlas{}
	text := canvas.NewText("Hello", color.Black)
	var releasedItems []*FontCacheItem
	refreshThemeOverride(t, atlas, text, 200, func(item *FontCacheItem) { releasedItems = append(releasedItems, item) })

	live := CachedFontFace(text.TextStyle, nil, text)
	liveFaces := live.Fonts.(*dynamicFontMap).faces
	assert.Len(t, atlas.shaped, 1)
	for key := range atlas.shaped {
		assert.Same(t, live, key.face)
	}
	for key := range atlas.entries {
		assert.True(t, slices.Contains(liveFaces, key.face), "a glyph of a released scope's face is still in the atlas")
	}
	held := faceKeys(atlas)
	for _, item := range releasedItems {
		for _, face := range item.Fonts.(*dynamicFontMap).faces {
			if !slices.Contains(liveFaces, face) {
				assert.False(t, slices.Contains(held, face), "a released scope's face is still in the atlas")
			}
		}
	}
}

func faceKeys(atlas *GlyphAtlas) []*font.Face {
	var faces []*font.Face
	for key := range atlas.entries {
		faces = append(faces, key.face)
	}
	return faces
}
