//go:build wasm || test_web_driver

package glfw

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"
)

// Declare conformity with Clipboard interface
var _ fyne.Clipboard = clipboard{}

func NewClipboard() fyne.Clipboard {
	return clipboard{}
}

// clipboard represents the system clipboard
type clipboard struct{}

// Content returns the clipboard text the page knows, else "" at once,
// because the browser's read can wait on a permission prompt, and then asks
// the browser, so a menu's Paste still reaches the widget it was for.
func (clipboard) Content() string {
	if text, ok := browser.KnownClipboardString(); ok {
		return text
	}
	readIntoFocused(readWindow)
	return ""
}

// readWindow is the page's window, whose focused object a granted read
// pastes into, set when it is created because a page shows one.
var readWindow *window

// readIntoFocused asks the browser for the clipboard and pastes its text into
// the object focused now only if that object is still focused when the
// browser answers, because the Paste that asked was that object's.
func readIntoFocused(w *window) {
	if w == nil {
		return
	}
	asked := w.canvas.Focused()
	if _, ok := asked.(fyne.Shortcutable); !ok {
		return
	}
	browser.ReadClipboard(func(p browser.Paste) {
		runOnMain(func() { pasteIfStillFocused(w.canvas, asked, p) })
	})
}

// pasteIfStillFocused drops the read when focus moved since the Paste asked,
// so the text never lands in a widget that did not ask for it.
func pasteIfStillFocused(c *glCanvas, asked fyne.Focusable, p browser.Paste) {
	target, ok := asked.(fyne.Shortcutable)
	if !ok || c.Focused() != asked {
		return
	}
	target.TypedShortcut(&fyne.ShortcutPaste{Clipboard: pasteClipboard{paste: p}})
}

// SetContent sets the clipboard content
func (c clipboard) SetContent(content string) {
	browser.SetClipboardString(content)
}

// pasteClipboard answers with a paste event's text until the clipboard is
// next written, so the paste shortcut that event dispatches raises no
// permission prompt.
type pasteClipboard struct {
	paste browser.Paste
}

func (c pasteClipboard) Content() string {
	if text, ok := c.paste.Text(); ok {
		return text
	}
	return browser.GetClipboardString()
}

func (pasteClipboard) SetContent(content string) {
	browser.SetClipboardString(content)
}
