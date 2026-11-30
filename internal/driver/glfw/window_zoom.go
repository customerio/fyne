//go:build !wasm && !test_web_driver

package glfw

import (
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/internal/async"
	"fyne.io/fyne/v2/internal/cache"
)

var _ desktop.Zoomer = (*window)(nil)

func (w *window) Zoom() float32 {
	return w.zoomFactor()
}

func (w *window) zoomFactor() float32 {
	if w.zoom <= 0 {
		return 1
	}
	return w.zoom
}

func (w *window) SetZoom(zoom float32) {
	if zoom <= 0 {
		zoom = 1
	}
	if w.view() == nil {
		w.zoom = zoom
		return
	}
	async.EnsureMain(func() { w.applyZoom(zoom) })
}

func (w *window) applyZoom(zoom float32) {
	w.zoom = zoom
	if w.isClosing() || w.viewport == nil {
		return
	}
	scale := w.calculatedScale()
	if scale == w.canvas.scale {
		return
	}
	w.canvas.scale = scale
	width, height := w.viewport.GetSize()
	w.canvas.Resize(w.computeCanvasSize(width, height))
	w.fitContent()
	w.RunWithContext(func() {
		cache.DeleteTextTexturesFor(w.canvas)
		if p := w.canvas.Painter(); p != nil {
			cache.RangeTexturesFor(w.canvas, p.Free)
		}
	})
	w.canvas.SetDirty()
}
