//go:build wasm

package browser

import (
	"sync"
	"sync/atomic"
	"syscall/js"
)

var clipboard = js.Global().Get("navigator").Get("clipboard")

// known is the clipboard text the page last saw, from its own write or a
// paste event, which holds until the page loses focus, because only then can
// another app or tab change the clipboard.
var known struct {
	sync.Mutex
	text  string
	valid bool
	// target is the window a granted read pastes into, the last one
	// created, because a page shows one.
	target *Window
}

func remember(text string) {
	known.Lock()
	known.text, known.valid = text, true
	known.Unlock()
}

// forgetClipboard drops the known text when the page loses focus, so the next
// read asks the browser for what another app may have copied.
func forgetClipboard() {
	known.Lock()
	known.text, known.valid = "", false
	known.Unlock()
}

// setReadTarget makes w the window a granted read pastes into.
func setReadTarget(w *Window) {
	known.Lock()
	known.target = w
	known.Unlock()
}

// dropReadTarget leaves no window to paste into when w was it, so a read
// granted after Destroy goes nowhere.
func dropReadTarget(w *Window) {
	known.Lock()
	if known.target == w {
		known.target = nil
	}
	known.Unlock()
}

// reading is set while a readText is outstanding, so repeated reads during a
// permission prompt start no second one.
var reading atomic.Bool

// GetClipboardString returns the clipboard text the page last saw while it
// kept focus, and otherwise "" at once, never waiting on navigator.clipboard,
// whose readText can wait on a permission prompt and would park the main loop.
// When it returns "" it starts a readText whose text, if the browser grants
// it, reaches the focused object as a paste, so a menu's Paste still works.
func GetClipboardString() string {
	known.Lock()
	text, valid := known.text, known.valid
	known.Unlock()
	if valid {
		return text
	}
	readClipboard()
	return ""
}

func readClipboard() {
	if !clipboard.Truthy() || clipboard.Get("readText").IsUndefined() || !reading.CompareAndSwap(false, true) {
		return
	}

	var read, failed js.Func
	done := func() {
		reading.Store(false)
		read.Release()
		failed.Release()
	}
	read = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer done()
		if len(args) == 0 || args[0].Type() != js.TypeString || args[0].String() == "" {
			return nil
		}
		known.Lock()
		w := known.target
		known.Unlock()
		if w != nil {
			w.pasted(newPaste(args[0].String()))
		}
		return nil
	})
	failed = js.FuncOf(func(js.Value, []js.Value) any {
		done() // denied, or outside a user gesture, which is the same as empty
		return nil
	})
	clipboard.Call("readText").Call("then", read, failed)
}

// SetClipboardString sets the system clipboard to the specified UTF-8 encoded string.
//
// This function may only be called from the main thread.
func SetClipboardString(str string) {
	clipboardWrites.Add(1)
	remember(str)
	if clipboard.Truthy() {
		clipboard.Call("writeText", str)
	}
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

// newPaste remembers its text as the clipboard's, because a paste event and a
// granted read both carry what the clipboard holds.
func newPaste(text string) Paste {
	remember(text)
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
