//go:build wasm

package browser

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestKeyText(t *testing.T) {
	for key, want := range map[string]string{
		"a":     "a",
		"é":     "é",
		"日":     "日",
		"😀":     "😀",
		"👍🏽":    "👍🏽",
		"Enter": "",
		"Shift": "",
		"":      "",
		"\t":    "",
	} {
		assert.Equal(t, want, keyText(key), key)
	}
}

func TestTypesText(t *testing.T) {
	assert.True(t, typesText(0, false))
	assert.True(t, typesText(ModShift, false))
	assert.True(t, typesText(ModAlt, false), "Option types")
	assert.True(t, typesText(ModControl|ModAlt, true), "AltGr types")
	assert.False(t, typesText(ModControl|ModAlt, false), "Control+Alt without AltGr is a chord")
	assert.False(t, typesText(ModControl, false))
	assert.False(t, typesText(ModSuper, false))
	assert.False(t, typesText(ModSuper|ModAlt, false))
}

func TestIsPasteChord(t *testing.T) {
	const keyV, insert = 86, 45

	assert.True(t, isPasteChord(keyV, ModSuper, true))
	assert.True(t, isPasteChord(keyV, ModSuper|ModShift, true))
	assert.False(t, isPasteChord(keyV, ModControl, true))
	assert.False(t, isPasteChord(keyV, ModSuper|ModAlt, true))

	assert.True(t, isPasteChord(keyV, ModControl, false))
	assert.True(t, isPasteChord(keyV, ModControl|ModShift, false))
	assert.False(t, isPasteChord(keyV, ModSuper, false))
	assert.False(t, isPasteChord(keyV, ModControl|ModAlt, false))

	assert.True(t, isPasteChord(insert, ModShift, false))
	assert.False(t, isPasteChord(insert, ModShift|ModControl, false))
	assert.False(t, isPasteChord(insert, 0, true))
	assert.False(t, isPasteChord(keyV, 0, false))
}

func TestKeyFromCode(t *testing.T) {
	const none, left, right = 0, 1, 2

	assert.Equal(t, KeyLeftShift, keyFromCode(16, left))
	assert.Equal(t, KeyRightShift, keyFromCode(16, right))
	assert.Equal(t, KeyLeftShift, keyFromCode(16, none))
	assert.Equal(t, KeyLeftControl, keyFromCode(17, none))
	assert.Equal(t, KeyRightControl, keyFromCode(17, right))
	assert.Equal(t, KeyLeftAlt, keyFromCode(18, none))
	assert.Equal(t, KeyRightAlt, keyFromCode(18, right))
	assert.Equal(t, KeyA, keyFromCode(65, none))
}

func TestSyncModifiers(t *testing.T) {
	w := &Window{}

	assert.Empty(t, w.syncModifiers(0, KeyA))

	assert.Equal(t, []keyChange{{KeyLeftControl, Press}}, w.syncModifiers(ModControl, KeyA))
	assert.True(t, w.isDown(KeyLeftControl))
	assert.Empty(t, w.syncModifiers(ModControl, KeyA), "a held modifier is pressed once")

	w.setKey(KeyRightShift, Press)
	assert.Empty(t, w.syncModifiers(ModControl|ModShift, KeyA), "either side counts as held")

	assert.Equal(t, []keyChange{{KeyRightShift, Release}, {KeyLeftControl, Release}}, w.syncModifiers(0, KeyA))
	assert.False(t, w.isDown(KeyLeftControl))
	assert.False(t, w.isDown(KeyRightShift))

	assert.Equal(t, []keyChange{{KeyLeftAlt, Press}, {KeyLeftSuper, Press}}, w.syncModifiers(ModAlt|ModSuper, KeyA))
}

func TestSyncModifiersSkipsTheEventsOwnKey(t *testing.T) {
	w := &Window{}

	assert.Empty(t, w.syncModifiers(ModShift, KeyRightShift), "the right Shift's own press brings no left Shift")

	w.setKey(KeyLeftControl, Press)
	assert.Empty(t, w.syncModifiers(0, KeyLeftControl), "the Control release is the event itself")
	assert.True(t, w.isDown(KeyLeftControl))
}

type sentKey struct {
	key    Key
	action Action
	mods   ModifierKey
	text   string
}

