//go:build wasm

package browser

import (
	"strconv"
	"syscall/js"
	"unicode/utf8"
)

// imeKeyCode is the keyCode a browser reports for a key an IME is handling, so
// keydown leaves such keys to the browser.
const imeKeyCode = 229

type keyEvent struct {
	code      string
	keyCode   int
	location  int
	key       string
	mods      ModifierKey
	repeat    bool
	composing bool
	altGraph  bool
}

func readKeyEvent(ke js.Value) keyEvent {
	return keyEvent{
		code:      ke.Get("code").String(),
		keyCode:   ke.Get("keyCode").Int(),
		location:  ke.Get("location").Int(),
		key:       ke.Get("key").String(),
		mods:      toModifierKey(ke),
		repeat:    ke.Get("repeat").Bool(),
		composing: ke.Get("isComposing").Bool(),
		altGraph:  ke.Call("getModifierState", "AltGraph").Bool(),
	}
}

// physical names the key pressed, falling back to its keyCode because
// synthesized events may carry no code.
func (e keyEvent) physical() string {
	if e.code != "" {
		return e.code
	}
	return "keyCode " + strconv.Itoa(e.keyCode)
}

// leftToBrowser reports a dead key, an IME's key or the paste chord, whose
// default is kept so the browser composes into the input textarea or fires
// paste.
func (e keyEvent) leftToBrowser(mac bool) bool {
	return e.composing || e.keyCode == imeKeyCode || e.key == "Dead" || e.key == "Process" ||
		isPasteChord(e.keyCode, e.mods, mac)
}

// usPunctuation is what a US layout types on each punctuation key, plain and
// shifted, so a key typing something else is known to be another layout's.
var usPunctuation = map[Key][2]string{
	KeyApostrophe:   {"'", "\""},
	KeyComma:        {",", "<"},
	KeyMinus:        {"-", "_"},
	KeyPeriod:       {".", ">"},
	KeySlash:        {"/", "?"},
	KeySemicolon:    {";", ":"},
	KeyEqual:        {"=", "+"},
	KeyLeftBracket:  {"[", "{"},
	KeyBackslash:    {"\\", "|"},
	KeyRightBracket: {"]", "}"},
	KeyGraveAccent:  {"`", "~"},
}

// Firefox reports these keyCodes for ; = and -, and 173 is also a media key
// elsewhere, so each counts only on the key its code names.
var firefoxPunctuation = map[int]struct {
	code string
	key  Key
}{
	59:  {"Semicolon", KeySemicolon},
	61:  {"Equal", KeyEqual},
	173: {"Minus", KeyMinus},
}

// appKey is the key an event names, KeyUnknown for a punctuation key typing
// a character outside its US pair, such as German ü or French ;, because the
// desktop driver names a key by its layout's character, unless Alt is held,
// because Option and AltGr change the character.
func (e keyEvent) appKey() Key {
	key := keyFromCode(e.keyCode, e.location)
	if ff, ok := firefoxPunctuation[e.keyCode]; ok && e.code == ff.code {
		key = ff.key
	}
	pair, ok := usPunctuation[key]
	if !ok || e.mods&ModAlt != 0 || utf8.RuneCountInString(e.key) != 1 || e.key == pair[0] || e.key == pair[1] {
		return key
	}
	return KeyUnknown
}

type keyChange struct {
	key    Key
	action Action
}

var modifierKeys = []struct {
	mod         ModifierKey
	left, right Key
}{
	{ModShift, KeyLeftShift, KeyRightShift},
	{ModControl, KeyLeftControl, KeyRightControl},
	{ModAlt, KeyLeftAlt, KeyRightAlt},
	{ModSuper, KeyLeftSuper, KeyRightSuper},
}

// keyDown queues a keydown with its text and reports whether to prevent its
// default, so the browser still handles a key left to it.
func (w *Window) keyDown(e keyEvent) bool {
	key := e.appKey()
	if e.leftToBrowser(isMac) {
		if w.skippedKeys == nil {
			w.skippedKeys = make(map[string]bool)
		}
		w.skippedKeys[e.physical()] = true
		w.queueKeyChanges(w.syncModifiers(e.mods, key), e.mods)
		return false
	}

	action := Press
	if e.repeat {
		action = Repeat
	}
	w.setKey(key, action)
	changes := w.syncModifiers(e.mods, key)
	var text string
	if typesText(e.mods, e.altGraph) {
		text = keyText(e.key)
	}
	w.events.push(func() {
		w.sendKeyChanges(changes, e.mods)
		if w.keyCallback != nil {
			w.keyCallback(w, key, e.keyCode, action, e.mods, text)
		}
	})
	return true
}

// keyUp sends no release for a key whose keydown was left to the browser,
// because the app never saw it pressed.
func (w *Window) keyUp(e keyEvent) {
	key := e.appKey()
	if physical := e.physical(); w.skippedKeys[physical] || e.composing || e.keyCode == imeKeyCode {
		delete(w.skippedKeys, physical)
		w.queueKeyChanges(w.syncModifiers(e.mods, key), e.mods)
		return
	}

	w.setKey(key, Release)
	changes := w.syncModifiers(e.mods, key)
	w.events.push(func() {
		w.sendKeyChanges(changes, e.mods)
		if w.keyCallback != nil {
			w.keyCallback(w, key, e.keyCode, Release, e.mods, "")
		}
	})
}

// syncModifiers presses or releases each modifier key whose state disagrees
// with the modifiers a key event reports held, and returns those changes, so
// that a modifier pressed or released while the page lacked focus is not
// missed by a widget that tracks modifiers from their own key events.
func (w *Window) syncModifiers(held ModifierKey, own Key) []keyChange {
	var changes []keyChange
	for _, m := range modifierKeys {
		if own == m.left || own == m.right {
			continue
		}
		left, right := w.isDown(m.left), w.isDown(m.right)
		switch {
		case held&m.mod != 0 && !left && !right:
			w.setKey(m.left, Press)
			changes = append(changes, keyChange{m.left, Press})
		case held&m.mod == 0:
			for _, k := range []Key{m.left, m.right} {
				if w.isDown(k) {
					w.setKey(k, Release)
					changes = append(changes, keyChange{k, Release})
				}
			}
		}
	}
	return changes
}

func (w *Window) queueKeyChanges(changes []keyChange, mods ModifierKey) {
	if len(changes) == 0 {
		return
	}
	w.events.push(func() { w.sendKeyChanges(changes, mods) })
}

func (w *Window) sendKeyChanges(changes []keyChange, mods ModifierKey) {
	if w.keyCallback == nil {
		return
	}
	for _, c := range changes {
		w.keyCallback(w, c.key, -1, c.action, mods, "")
	}
}

func (w *Window) isDown(k Key) bool {
	return k >= 0 && int(k) < len(w.keys) && w.keys[k] != Release
}

// setKey records no state for KeyUnknown or another negative key, because
// they index nothing.
func (w *Window) setKey(k Key, a Action) {
	if k < 0 {
		return
	}
	if need := int(k) + 1; need > len(w.keys) {
		w.keys = append(w.keys, make([]Action, need-len(w.keys))...)
	}
	w.keys[k] = a
}
