//go:build wasm

package glfw

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"
)

// updateAccessibility runs on every focus change and after every repaint,
// because Tab and overlays move focus without the canvas's OnFocus, so it acts
// only when the focused object or its description changed.
func (w *window) updateAccessibility() {
	view := w.view()
	if view == nil {
		return
	}

	focused := w.canvas.Focused()
	name, speech := describeFocus(focused)
	moved := focused != w.announcedFocus
	if !moved && name == w.focusName && speech == w.focusSpeech {
		return
	}
	w.announcedFocus, w.focusName, w.focusSpeech = focused, name, speech
	view.SetFocus(browser.Focus{Name: name, Speech: speech, Moved: moved})
}

func describeFocus(focused fyne.Focusable) (name, speech string) {
	accessible, ok := focused.(fyne.Accessible)
	if !ok {
		return "", ""
	}
	return browser.Describe(string(accessible.AccessibilityRole()), accessible.AccessibilityLabel())
}

func (w *window) cleanupAccessibilityForWindow() {
	w.announcedFocus = nil
	w.focusName, w.focusSpeech = "", ""
}