func recordingWindow(t *testing.T) (*Window, <-chan sentKey) {
	sent := make(chan sentKey, 64)
	w := &Window{events: newEventQueue()}
	t.Cleanup(w.events.close)
	w.keyCallback = func(_ *Window, key Key, _ int, action Action, mods ModifierKey, text string) {
		sent <- sentKey{key, action, mods, text}
	}
	return w, sent
}

func receive(t *testing.T, sent <-chan sentKey, n int) []sentKey {
	t.Helper()
	var got []sentKey
	for range n {
		select {
		case k := <-sent:
			got = append(got, k)
		case <-time.After(time.Second):
			t.Fatalf("got %d of %d key events: %v", len(got), n, got)
		}
	}
	return got
}

func TestKeyDownSendsItsTextWithTheKey(t *testing.T) {
	w, sent := recordingWindow(t)

	assert.True(t, w.keyDown(keyEvent{code: "KeyE", keyCode: 69, key: "é", mods: ModAlt}))
	assert.True(t, w.keyDown(keyEvent{code: "KeyQ", keyCode: 81, key: "@", mods: ModControl | ModAlt, altGraph: true}))
	assert.True(t, w.keyDown(keyEvent{code: "KeyQ", keyCode: 81, key: "q", mods: ModControl | ModAlt}))

	assert.Equal(t, []sentKey{
		{KeyLeftAlt, Press, ModAlt, ""},
		{KeyE, Press, ModAlt, "é"},
		{KeyLeftControl, Press, ModControl | ModAlt, ""},
		{KeyQ, Press, ModControl | ModAlt, "@"},
		{KeyQ, Press, ModControl | ModAlt, ""},
	}, receive(t, sent, 5))
}

func TestPunctuationKeySendsItsKeyCodeWithAndWithoutShift(t *testing.T) {
	for _, k := range []struct {
		code           string
		keyCode        int
		plain, shifted string
		want           Key
	}{
		{"Quote", 222, "'", "\"", KeyApostrophe},
		{"Comma", 188, ",", "<", KeyComma},
		{"Minus", 189, "-", "_", KeyMinus},
		{"Period", 190, ".", ">", KeyPeriod},
		{"Slash", 191, "/", "?", KeySlash},
		{"Semicolon", 186, ";", ":", KeySemicolon},
		{"Equal", 187, "=", "+", KeyEqual},
		{"BracketLeft", 219, "[", "{", KeyLeftBracket},
		{"Backslash", 220, "\\", "|", KeyBackslash},
		{"BracketRight", 221, "]", "}", KeyRightBracket},
		{"Backquote", 192, "`", "~", KeyGraveAccent},
	} {
		w, sent := recordingWindow(t)
		assert.True(t, w.keyDown(keyEvent{code: k.code, keyCode: k.keyCode, key: k.plain, mods: ModSuper}))
		w.keyUp(keyEvent{code: k.code, keyCode: k.keyCode, key: k.plain, mods: ModSuper})
		assert.True(t, w.keyDown(keyEvent{code: k.code, keyCode: k.keyCode, key: k.shifted, mods: ModSuper | ModShift}))

		got := receive(t, sent, 5)
		assert.Equal(t, sentKey{k.want, Press, ModSuper, ""}, got[1], k.code)
		assert.Equal(t, sentKey{k.want, Press, ModSuper | ModShift, ""}, got[4], "%s with Shift is the same key", k.code)
	}
}

func TestAppKeyNamesFirefoxPunctuationOnlyOnItsKey(t *testing.T) {
	assert.Equal(t, KeySemicolon, keyEvent{code: "Semicolon", keyCode: 59, key: ";"}.appKey())
	assert.Equal(t, KeyEqual, keyEvent{code: "Equal", keyCode: 61, key: "="}.appKey())
	assert.Equal(t, KeyMinus, keyEvent{code: "Minus", keyCode: 173, key: "-"}.appKey())
	assert.Equal(t, Key(173), keyEvent{code: "AudioVolumeMute", keyCode: 173, key: "AudioVolumeMute"}.appKey(), "173 is a media key elsewhere")
}

