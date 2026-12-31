//go:build !no_glfw && !mobile

package glfw

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/internal/cache"
	"fyne.io/fyne/v2/widget"
)

// countedWidget draws a rectangle and a gradient, which has a texture of its
// own, and counts the renderers made and destroyed for it.
type countedWidget struct {
	widget.BaseWidget
	gradient        *canvas.LinearGradient
	made, destroyed int
}

func newCountedWidget() *countedWidget {
	w := &countedWidget{gradient: canvas.NewHorizontalGradient(color.Black, color.White)}
	w.ExtendBaseWidget(w)
	return w
}

func (w *countedWidget) CreateRenderer() fyne.WidgetRenderer {
	w.made++
	return &countedRenderer{WidgetRenderer: widget.NewSimpleRenderer(w.gradient), w: w}
}

type countedRenderer struct {
	fyne.WidgetRenderer
	w *countedWidget
}

func (r *countedRenderer) Destroy() {
	r.w.destroyed++
	r.WidgetRenderer.Destroy()
}

type neverReady struct{ noGate }

func (neverReady) ready() bool { return false }

// expireAtOnce makes cache entries expire after a millisecond, so every window
// is due a walk on every frame. Call it on the main goroutine.
func expireAtOnce() (restore func()) {
	valid := cache.ValidDuration
	cache.ValidDuration = time.Millisecond
	return func() {
		// what other tests' windows show must outlive this one
		cache.ValidDuration = valid
		cache.CleanUnpainted(d.markCachesAlive)
	}
}

func hasTexture(obj fyne.CanvasObject) bool {
	_, ok := cache.GetTexture(obj)
	return ok
}

func TestDrawSingleFrame_FreesWhatAnUnpaintedWindowReplaced(t *testing.T) {
	for name, stopPainting := range map[string]func(*window){
		"hidden":                      func(w *window) { w.Hide() },
		"not shown by the compositor": func(w *window) { w.frame = neverReady{} },
	} {
		t.Run(name, func(t *testing.T) {
			safe := createWindow("Test")
			defer safe.Close()
			runOnMain(func() {
				w := safe.window
				defer expireAtOnce()()
				kept, replaced := newCountedWidget(), newCountedWidget()
				row := container.NewStack(replaced)
				w.SetContent(container.NewGridWithRows(2, kept, row))
				w.Resize(fyne.NewSize(100, 100))
				w.Show()
				w.RunWithContext(func() { d.repaintWindow(w) })
				assert.True(t, hasTexture(replaced.gradient))
				assert.Equal(t, 1, replaced.made)

				stopPainting(w)
				for range 20 { // pushes, each rebuilding the row
					last := newCountedWidget()
					row.Objects = []fyne.CanvasObject{last}
					row.Refresh()
					time.Sleep(2 * time.Millisecond)
					d.drawSingleFrame()
					assert.Equal(t, 1, last.made)
					assert.Zero(t, last.destroyed, "a widget still in the window keeps its renderer")

					row.Objects = nil
					row.Refresh()
					time.Sleep(2 * time.Millisecond)
					d.drawSingleFrame()
					assert.Equal(t, 1, last.destroyed, "a replaced widget's renderer is destroyed")
				}
				assert.Equal(t, 1, replaced.destroyed)
				assert.Nil(t, cache.GetCanvasForObject(replaced))
				assert.False(t, hasTexture(replaced.gradient), "and its texture is freed")
				assert.Equal(t, 1, kept.made)
				assert.Zero(t, kept.destroyed)

				// shown again, it draws everything in it in its first frame
				w.frame = noGate{}
				w.Hide()
				w.Show()
				assert.True(t, hasTexture(kept.gradient))
				assert.Equal(t, 1, kept.made, "with the renderer it had")
			})
		})
	}
}

func TestDrawSingleFrame_HiddenWindowKeepsWhatOthersShow(t *testing.T) {
	safeShown, safeHidden := createWindow("Shown"), createWindow("Hidden")
	defer safeShown.Close()
	defer safeHidden.Close()
	runOnMain(func() {
		shown, hidden := safeShown.window, safeHidden.window
		defer expireAtOnce()()
		kept := newCountedWidget()
		shown.SetContent(kept)
		shown.Show()
		hidden.SetContent(newCountedWidget())

		// Expired, but the window's own walk is not due: so it is for a while
		// after the computer wakes, when only the wall clock has moved.
		shown.canvas.CheckDirtyAndClear()
		shown.lastWalkedTime = time.Now().Add(time.Hour)
		time.Sleep(2 * time.Millisecond)
		d.drawSingleFrame()

		assert.True(t, hasTexture(kept.gradient), "a window on screen keeps its textures")
		assert.Equal(t, 1, kept.made)
		assert.Zero(t, kept.destroyed)
	})
}
