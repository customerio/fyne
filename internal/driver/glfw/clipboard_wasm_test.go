//go:build wasm

package glfw

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"

	"github.com/stretchr/testify/assert"
)

// pasteTarget is a focusable that records the shortcuts it gets.
type pasteTarget struct {
	canvas.Rectangle
	shortcuts []fyne.Shortcut
}

func (*pasteTarget) FocusGained()                    {}
func (*pasteTarget) FocusLost()                      {}
func (*pasteTarget) TypedRune(rune)                  {}
func (*pasteTarget) TypedKey(*fyne.KeyEvent)         {}
func (p *pasteTarget) TypedShortcut(s fyne.Shortcut) { p.shortcuts = append(p.shortcuts, s) }

func TestGrantedReadPastesOnlyIntoTheObjectThatAsked(t *testing.T) {
	asked, other := &pasteTarget{}, &pasteTarget{}
	c := newCanvas()
	c.SetContent(container.NewVBox(asked, other))
	c.Focus(asked)

	pasteIfStillFocused(c, asked, browser.Paste{})
	assert.Len(t, asked.shortcuts, 1)
	assert.IsType(t, &fyne.ShortcutPaste{}, asked.shortcuts[0])

	c.Focus(other)
	pasteIfStillFocused(c, asked, browser.Paste{})
	assert.Len(t, asked.shortcuts, 1, "focus moved since the Paste asked, so the read is dropped")
	assert.Empty(t, other.shortcuts)

	c.Unfocus()
	pasteIfStillFocused(c, asked, browser.Paste{})
	assert.Len(t, asked.shortcuts, 1)
}
