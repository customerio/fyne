//go:build !no_glfw && !mobile

package glfw

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/go-gl/glfw/v3.4/glfw"
	"github.com/stretchr/testify/assert"
)

// overlayOpener opens an overlay and focuses an object in it from MouseDown,
// as a button that acts on press does, or from Tapped.
type overlayOpener struct {
	*canvas.Rectangle
	open func()
	down bool
}

func (o *overlayOpener) MouseDown(*desktop.MouseEvent) {
	if o.down {
		o.open()
	}
}

func (*overlayOpener) MouseUp(*desktop.MouseEvent) {}

func (o *overlayOpener) Tapped(*fyne.PointEvent) {
	if !o.down {
		o.open()
	}
}

func TestWindow_FocusMadeWhileHandlingAClickSurvivesIt(t *testing.T) {
	for name, down := range map[string]bool{"on press": true, "on tap": false} {
		t.Run(name, func(t *testing.T) {
			w := createWindow("Test")
			target := &focusable{id: "close"}
			target.SetMinSize(fyne.NewSize(10, 10))
			target.Resize(fyne.NewSize(10, 10))
			target.Move(fyne.NewPos(60, 60))
			opener := &overlayOpener{Rectangle: canvas.NewRectangle(color.White), down: down}
			opener.SetMinSize(fyne.NewSize(20, 20))
			opener.open = func() {
				w.canvas.Overlays().Add(container.NewWithoutLayout(target))
				w.canvas.Focus(target)
			}
			other := &focusable{id: "other"}
			other.SetMinSize(fyne.NewSize(20, 20))
			w.SetContent(container.NewVBox(container.NewHBox(opener, other)))
			w.Resize(fyne.NewSize(100, 100))
			repaintWindow(w)

			runOnMain(func() {
				w.canvas.Focus(other)
				w.moveMouse(10, 10)
				w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
				w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)

				assert.Equal(t, target, w.canvas.Focused(), "the focus the click's handler made is kept")
				assert.True(t, target.focused)

				opener.open = func() {}
				w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
				w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
				assert.Nil(t, w.canvas.Focused(), "a later click away from it still unfocuses it")
			})
		})
	}
}
