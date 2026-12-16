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

// focusOnPress focuses another object from MouseDown, or closes an overlay
// and optionally focuses another object, as a handler might.
type focusOnPress struct {
	*canvas.Rectangle
	down func()
}

func (f *focusOnPress) MouseDown(*desktop.MouseEvent) { f.down() }

func (*focusOnPress) MouseUp(*desktop.MouseEvent) {}

// entryLike focuses itself on MouseDown and takes double and secondary taps,
// as widget.Entry does, because Entry focuses through fyne.CurrentApp(),
// which is not this package's driver in these tests.
type entryLike struct {
	focusable
	w *window
}

func (e *entryLike) MouseDown(*desktop.MouseEvent) { e.w.canvas.Focus(e) }

func (*entryLike) MouseUp(*desktop.MouseEvent) {}

func (*entryLike) DoubleTapped(*fyne.PointEvent) {}

// TappedSecondary opens a popup menu as Entry's does.
func (e *entryLike) TappedSecondary(*fyne.PointEvent) {
	menu := canvas.NewRectangle(color.White)
	menu.Resize(fyne.NewSize(10, 10))
	menu.Move(fyne.NewPos(80, 80))
	e.w.canvas.Overlays().Add(container.NewWithoutLayout(menu))
}

func newEntryLike(w *window) *entryLike {
	e := &entryLike{w: w}
	e.SetMinSize(fyne.NewSize(100, 30))
	return e
}

func TestWindow_EntryPressedThenReleasedElsewhereStaysFocused(t *testing.T) {
	w := createWindow("Test")
	entry := newEntryLike(w.window)
	space := canvas.NewRectangle(color.Black)
	space.SetMinSize(fyne.NewSize(100, 60))
	w.SetContent(container.NewVBox(entry, space))
	w.Resize(fyne.NewSize(200, 200))
	repaintWindow(w)

	runOnMain(func() {
		w.moveMouse(20, 15)
		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
		w.moveMouse(20, 90)
		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
		assert.Equal(t, fyne.Focusable(entry), w.canvas.Focused())

		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
		assert.Nil(t, w.canvas.Focused(), "a click away still unfocuses it")
	})
}

func TestWindow_DoubleAndSecondaryClicksOnAnEntryKeepItFocused(t *testing.T) {
	w := createWindow("Test")
	entry := newEntryLike(w.window)
	w.SetContent(container.NewVBox(entry))
	w.Resize(fyne.NewSize(200, 200))
	repaintWindow(w)

	runOnMain(func() {
		w.moveMouse(20, 15)
		for range 2 {
			w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
			w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
		}
		assert.Equal(t, fyne.Focusable(entry), w.canvas.Focused(), "after a double click")

		w.mouseClicked(w.viewport, glfw.MouseButton2, glfw.Press, 0)
		w.mouseClicked(w.viewport, glfw.MouseButton2, glfw.Release, 0)
		assert.NotNil(t, w.canvas.Overlays().Top(), "the secondary tap opened its menu")
		w.canvas.Overlays().Remove(w.canvas.Overlays().Top())
		assert.Equal(t, fyne.Focusable(entry), w.canvas.Focused(), "after a secondary click")
	})
}

func TestWindow_SecondaryClickDuringAPressKeepsTheFocusThePressMade(t *testing.T) {
	w := createWindow("Test")
	target := &focusable{id: "target"}
	target.SetMinSize(fyne.NewSize(20, 20))
	space := canvas.NewRectangle(color.Black)
	space.SetMinSize(fyne.NewSize(20, 20))
	opener := &focusOnPress{Rectangle: canvas.NewRectangle(color.White)}
	opener.SetMinSize(fyne.NewSize(20, 20))
	opener.down = func() { w.canvas.Focus(target) }
	w.SetContent(container.NewHBox(opener, space, target))
	repaintWindow(w)

	runOnMain(func() {
		w.moveMouse(10, 10)
		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
		opener.down = func() {}
		w.mouseClicked(w.viewport, glfw.MouseButton2, glfw.Press, 0)
		w.mouseClicked(w.viewport, glfw.MouseButton2, glfw.Release, 0)
		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)

		assert.Equal(t, fyne.Focusable(target), w.canvas.Focused())
	})
}

func TestWindow_PressThatFocusesAnotherObjectInTheSameLayerKeepsIt(t *testing.T) {
	w := createWindow("Test")
	target := &focusable{id: "target"}
	target.SetMinSize(fyne.NewSize(20, 20))
	before := &focusable{id: "before"}
	before.SetMinSize(fyne.NewSize(20, 20))
	opener := &focusOnPress{Rectangle: canvas.NewRectangle(color.White)}
	opener.SetMinSize(fyne.NewSize(20, 20))
	opener.down = func() { w.canvas.Focus(target) }
	w.SetContent(container.NewHBox(opener, before, target))
	repaintWindow(w)

	runOnMain(func() {
		w.canvas.Focus(before)
		w.moveMouse(10, 10)
		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)

		assert.Equal(t, fyne.Focusable(target), w.canvas.Focused())
		assert.False(t, before.focused)
	})
}

func TestWindow_OverlayClosedByAPressIsNotAFocusMove(t *testing.T) {
	for name, refocus := range map[string]bool{"uncovered focus is cleared": false, "focus the handler restores is kept": true} {
		t.Run(name, func(t *testing.T) {
			w := createWindow("Test")
			below := &focusable{id: "below"}
			below.SetMinSize(fyne.NewSize(20, 20))
			space := canvas.NewRectangle(color.Black)
			space.SetMinSize(fyne.NewSize(40, 40))
			w.SetContent(container.NewHBox(space, below))
			w.Resize(fyne.NewSize(100, 100))
			repaintWindow(w)

			inOverlay := &focusable{id: "in overlay"}
			inOverlay.Resize(fyne.NewSize(10, 10))
			inOverlay.Move(fyne.NewPos(60, 60))
			closer := &focusOnPress{Rectangle: canvas.NewRectangle(color.White)}
			closer.Resize(fyne.NewSize(20, 20))
			overlay := container.NewWithoutLayout(closer, inOverlay)
			closer.down = func() {
				w.canvas.Overlays().Remove(overlay)
				if refocus {
					w.canvas.Focus(below)
				}
			}

			runOnMain(func() {
				if !refocus {
					w.canvas.Focus(below) // what closing the overlay uncovers
				}
				w.canvas.Overlays().Add(overlay)
				w.canvas.Focus(inOverlay)
				w.moveMouse(10, 10)
				w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
				w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)

				if refocus {
					assert.Equal(t, fyne.Focusable(below), w.canvas.Focused())
				} else {
					assert.Nil(t, w.canvas.Focused(), "the click away unfocuses what closing the overlay uncovered")
				}
			})
		})
	}
}
