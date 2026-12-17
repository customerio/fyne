//go:build wasm

package glfw

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"

	"github.com/stretchr/testify/assert"
)

func TestKeyToNameNamesPunctuation(t *testing.T) {
	for key, want := range map[browser.Key]fyne.KeyName{
		browser.KeyApostrophe:   fyne.KeyApostrophe,
		browser.KeyComma:        fyne.KeyComma,
		browser.KeyMinus:        fyne.KeyMinus,
		browser.KeyPeriod:       fyne.KeyPeriod,
		browser.KeySlash:        fyne.KeySlash,
		browser.KeySemicolon:    fyne.KeySemicolon,
		browser.KeyEqual:        fyne.KeyEqual,
		browser.KeyLeftBracket:  fyne.KeyLeftBracket,
		browser.KeyBackslash:    fyne.KeyBackslash,
		browser.KeyRightBracket: fyne.KeyRightBracket,
		browser.KeyGraveAccent:  fyne.KeyBackTick,
	} {
		assert.Equal(t, want, keyToName(key), "keyCode %d", key)
	}
}

func TestKeyToNameKeepsLettersDigitsAndNamedKeys(t *testing.T) {
	assert.Equal(t, fyne.KeyK, keyToName(browser.KeyK))
	assert.Equal(t, fyne.Key1, keyToName(browser.Key1))
	assert.Equal(t, fyne.KeyUp, keyToName(browser.KeyUp))
	assert.Equal(t, fyne.KeyEscape, keyToName(browser.KeyEscape))
	assert.Equal(t, fyne.KeyUnknown, keyToName(browser.Key(255)))
	assert.Equal(t, fyne.KeyUnknown, keyToName(browser.Key(173)), "the browser names Firefox's minus, so a raw 173 is another key")
	assert.Equal(t, fyne.KeyUnknown, keyToName(browser.KeyUnknown))
}
