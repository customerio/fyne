package painter

import (
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/internal/cache"
	intTheme "fyne.io/fyne/v2/internal/theme"
	"fyne.io/fyne/v2/theme"
)

type scopeFontTheme struct {
	fyne.Theme
	font fyne.Resource
}

func (f scopeFontTheme) Font(fyne.TextStyle) fyne.Resource { return f.font }

// newResourceTheme builds a new resource on every Font call, as a theme loading its font on demand does.
type newResourceTheme struct {
	fyne.Theme
	calls *int
}

func (n newResourceTheme) Font(fyne.TextStyle) fyne.Resource {
	*n.calls++
	return fyne.NewStaticResource("loaded.ttf", theme.DefaultTextFont().Content())
}

func TestCachedFontFace_OverrideScopesShareFaces(t *testing.T) {
	ClearFontCache()
	CachedFontFace(fyne.TextStyle{}, nil, canvas.NewText("app", nil))
	parsed := mapLength(&parsedFonts)

	a, b := canvas.NewText("a", nil), canvas.NewText("b", nil)
	cache.OverrideTheme(a, scopeFontTheme{theme.DefaultTheme(), theme.DefaultTextFont()})
	cache.OverrideTheme(b, scopeFontTheme{theme.DefaultTheme(), theme.DefaultTextFont()})
	CachedFontFace(fyne.TextStyle{}, nil, a)
	CachedFontFace(fyne.TextStyle{}, nil, b)

	assert.Equal(t, parsed, mapLength(&parsedFonts))
}

func TestCachedFontFace_RefreshedOverrideFreesOldFaces(t *testing.T) {
	ClearFontCache()
	text := canvas.NewText("text", nil)
	th := scopeFontTheme{theme.DefaultTheme(), theme.DefaultTextFont()}
	scope := cache.OverrideTheme(text, th)
	CachedFontFace(fyne.TextStyle{Bold: true}, nil, text)
	entries := mapLength(&fontCache)

	for range 50 {
		scope = rescope(text, th, scope)
		CachedFontFace(fyne.TextStyle{Bold: true}, nil, text)
	}
	assert.Equal(t, entries, mapLength(&fontCache))
}

func TestCachedFontFace_ThemeWithNewResourcePerCall(t *testing.T) {
	ClearFontCache()
	calls := 0
	text := canvas.NewText("text", nil)
	th := newResourceTheme{theme.DefaultTheme(), &calls}
	scope := cache.OverrideTheme(text, th)

	first := CachedFontFace(fyne.TextStyle{}, nil, text)
	for range 100 {
		assert.Same(t, first, CachedFontFace(fyne.TextStyle{}, nil, text))
	}
	assert.Equal(t, 1, calls)

	entries, parsed := mapLength(&fontCache), mapLength(&parsedFonts)
	for range 50 {
		scope = rescope(text, th, scope)
		CachedFontFace(fyne.TextStyle{}, nil, text)
	}
	assert.Equal(t, entries, mapLength(&fontCache))
	assert.Equal(t, parsed, mapLength(&parsedFonts))
}

func TestCachedFontFace_ColorOnlyOverrideSharesRootFaces(t *testing.T) {
	ClearFontCache()
	root := CachedFontFace(fyne.TextStyle{}, nil, nil)
	entries := mapLength(&fontCache)

	a, b := canvas.NewText("a", nil), canvas.NewText("b", nil)
	scopeA := cache.OverrideTheme(a, scopeFontTheme{theme.Current(), theme.Current().Font(fyne.TextStyle{})})
	scopeB := cache.OverrideTheme(b, scopeFontTheme{theme.Current(), theme.Current().Font(fyne.TextStyle{})})

	assert.Same(t, root, CachedFontFace(fyne.TextStyle{}, nil, a))
	assert.Same(t, root, CachedFontFace(fyne.TextStyle{}, nil, b))
	assert.Equal(t, entries, mapLength(&fontCache), "color/size-only overrides should not allocate scoped fontCache entries")

	MeasureString(root.Fonts, "shared", 14, fyne.TextStyle{})
	ReleaseFontScope(scopeA)
	ReleaseFontScope(scopeB)
	assert.Same(t, root, CachedFontFace(fyne.TextStyle{}, nil, nil), "releasing a shared override must not evict root faces")
	assert.Contains(t, shapeCache, shapeKey{text: "shared", faces: root.Fonts.(*dynamicFontMap), size: float32ToFixed266(14)})
}

