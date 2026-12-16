//go:build wasm

package browser

import (
	"strings"
	"sync"
	"syscall/js"
	"time"
	"unicode/utf8"
)

// imeKeyCode is the keyCode a browser reports for a key an IME is handling, so
// keydown leaves such keys to the browser.
const imeKeyCode = 229

// pastedFor is how long a paste event's text answers clipboard reads, so a
// widget that reads twice gets it both times and a later menu read asks the
// browser again.
const pastedFor = 2 * time.Second

var isMac = strings.Contains(js.Global().Get("navigator").Get("platform").String(), "Mac")

var pasted struct {
	sync.Mutex
	text string
	at   time.Time
}

// addTextInput adds a hidden textarea that keeps the page's focus, so that
// dead keys, IMEs, the emoji picker and paste, which keydown leaves to the
// browser, arrive there and become typed text and a clipboard read.
func (w *Window) addTextInput(newJsFuncFrom func(func(js.Value, []js.Value) any) js.Func) {
	input := document.Call("createElement", "textarea")
	for name, value := range map[string]string{
		"aria-label":     "Keyboard input",
		"autocapitalize": "off",
		"autocomplete":   "off",
		"autocorrect":    "off",
		"spellcheck":     "false",
	} {
		input.Call("setAttribute", name, value)
	}
	input.Set("style", "position: fixed; left: 0; bottom: 0; width: 1px; height: 1px; "+
		"padding: 0; border: 0; margin: 0; opacity: 0; resize: none; overflow: hidden; "+
		"pointer-events: none; font-size: 16px;")
	document.Get("body").Call("appendChild", input)
	w.input = input

	listen := input.Get("addEventListener").Call("bind", input)
	listen.Invoke("compositionend", newJsFuncFrom(func(this js.Value, args []js.Value) any {
		text := args[0].Get("data").String()
		input.Set("value", "")
		go w.typeText(text)
		return nil
	}))
	listen.Invoke("input", newJsFuncFrom(func(this js.Value, args []js.Value) any {
		ev := args[0]
		if ev.Get("isComposing").Bool() {
			return nil
		}
		input.Set("value", "")
		switch ev.Get("inputType").String() {
		case "insertText", "insertReplacementText":
			if data := ev.Get("data"); data.Type() == js.TypeString {
				go w.typeText(data.String())
			}
		}
		return nil
	}))
	document.Call("addEventListener", "paste", newJsFuncFrom(func(this js.Value, args []js.Value) any {
		ev := args[0]
		ev.Call("preventDefault")
		data := ev.Get("clipboardData")
		if data.IsNull() || data.IsUndefined() {
			return nil
		}
		setPasted(data.Call("getData", "text/plain").String())
		if w.keyCallback == nil {
			return nil
		}
		mods := ModControl
		if isMac {
			mods = ModSuper
		}
		go func() {
			w.keyCallback(w, KeyV, -1, Press, mods)
			w.keyCallback(w, KeyV, -1, Release, mods)
		}()
		return nil
	}))

	w.focusInput()
}

func (w *Window) focusInput() {
	if w.input.IsUndefined() || document.Get("activeElement").Equal(w.input) {
		return
	}
	w.input.Call("focus", map[string]any{"preventScroll": true})
}

// typeText drops control characters, because their keys already reached the
// key callback.
func (w *Window) typeText(text string) {
	if w.charCallback == nil {
		return
	}
	for _, r := range text {
		if r < 0x20 || r == 0x7f {
			continue
		}
		w.charCallback(w, r)
	}
}

// keyText returns a key that is one rune or holds non-ASCII text, such as 👍🏽,
// because a longer ASCII key such as "Enter" is a name that types nothing.
func keyText(key string) string {
	if utf8.RuneCountInString(key) == 1 {
		return key
	}
	for i := 0; i < len(key); i++ {
		if key[i] >= utf8.RuneSelf {
			return key
		}
	}
	return ""
}

// typesText reports whether a key pressed with mods types its text, so Option
// and AltGr (Ctrl+Alt) type while Command and Control chords do not.
func typesText(mods ModifierKey) bool {
	return mods&ModSuper == 0 && (mods&ModControl == 0 || mods&ModAlt != 0)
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

func setPasted(text string) {
	pasted.Lock()
	defer pasted.Unlock()
	pasted.text, pasted.at = text, time.Now()
}

func recentPaste() (string, bool) {
	pasted.Lock()
	defer pasted.Unlock()
	if pasted.at.IsZero() || time.Since(pasted.at) > pastedFor {
		return "", false
	}
	return pasted.text, true
}
