//go:build wasm

package browser

import (
	"sync"
	"sync/atomic"
	"syscall/js"
)

var clipboard = js.Global().Get("navigator").Get("clipboard")

// known is the clipboard text the page last saw, from its own write once the
// browser took it or from a paste event, which holds until the page loses
// focus, because only then can another app or tab change the clipboard.
var known struct {
	sync.Mutex
	text  string
	valid bool
	// target is the window whose event queue a granted read is delivered
	// on, the last one created, because a page shows one.
	target *Window
	// deliver gets the text of the read in flight, and is the latest asker's,
	// because a read waiting on a prompt answers whoever asked last.
	deliver func(Paste)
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

// setReadTarget makes w the window a granted read is delivered on.
func setReadTarget(w *Window) {
	known.Lock()
	known.target = w
	known.Unlock()
}

// dropReadTarget leaves no window to deliver on when w was it, so a read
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
// kept focus, and otherwise "", never waiting on navigator.clipboard, whose
// readText can wait on a permission prompt and would park the main loop.
func GetClipboardString() string {
	text, _ := KnownClipboardString()
	return text
}

// KnownClipboardString reports false when the page cannot know the clipboard
// without asking the browser, so a caller can tell "unknown" from empty.
func KnownClipboardString() (string, bool) {
	known.Lock()
	defer known.Unlock()
	return known.text, known.valid
}

// ReadClipboard asks the browser for the clipboard without waiting, and gives
// deliver its text on the window's event queue if the browser grants it, the
// clipboard holds text, and no paste or copy landed meanwhile, because the
// page then already holds a newer clipboard than the read's, and the newer
// paste was the one the person asked for.
func ReadClipboard(deliver func(Paste)) {
	known.Lock()
	known.deliver = deliver
	known.Unlock()
	if !clipboard.Truthy() || clipboard.Get("readText").IsUndefined() || !reading.CompareAndSwap(false, true) {
		return
	}

	writes, pastes := clipboardWrites.Load(), pasteEvents.Load()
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
		text := args[0].String()
		known.Lock()
		w, deliver := known.target, known.deliver
		stale := known.valid || clipboardWrites.Load() != writes || pasteEvents.Load() != pastes
		known.deliver = nil
		known.Unlock()
		if w == nil || deliver == nil || stale {
			return nil
		}
		w.events.push(func() { deliver(newPaste(text)) })
		return nil
	})
	failed = js.FuncOf(func(js.Value, []js.Value) any {
		known.Lock()
		known.deliver = nil
		known.Unlock()
		done() // denied, or outside a user gesture, which is the same as empty
		return nil
	})
	clipboard.Call("readText").Call("then", read, failed)
}

// SetClipboardString sets the system clipboard to the specified UTF-8 encoded
// string, and the page knows it only once writeText resolves, because until
// then, or if the browser refuses, the clipboard still holds what it held.
//
// This function may only be called from the main thread.
func SetClipboardString(str string) {
	writes := clipboardWrites.Add(1)
	forgetClipboard()
	if !clipboard.Truthy() {
		return
	}
	var wrote, failed js.Func
	release := func() {
		wrote.Release()
		failed.Release()
	}
	wrote = js.FuncOf(func(js.Value, []js.Value) any {
		release()
		if clipboardWrites.Load() == writes {
			remember(str)
		}
		return nil
	})
	failed = js.FuncOf(func(js.Value, []js.Value) any {
		release()
		return nil
	})
	if promise := clipboard.Call("writeText", str); promise.Type() == js.TypeObject {
		promise.Call("then", wrote, failed)
		return
	}
	release()
}

// clipboardWrites counts SetClipboardString calls, so a Paste can tell that
// the clipboard changed after its event.
var clipboardWrites atomic.Uint64

// pasteEvents counts paste events, so a read pending since before one is not
// delivered after it, even once the page has lost focus.
var pasteEvents atomic.Uint64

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