// symbolFontTheme overrides only the symbol font.
type symbolFontTheme struct {
	fyne.Theme
	symbol fyne.Resource
}

func (s symbolFontTheme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Symbol {
		return s.symbol
	}
	return s.Theme.Font(style)
}

func firstFace(t *testing.T, item *FontCacheItem) *font.Face {
	t.Helper()
	faces, ok := item.Fonts.(*dynamicFontMap)
	require.True(t, ok)
	require.NotEmpty(t, faces.faces)
	return faces.faces[0]
}

func TestCachedFontFace_SymbolOverrideDoesNotPoisonRoot(t *testing.T) {
	ClearFontCache()
	th := symbolFontTheme{theme.DefaultTheme(), theme.DefaultTextFont()}
	text := canvas.NewText("x", nil)
	scope := cache.OverrideTheme(text, th)

	// The first symbol face is asked for while the override renders, so
	// theme.Current() is the override's theme.
	intTheme.PushRenderingTheme(th, scope)
	scoped := CachedFontFace(fyne.TextStyle{Symbol: true}, nil, text)
	intTheme.PopRenderingTheme()
	root := CachedFontFace(fyne.TextStyle{Symbol: true}, nil, nil)

	assert.NotSame(t, root, scoped, "an override with its own symbol font gets its own faces")
	assert.Same(t, loadMeasureFont(theme.DefaultTextFont()).Font, firstFace(t, scoped).Font)
	assert.Same(t, loadMeasureFont(theme.DefaultSymbolFont()).Font, firstFace(t, root).Font,
		"the unscoped symbol faces must come from the app theme")
}

func TestCachedFontFace_SymbolOverrideAfterRootKeepsItsFont(t *testing.T) {
	ClearFontCache()
	root := CachedFontFace(fyne.TextStyle{Symbol: true}, nil, nil)
	text := canvas.NewText("x", nil)
	cache.OverrideTheme(text, symbolFontTheme{theme.DefaultTheme(), theme.DefaultTextFont()})

	scoped := CachedFontFace(fyne.TextStyle{Symbol: true}, nil, text)
	assert.NotSame(t, root, scoped)
	assert.Same(t, loadMeasureFont(theme.DefaultTextFont()).Font, firstFace(t, scoped).Font)
}

func TestCachedFontFace_SameSymbolFontOverrideSharesRoot(t *testing.T) {
	ClearFontCache()
	root := CachedFontFace(fyne.TextStyle{Symbol: true}, nil, nil)
	text := canvas.NewText("x", nil)
	cache.OverrideTheme(text, colorOnlyTheme{theme.Current()})

	assert.Same(t, root, CachedFontFace(fyne.TextStyle{Symbol: true}, nil, text))
}

// colorOnlyTheme changes nothing about fonts.
type colorOnlyTheme struct{ fyne.Theme }

func TestReleaseFontScope_DropsShapedStrings(t *testing.T) {
	ClearFontCache()
	text := canvas.NewText("text", nil)
	// Use a font distinct from the root theme so the override owns its own scope entry.
	scope := cache.OverrideTheme(text, scopeFontTheme{theme.DefaultTheme(), theme.DefaultSymbolFont()})
	scoped := CachedFontFace(fyne.TextStyle{}, nil, text)
	app := CachedFontFace(fyne.TextStyle{}, nil, nil)
	MeasureString(scoped.Fonts, "scoped", 14, fyne.TextStyle{})
	MeasureString(app.Fonts, "app", 14, fyne.TextStyle{})
	require.Len(t, shapeCache, 2)

	ReleaseFontScope(scope)
	assert.Len(t, shapeCache, 1)
	assert.Contains(t, shapeCache, shapeKey{text: "app", faces: app.Fonts.(*dynamicFontMap), size: float32ToFixed266(14)})
}

// rescope does what ThemeOverride does on each Refresh.
func rescope(o fyne.CanvasObject, th fyne.Theme, old string) string {
	scope := cache.OverrideTheme(o, th)
	ReleaseFontScope(old)
	return scope
}

func mapLength[K comparable, V any](m interface{ Range(func(K, V) bool) }) (n int) {
	m.Range(func(K, V) bool { n++; return true })
	return n
}
