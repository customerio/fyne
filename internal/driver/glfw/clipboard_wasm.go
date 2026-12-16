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

// Content returns the clipboard content
func (c clipboard) Content() string {
	return browser.GetClipboardString()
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

func (c pasteClipboard) SetContent(content string) {
	browser.SetClipboardString(content)
}