func TestAppKeyIsUnknownForAnotherLayoutsPunctuation(t *testing.T) {
	for _, e := range []keyEvent{
		{code: "BracketLeft", keyCode: 186, key: "ü"},
		{code: "Minus", keyCode: 219, key: "ß"},
		{code: "Quote", keyCode: 222, key: "ä"},
		{code: "Backslash", keyCode: 191, key: "#"},
		{code: "KeyM", keyCode: 188, key: ";"},
		{code: "BracketLeft", keyCode: 186, key: "Ü", mods: ModShift},
	} {
		assert.Equal(t, KeyUnknown, e.appKey(), "%s typing %s", e.code, e.key)
	}

	assert.Equal(t, KeyLeftBracket, keyEvent{code: "BracketLeft", keyCode: 219, key: "{", mods: ModShift | ModSuper}.appKey())
	assert.Equal(t, KeyLeftBracket, keyEvent{code: "BracketLeft", keyCode: 219, key: "“", mods: ModAlt | ModSuper}.appKey(), "Option changes the character, not the key")
	assert.Equal(t, KeyComma, keyEvent{code: "Comma", keyCode: 188, key: "Unidentified"}.appKey(), "a key name that is no character keeps the keyCode's name")
}

func TestKeyUnknownPressAndReleaseTypeTheirText(t *testing.T) {
	w, sent := recordingWindow(t)

	assert.True(t, w.keyDown(keyEvent{code: "BracketLeft", keyCode: 186, key: "ü"}))
	w.keyUp(keyEvent{code: "BracketLeft", keyCode: 186, key: "ü"})

	assert.Equal(t, []sentKey{{KeyUnknown, Press, 0, "ü"}, {KeyUnknown, Release, 0, ""}}, receive(t, sent, 2))
	assert.False(t, w.isDown(KeyUnknown))
}

func TestKeyUpOfAKeyLeftToTheBrowserSendsOnlyModifiers(t *testing.T) {
	w, sent := recordingWindow(t)
	paste, modifier := ModControl, KeyLeftControl
	if isMac {
		paste, modifier = ModSuper, KeyLeftSuper
	}

	assert.False(t, w.keyDown(keyEvent{code: "Quote", keyCode: 222, key: "Dead"}))
	w.keyUp(keyEvent{code: "Quote", keyCode: 222, key: "Dead"})
	assert.False(t, w.keyDown(keyEvent{code: "KeyV", keyCode: 86, key: "v", mods: paste}))
	w.keyUp(keyEvent{code: "KeyV", keyCode: 86, key: "v"})
	w.keyDown(keyEvent{code: "KeyA", keyCode: 65, key: "a"})

	assert.Equal(t, []sentKey{
		{modifier, Press, paste, ""},
		{modifier, Release, 0, ""},
		{KeyA, Press, 0, "a"},
	}, receive(t, sent, 3))
	assert.Empty(t, w.skippedKeys)
}

func TestKeyEventsKeepTheirOrderWhileTheMainLoopIsParked(t *testing.T) {
	w, sent := recordingWindow(t)
	parked := make(chan struct{})
	record := w.keyCallback
	first := true
	w.keyCallback = func(win *Window, key Key, scancode int, action Action, mods ModifierKey, text string) {
		if first {
			first = false
			<-parked
		}
		record(win, key, scancode, action, mods, text)
	}

	w.keyDown(keyEvent{code: "KeyA", keyCode: 65, key: "a"})
	w.keyDown(keyEvent{code: "KeyB", keyCode: 66, key: "b"})
	close(parked)

	assert.Equal(t, []sentKey{{KeyA, Press, 0, "a"}, {KeyB, Press, 0, "b"}}, receive(t, sent, 2))
}

func TestCompositionStartIsQueuedAfterEarlierKeys(t *testing.T) {
	w, sent := recordingWindow(t)
	keys := 0
	record := w.keyCallback
	w.keyCallback = func(win *Window, key Key, scancode int, action Action, mods ModifierKey, text string) {
		keys++
		record(win, key, scancode, action, mods, text)
	}
	started := make(chan int, 1)
	w.SetCompositionStartCallback(func(*Window) { started <- keys })

	w.keyDown(keyEvent{code: "KeyA", keyCode: 65, key: "a"})
	assert.False(t, w.keyDown(keyEvent{code: "KeyK", keyCode: 229, key: "Process", composing: true}), "an IME's key is left to the browser")
	w.compositionStarted()

	assert.Equal(t, []sentKey{{KeyA, Press, 0, "a"}}, receive(t, sent, 1))
	select {
	case n := <-started:
		assert.Equal(t, 1, n, "the composition starts after the key before it")
	case <-time.After(time.Second):
		t.Fatal("no composition start")
	}
}

