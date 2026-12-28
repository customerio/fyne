package painter

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-text/typesetting/font"
	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// TestClearFontCacheLetsShapedFacesGo shapes text with a face and clears the
// font cache: nothing should hold the face after that. The shaper kept a
// shape plan per face it had shaped with, so every clear, as each test app
// makes, left a parsed font set alive for the life of the process.
func TestClearFontCacheLetsShapedFacesGo(t *testing.T) {
	ClearFontCache()
	var freed atomic.Bool
	func() {
		face := loadMeasureFont(theme.DefaultTextFont())
		if face == nil {
			t.Fatal("failed to load the bundled text font")
		}
		runtime.SetFinalizer(face, func(any) { freed.Store(true) })
		faces := &dynamicFontMap{family: "test", faces: []*font.Face{face}, fixed: 1}
		size, _ := MeasureString(faces, "shaped once", 14, fyne.TextStyle{})
		assert.Positive(t, size.Width)
	}()

	ClearFontCache()
	for i := 0; i < 20 && !freed.Load(); i++ {
		runtime.GC() //nolint:revive // the finalizer that shows the face was freed runs only after a collection
		time.Sleep(10 * time.Millisecond)
	}
	assert.True(t, freed.Load(), "a face shaped before ClearFontCache is still reachable after it")
}

// TestClearFontFacesKeepsParsedFontsAndFreesFaces checks that ClearFontFaces
// reuses the parsed Font while dropping per-style faces and shaped runs, and
// resets parsedFonts once it grows past parsedFontsMax.
func TestClearFontFacesKeepsParsedFontsAndFreesFaces(t *testing.T) {
	ClearFontCache()
	var freed atomic.Bool
	var parsed *font.Font
	func() {
		face := CachedFontFace(fyne.TextStyle{}, nil, nil)
		dfm := face.Fonts.(*dynamicFontMap)
		parsed = dfm.faces[0].Font
		runtime.SetFinalizer(dfm.faces[0], func(any) { freed.Store(true) })
		size, _ := MeasureString(face.Fonts, "shaped once", 14, fyne.TextStyle{})
		assert.Positive(t, size.Width)
	}()
	countBefore := parsedFontCount.Load()
	assert.Positive(t, countBefore)

	ClearFontFaces()
	for i := 0; i < 20 && !freed.Load(); i++ {
		runtime.GC() //nolint:revive // the finalizer that shows the face was freed runs only after a collection
		time.Sleep(10 * time.Millisecond)
	}
	assert.True(t, freed.Load(), "a face shaped before ClearFontFaces is still reachable after it")
	assert.Equal(t, countBefore, parsedFontCount.Load(), "parsedFonts was cleared on ClearFontFaces")

	again := CachedFontFace(fyne.TextStyle{}, nil, nil).Fonts.(*dynamicFontMap)
	assert.Same(t, parsed, again.faces[0].Font, "the parsed Font was not reused across ClearFontFaces")

	parsedFontCount.Store(parsedFontsMax + 1)
	ClearFontFaces()
	assert.Zero(t, parsedFontCount.Load())
	assert.Zero(t, parsedFonts.Len())
}
