package container

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/internal/cache"
	"fyne.io/fyne/v2/internal/painter"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestThemeOverride_AddChild(t *testing.T) {
	b := widget.NewButton("Test", func() {})
	group := NewHBox(b)
	override := NewThemeOverride(group, test.Theme())

	child := widget.NewLabel("Added")
	assert.NotEqual(t, cache.WidgetTheme(b), cache.WidgetTheme(child))

	group.Add(child)
	override.Refresh()
	assert.Equal(t, cache.WidgetTheme(b), cache.WidgetTheme(child))
}

func TestThemeOverride_DestroyReleasesFaces(t *testing.T) {
	text := canvas.NewText("Test", nil)
	o := NewThemeOverride(text, monospaceTheme{test.Theme()})
	cache.Renderer(o)
	face := painter.CachedFontFace(fyne.TextStyle{}, nil, text)

	cache.DestroyRenderer(o)
	assert.NotSame(t, face, painter.CachedFontFace(fyne.TextStyle{}, nil, text))
}

func TestThemeOverride_Icons(t *testing.T) {
	b := widget.NewButtonWithIcon("", theme.HomeIcon(), func() {})
	o := NewThemeOverride(b, test.Theme())
	w := test.NewWindow(o)
	plain := w.Canvas().Capture().(*image.NRGBA)
	test.AssertImageMatches(t, "theme/icon-test-theme.png", plain)

	o.Theme = test.NewTheme()
	o.Refresh()
	changed := w.Canvas().Capture().(*image.NRGBA)
	test.AssertImageMatches(t, "theme/icon-other-theme.png", changed)
}

func TestThemeOverride_Refresh(t *testing.T) {
	b := widget.NewButton("Test", func() {})
	o := NewThemeOverride(b, test.Theme())
	w := test.NewWindow(o)
	plain := w.Canvas().Capture().(*image.NRGBA)
	test.AssertImageMatches(t, "theme/text-test-theme.png", plain)

	o.Theme = test.NewTheme()
	o.Refresh()
	changed := w.Canvas().Capture().(*image.NRGBA)
	test.AssertImageMatches(t, "theme/text-other-theme.png", changed)
}

func TestThemeOverride_CurrentTheme(t *testing.T) {
	custom, err := theme.FromJSON("{\"Colors\": {\"foreground\": \"#000000\"}}")
	assert.NoError(t, err)

	l := widget.NewLabel("Test")
	text := test.WidgetRenderer(l).Objects()[0].(*widget.RichText).Segments[0].Visual()
	assert.Equal(t, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, text.(*canvas.Text).Color)

	o := NewThemeOverride(l, custom)
	o.Refresh()

	text = test.WidgetRenderer(l).Objects()[0].(*widget.RichText).Segments[0].Visual()
	assert.Equal(t, color.NRGBA{R: 0, G: 0, B: 0, A: 0xff}, text.(*canvas.Text).Color)
}

type monospaceTheme struct{ fyne.Theme }

func (monospaceTheme) Font(fyne.TextStyle) fyne.Resource { return theme.DefaultTextMonospaceFont() }

// measuredText sizes itself as a widget like Entry does, measuring with no object.
type measuredText struct{ *canvas.Rectangle }

func (measuredText) MinSize() fyne.Size {
	return fyne.MeasureText("iiiiiiii", theme.TextSize(), fyne.TextStyle{})
}

func TestThemeOverride_MeasuringWithNoObjectUsesTheOverridesFont(t *testing.T) {
	test.NewTempApp(t)
	themes := []fyne.Theme{theme.DefaultTheme(), monospaceTheme{theme.DefaultTheme()}}
	for _, order := range [][]int{{0, 1}, {1, 0}} {
		painter.ClearFontCache()
		cache.ClearFontMetrics()
		var want, got []fyne.Size
		for _, i := range order {
			themed := canvas.NewText("", nil)
			cache.OverrideTheme(themed, themes[i])
			size, _ := painter.RenderedTextSizeFor(themed, "iiiiiiii", theme.TextSize(), fyne.TextStyle{}, nil)
			want = append(want, size)

			o := NewThemeOverride(measuredText{canvas.NewRectangle(nil)}, themes[i])
			got = append(got, o.MinSize())
		}
		assert.NotEqual(t, want[0], want[1])
		assert.Equal(t, want, got, "order %v", order)

		app := canvas.NewText("", nil)
		appSize, _ := painter.RenderedTextSizeFor(app, "iiiiiiii", theme.TextSize(), fyne.TextStyle{}, nil)
		assert.Equal(t, appSize, fyne.MeasureText("iiiiiiii", theme.TextSize(), fyne.TextStyle{}), "order %v", order)
	}
}

func TestThemeOverride_RefreshingWithTheSameThemeKeepsItsScope(t *testing.T) {
	text := canvas.NewText("Test", nil)
	group := NewVBox(text)
	o := NewThemeOverride(group, test.Theme())
	cache.Renderer(o)
	scope := o.scope
	face := painter.CachedFontFace(fyne.TextStyle{}, nil, text)

	for range 5 {
		added := canvas.NewText("Added", nil)
		group.Add(added)
		o.Refresh()
		assert.Equal(t, scope, o.scope)
		assert.Equal(t, scope, cache.WidgetScopeID(added))
		assert.Equal(t, cache.WidgetTheme(text), cache.WidgetTheme(added))
		assert.Same(t, face, painter.CachedFontFace(fyne.TextStyle{}, nil, text))
	}

	o.Theme = monospaceTheme{test.NewTheme()}
	o.Refresh()
	assert.NotEqual(t, scope, o.scope)
	assert.Equal(t, o.scope, cache.WidgetScopeID(text))
	assert.NotSame(t, face, painter.CachedFontFace(fyne.TextStyle{}, nil, text))

	scope = o.scope
	o.SetDeviceIsMobile(true)
	assert.NotEqual(t, scope, o.scope)
}

// sliceTheme cannot be compared with ==.
type sliceTheme struct {
	fyne.Theme
	_ []fyne.Resource
}

func TestThemeOverride_RefreshingWithANonComparableThemeRescopes(t *testing.T) {
	text := canvas.NewText("Test", nil)
	o := NewThemeOverride(text, sliceTheme{Theme: test.Theme()})
	scope := o.scope

	assert.NotPanics(t, o.Refresh)
	assert.NotEqual(t, scope, o.scope)
	assert.Equal(t, o.scope, cache.WidgetScopeID(text))
}
