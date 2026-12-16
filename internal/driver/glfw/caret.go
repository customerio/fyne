package glfw

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// caretOf returns where focused draws its text caret in its canvas, and the
// caret's size, when focused is a widget that draws one.
func caretOf(focused fyne.Focusable, absolute func(fyne.CanvasObject) fyne.Position) (fyne.Position, fyne.Size, bool) {
	caret, ok := focused.(driver.CaretPositioner)
	if !ok {
		return fyne.Position{}, fyne.Size{}, false
	}
	obj, ok := focused.(fyne.CanvasObject)
	if !ok {
		return fyne.Position{}, fyne.Size{}, false
	}
	pos, size := caret.CaretPosition()
	return absolute(obj).Add(pos), size, true
}
