//go:build wasm

package browser

import (
	"strconv"
	"syscall/js"
	"unicode/utf8"

	"fyne.io/fyne/v2/internal/goos"
)

var isMac = goos.BrowserOnMac()

var textInput js.Value

// addTextInput adds a hidden textarea that keeps the page's focus, so that
// dead keys, IMEs, the emoji picker, a virtual keyboard and paste, which
// keydown leaves to the browser, arrive there and become typed text and a
// paste shortcut.
func (w *Window) addTextInput(newJsFuncFrom func(func(js.Value, []js.Value) any) js.Func) {
	const off = "off"

	input := document.Call("createElement", "textarea")
	for name, value := range map[string]string{
		"aria-label":     "Keyboard input",
		"autocapitalize": off,
		"autocomplete":   off,
		"autocorrect":    off,
		"spellcheck":     "false",
		"wrap":           off,
	} {
		input.Call("setAttribute", name, value)
	}
	input.Set("style", "position: fixed; left: 0; bottom: 0; width: 1px; height: 1px; "+
		"padding: 0; border: 0; margin: 0; opacity: 0; resize: none; overflow: hidden; "+
		"white-space: pre; pointer-events: none; font-size: 16px;")
	document.Get("body").Call("appendChild", input)
	textInput = input

	listen := input.Get("addEventListener").Call("bind", input)
	listen.Invoke("compositionend", newJsFuncFrom(func(_ js.Value, args []js.Value) any {
		text := args[0].Get("data").String()
		input.Set("value", "")
		w.events.push(func() { w.typeText(text) })
		return nil
	}))
	listen.Invoke("input", newJsFuncFrom(func(_ js.Value, args []js.Value) any {
		ev := args[0]
		if ev.Get("isComposing").Bool() {
			return nil
		}
		input.Set("value", "")
		switch ev.Get("inputType").String() {
		case "insertText", "insertReplacementText":
			if data := ev.Get("data"); data.Type() == js.TypeString {
				text := data.String()
				w.events.push(func() { w.typeText(text) })
			}
		}
		return nil
	}))

	onPaste := newJsFuncFrom(func(_ js.Value, args []js.Value) any {
		ev := args[0]
		ev.Call("preventDefault")
		data := ev.Get("clipboardData")
		if data.IsNull() || data.IsUndefined() {
			return nil
		}
		p := newPaste(data.Call("getData", "text/plain").String())
		p.files = arrayFrom(data.Get("files"))
		w.pasted(p)
		return nil
	})
	document.Call("addEventListener", "paste", onPaste)

	w.removeTextInput = func() {
		document.Call("removeEventListener", "paste", onPaste)
		input.Call("remove")
		if textInput.Equal(input) {
			textInput = js.Undefined()
		}
	}

	FocusTextInput()
}

func (w *Window) pasted(p Paste) {
	w.events.push(func() {
		if w.pasteCallback != nil {
			w.pasteCallback(w, p)
		}
	})
}

// FocusTextInput gives the input textarea the page's focus, which also opens
// a virtual keyboard, so typed and composed text reaches the window.
func FocusTextInput() {
	if textInput.IsUndefined() || document.Get("activeElement").Equal(textInput) {
		return
	}
	textInput.Call("focus", map[string]any{"preventScroll": true})
}

// BlurTextInput takes focus from the input textarea, so a virtual keyboard
// closes.
func BlurTextInput() {
	if textInput.IsUndefined() {
		return
	}
	textInput.Call("blur")
}

// typeText drops control characters, because their keys already reached the
// key callback.
func (w *Window) typeText(text string) {
	if w.charCallback == nil {
		return
	}
	for _, r := range text {
		if isControl(r) {
			continue
		}
		w.charCallback(w, r)
	}
}

// keyText returns a key that is one printable rune or holds non-ASCII text,
// such as 👍🏽, because a longer ASCII key such as "Enter" is a name that types
// nothing.
func keyText(key string) string {
	if utf8.RuneCountInString(key) == 1 {
		if r, _ := utf8.DecodeRuneInString(key); isControl(r) {
			return ""
		}
		return key
	}
	for i := 0; i < len(key); i++ {
		if key[i] >= utf8.RuneSelf {
			return key
		}
	}
	return ""
}

func isControl(r rune) bool {
	const (
		space = 0x20
		del   = 0x7f
	)

	return r < space || r == del
}

// typesText reports whether a key pressed with mods types its text, so Option
// and AltGr type while Command and Control chords, including a Control+Alt
// that the browser does not report as AltGr, do not.
func typesText(mods ModifierKey, altGraph bool) bool {
	return mods&ModSuper == 0 && (mods&ModControl == 0 || altGraph)
}

// isPasteChord matches Command+V on a Mac, Control+V elsewhere (each with or
// without Shift) and Shift+Insert, so keydown leaves the platform's paste
// chord to the browser's paste event.
func isPasteChord(keyCode int, mods ModifierKey, mac bool) bool {
	const insertKeyCode = 45

	switch keyCode {
	case int(KeyV):
		if mac {
			return mods&^ModShift == ModSuper
		}
		return mods&^ModShift == ModControl
	case insertKeyCode:
		return mods == ModShift
	}
	return false
}

// minFontSize keeps the textarea's text at 16px or more, so iOS Safari does
// not zoom the page when the textarea takes focus.
const minFontSize = 16

// caret is where the input textarea sits, in CSS pixels.
type caret struct {
	left, top, height float64
}

// cssCaret converts a caret in framebuffer pixels to CSS pixels, at least one
// pixel tall so the textarea keeps a line.
func cssCaret(x, y, height, devicePixelRatio float64) caret {
	if devicePixelRatio <= 0 {
		devicePixelRatio = 1
	}
	return caret{
		left:   x / devicePixelRatio,
		top:    y / devicePixelRatio,
		height: max(height/devicePixelRatio, 1),
	}
}

// SetTextInputCaret moves the input textarea onto the app's text caret, given
// in framebuffer pixels, and sizes its text to the caret's line, so an IME
// opens its candidate window beside the caret.
func (w *Window) SetTextInputCaret(x, y, height float64) {
	if textInput.IsUndefined() {
		return
	}
	c := cssCaret(x, y, height, w.devicePixelRatio)
	if c == w.caret {
		return
	}
	w.caret = c

	style := textInput.Get("style")
	set := func(name string, px float64) {
		style.Call("setProperty", name, strconv.FormatFloat(px, 'f', 2, 64)+"px")
	}
	style.Call("setProperty", "bottom", "auto")
	set("left", c.left)
	set("top", c.top)
	set("height", c.height)
	set("font-size", max(c.height, minFontSize))
	set("line-height", c.height)
}
