//go:build go1.24

package painter

import (
	"image/color"
	"runtime"
	"slices"
	"testing"
	"weak"

	"github.com/go-text/typesetting/font"
	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2/canvas"
)

func TestTheFacesOfReleasedThemeScopesCanBeCollected(t *testing.T) {
	ClearFontCache()
	atlas := &GlyphAtlas{}
	text := canvas.NewText("Hello", color.Black)
	var releasedFaces []weak.Pointer[font.Face]
	var releasedItems []*dynamicFontMap
	refreshThemeOverride(t, atlas, text, 200, func(item *FontCacheItem) {
		releasedItems = append(releasedItems, item.Fonts.(*dynamicFontMap))
	})
	liveFaces := CachedFontFace(text.TextStyle, nil, text).Fonts.(*dynamicFontMap).faces
	// The shaper keeps the first face it shaped each parsed font with, so the first scope's faces are left out.
	for _, m := range releasedItems[1:] {
		for _, face := range m.faces {
			if !slices.Contains(liveFaces, face) {
				releasedFaces = append(releasedFaces, weak.Make(face))
			}
		}
	}
	releasedItems = nil
	assert.NotEmpty(t, releasedFaces)

	runtime.GC() //nolint:revive // the weak pointers show a face was freed only after a collection
	alive := 0
	for _, face := range releasedFaces {
		if face.Value() != nil {
			alive++
		}
	}
	assert.Zero(t, alive, "of %d released faces", len(releasedFaces))
	runtime.KeepAlive(atlas)
}
