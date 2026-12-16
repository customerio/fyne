package driver

import "fyne.io/fyne/v2"

// CaretPositioner is a focusable widget that draws a text caret, so a driver
// can open an input method's candidate window beside the caret.
type CaretPositioner interface {
	// CaretPosition returns the caret's position relative to the widget, and
	// its size.
	CaretPosition() (fyne.Position, fyne.Size)
}