func TestCompositionStartWithNoCallbackDoesNothing(t *testing.T) {
	w, sent := recordingWindow(t)
	w.compositionStarted()
	w.keyDown(keyEvent{code: "KeyA", keyCode: 65, key: "a"})

	assert.Equal(t, []sentKey{{KeyA, Press, 0, "a"}}, receive(t, sent, 1), "the queue runs on past it")
}

func TestComposingLastsFromCompositionStartToEnd(t *testing.T) {
	w, _ := recordingWindow(t)
	typed := make(chan rune, 8)
	w.charCallback = func(_ *Window, r rune) { typed <- r }
	assert.False(t, w.Composing())

	w.compositionStarted()
	assert.True(t, w.Composing(), "set before the queue runs, so the next repaint already sees it")

	w.compositionEnded("日")
	assert.False(t, w.Composing())
	select {
	case r := <-typed:
		assert.Equal(t, '日', r)
	case <-time.After(time.Second):
		t.Fatal("the composed text was not typed")
	}
}

func TestPasteIsQueuedAfterEarlierKeys(t *testing.T) {
	w, sent := recordingWindow(t)
	pasted := make(chan string, 1)
	w.pasteCallback = func(_ *Window, p Paste) {
		text, _ := p.Text()
		pasted <- text
	}

	w.keyDown(keyEvent{code: "KeyA", keyCode: 65, key: "a"})
	w.pasted(newPaste("pasted é"))

	assert.Equal(t, []sentKey{{KeyA, Press, 0, "a"}}, receive(t, sent, 1))
	select {
	case text := <-pasted:
		assert.Equal(t, "pasted é", text)
	case <-time.After(time.Second):
		t.Fatal("no paste")
	}
}

func TestPasteTextLastsUntilTheClipboardIsWritten(t *testing.T) {
	written := ""
	write := js.FuncOf(func(_ js.Value, args []js.Value) any {
		written = args[0].String()
		return nil
	})
	defer write.Release()
	fake := js.Global().Get("Object").New()
	fake.Set("writeText", write)
	saved := clipboard
	clipboard = fake
	defer func() { clipboard = saved }()

	p := newPaste("pasted é")
	text, ok := p.Text()
	assert.True(t, ok)
	assert.Equal(t, "pasted é", text)
	text, ok = p.Text()
	assert.True(t, ok, "a second read gets the text too")
	assert.Equal(t, "pasted é", text)

	SetClipboardString("copied")
	assert.Equal(t, "copied", written)
	_, ok = p.Text()
	assert.False(t, ok)
	text, ok = newPaste("later").Text()
	assert.True(t, ok)
	assert.Equal(t, "later", text)
}

func TestSwapBuffersInAHiddenTabReturnsAtOnce(t *testing.T) {
	hidden := js.Global().Get("Object").New()
	hidden.Set("hidden", true)
	saved := document
	document = hidden
	defer func() { document = saved }()

	w := &Window{}
	assert.NoError(t, w.SwapBuffers(), "no wait and no frame request, which would panic on a nil requestAnimationFrame")
	assert.False(t, framePending.Load())
}

func TestSendKeyChanges(t *testing.T) {
	var got []sentKey
	w := &Window{}
	w.keyCallback = func(_ *Window, key Key, _ int, action Action, mods ModifierKey, text string) {
		got = append(got, sentKey{key, action, mods, text})
	}

	w.sendKeyChanges([]keyChange{{KeyLeftShift, Press}, {KeyLeftAlt, Release}}, ModShift)

	assert.Equal(t, []sentKey{{KeyLeftShift, Press, ModShift, ""}, {KeyLeftAlt, Release, ModShift, ""}}, got)
}

func TestTypeText(t *testing.T) {
	var got []rune
	w := &Window{}
	w.charCallback = func(_ *Window, r rune) { got = append(got, r) }

	w.typeText("é日\t\x7f😀\n")

	assert.Equal(t, []rune{'é', '日', '😀'}, got)
}
