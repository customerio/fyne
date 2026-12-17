//go:build !no_glfw && !mobile

package glfw

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/stretchr/testify/assert"
)

func TestWindow_SetZoom(t *testing.T) {
	t.Run("given a zoom of 2, the canvas should draw at twice the scale in the same window", func(t *testing.T) {
		w := createWindow("Test")
		w.SetContent(canvas.NewRectangle(color.White))
		w.Resize(fyne.NewSize(200, 100))
		repaintWindow(w)

		var before fyne.Size
		var scale float32
		var width, height int
		runOnMain(func() {
			before, scale = w.canvas.Size(), w.canvas.Scale()
			width, height = w.viewport.GetSize()
		})

		var zoomer desktop.Zoomer = w.window
		zoomer.SetZoom(2)

		runOnMain(func() {
			assert.Equal(t, float32(2), zoomer.Zoom())
			assert.InDelta(t, scale*2, w.canvas.Scale(), 0.05)
			gotWidth, gotHeight := w.viewport.GetSize()
			assert.Equal(t, width, gotWidth)
			assert.Equal(t, height, gotHeight)
			assert.InDelta(t, before.Width/2, w.canvas.Size().Width, 1)
			assert.InDelta(t, before.Height/2, w.canvas.Size().Height, 1)
		})
	})

	t.Run("given a zoom of 0, the canvas should return to its own scale", func(t *testing.T) {
		w := createWindow("Test")
		w.SetContent(canvas.NewRectangle(color.White))
		w.Resize(fyne.NewSize(200, 100))
		repaintWindow(w)

		var before fyne.Size
		var scale float32
		runOnMain(func() { before, scale = w.canvas.Size(), w.canvas.Scale() })

		w.SetZoom(1.5)
		w.SetZoom(0)

		runOnMain(func() {
			assert.Equal(t, float32(1), w.Zoom())
			assert.Equal(t, scale, w.canvas.Scale())
			assert.InDelta(t, before.Width, w.canvas.Size().Width, 1)
		})
	})

	t.Run("given a zoom before the window exists, the canvas should be created at it", func(t *testing.T) {
		var w *window
		runOnMain(func() {
			w = d.CreateWindow("Test").(*window)
			w.SetZoom(2)
			w.create()
			w.cursorPosition = noCursor
		})
		runOnMain(func() {
			assert.Equal(t, float32(2), w.Zoom())
			assert.InDelta(t, calculateScale(userScale()*2, fyne.CurrentDevice().SystemScaleForWindow(w), w.detectScale()), w.canvas.Scale(), 0.001)
			assert.Greater(t, w.canvas.Scale(), calculateScale(userScale(), fyne.CurrentDevice().SystemScaleForWindow(w), w.detectScale()))
		})
	})
}
