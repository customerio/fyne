//go:build wasm

package browser

import (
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
	} {
		assert.Equal(t, want, keyText(key), key)
	}
}

func TestTypesText(t *testing.T) {
	assert.True(t, typesText(0))
	assert.True(t, typesText(ModShift))
	assert.True(t, typesText(ModAlt), "Option types")
	assert.True(t, typesText(ModControl|ModAlt), "AltGr types")
	assert.False(t, typesText(ModControl))
	assert.False(t, typesText(ModSuper))
	assert.False(t, typesText(ModSuper|ModAlt))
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

	assert.Empty(t, w.syncModifiers(0))

	assert.Equal(t, []keyChange{{KeyLeftControl, Press}}, w.syncModifiers(ModControl))
	assert.True(t, w.keyDown(KeyLeftControl))
	assert.Empty(t, w.syncModifiers(ModControl), "a held modifier is pressed once")

	w.setKey(KeyRightShift, Press)
	assert.Empty(t, w.syncModifiers(ModControl|ModShift), "either side counts as held")

	assert.Equal(t, []keyChange{{KeyRightShift, Release}, {KeyLeftControl, Release}}, w.syncModifiers(0))
	assert.False(t, w.keyDown(KeyLeftControl))
	assert.False(t, w.keyDown(KeyRightShift))

	assert.Equal(t, []keyChange{{KeyLeftAlt, Press}, {KeyLeftSuper, Press}}, w.syncModifiers(ModAlt|ModSuper))
}

func TestSendKeyChanges(t *testing.T) {
	type sent struct {
		key    Key
		action Action
		mods   ModifierKey
	}
	var got []sent
	w := &Window{}
	w.keyCallback = func(_ *Window, key Key, _ int, action Action, mods ModifierKey) {
		got = append(got, sent{key, action, mods})
	}

	w.sendKeyChanges([]keyChange{{KeyLeftShift, Press}, {KeyLeftAlt, Release}}, ModShift)

	assert.Equal(t, []sent{{KeyLeftShift, Press, ModShift}, {KeyLeftAlt, Release, ModShift}}, got)
}

func TestTypeText(t *testing.T) {
	var got []rune
	w := &Window{}
	w.charCallback = func(_ *Window, r rune) { got = append(got, r) }

	w.typeText("é日\t\x7f😀\n")

	assert.Equal(t, []rune{'é', '日', '😀'}, got)
}

func TestRecentPaste(t *testing.T) {
	_, ok := recentPaste()
	assert.False(t, ok)

	setPasted("pasted é")
	text, ok := recentPaste()
	assert.True(t, ok)
	assert.Equal(t, "pasted é", text)
	text, ok = recentPaste()
	assert.True(t, ok, "a second read gets the text too")
	assert.Equal(t, "pasted é", text)

	pasted.at = time.Now().Add(-pastedFor - time.Second)
	_, ok = recentPaste()
	assert.False(t, ok)
}
