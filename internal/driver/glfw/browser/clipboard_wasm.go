//go:build wasm

package browser

import (
	"sync/atomic"
	"syscall/js"
)

var clipboard = js.Global().Get("navigator").Get("clipboard")

// GetClipboardString returns the contents of the system clipboard, if it contains or is convertible to a UTF-8 encoded string.
//
// This function may only be called from the main thread.
func GetClipboardString() string {
	// The channel is buffered so the JS callbacks never block.
	text := make(chan string, 1)

	read := js.FuncOf(func(this js.Value, p []js.Value) any {
		content := p[0]
		if !content.Truthy() {
			text <- ""
			return nil
		}

		text <- content.String()
		return nil
	})
	defer read.Release()

	handleError := js.FuncOf(func(this js.Value, args []js.Value) any {
		text <- ""
		return nil
	})
	defer handleError.Release()

	clipboard.Call("readText").Call("then", read).Call("catch", handleError)
	return <-text
}

// SetClipboardString sets the system clipboard to the specified UTF-8 encoded string.
//
// This function may only be called from the main thread.
func SetClipboardString(str string) {
	clipboardWrites.Add(1)
	clipboard.Call("writeText", str)
}

// clipboardWrites counts SetClipboardString calls, so a Paste can tell that
// the clipboard changed after its event.
var clipboardWrites atomic.Uint64

// Paste is the text of one paste event, which stands in for the clipboard
// until the clipboard is next written, so the paste it triggers reads it
// without a permission prompt.
type Paste struct {
	text   string
	writes uint64
	files  js.Value
}

func newPaste(text string) Paste {
	return Paste{text: text, writes: clipboardWrites.Load()}
}

// Text reports false once the clipboard has been written since the paste
// event, because its text is then no longer what the clipboard holds.
func (p Paste) Text() (string, bool) {
	if clipboardWrites.Load() != p.writes {
		return "", false
	}
	return p.text, true
}

// Files returns the files the paste carried, as a JavaScript array, which is
// empty for a paste of text.
func (p Paste) Files() js.Value {
	if p.files.IsUndefined() {
		return arrayFrom(js.Undefined())
	}
	return p.files
}

// PasteCallback receives each paste event, so the app can dispatch its paste
// shortcut with the event's text.
type PasteCallback func(w *Window, p Paste)

func (w *Window) SetPasteCallback(cbfun PasteCallback) (previous PasteCallback) {
	previous = w.pasteCallback
	w.pasteCallback = cbfun
	return previous
}
