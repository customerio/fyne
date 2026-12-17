package glfw

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/stretchr/testify/assert"
)

type plainFocusable struct {
	widget.BaseWidget
}

func (*plainFocusable) FocusGained()            {}
func (*plainFocusable) FocusLost()              {}
func (*plainFocusable) TypedRune(rune)          {}
func (*plainFocusable) TypedKey(*fyne.KeyEvent) {}

type caretWidget struct {
	plainFocusable
}

func (*caretWidget) CaretPosition() (fyne.Position, fyne.Size) {
	return fyne.NewPos(5, 6), fyne.NewSize(2, 14)
}

func TestCaretOfAddsTheWidgetsPositionToItsCaret(t *testing.T) {
	w := &caretWidget{}
	absolute := func(o fyne.CanvasObject) fyne.Position {
		assert.Same(t, w, o)
		return fyne.NewPos(100, 200)
	}

	pos, size, ok := caretOf(w, absolute)

	assert.True(t, ok)
	assert.Equal(t, fyne.NewPos(105, 206), pos)
	assert.Equal(t, fyne.NewSize(2, 14), size)
}

func TestCaretOfAWidgetWithNoCaret(t *testing.T) {
	absolute := func(fyne.CanvasObject) fyne.Position {
		t.Fatal("no caret, so no position is looked up")
		return fyne.Position{}
	}

	_, _, ok := caretOf(&plainFocusable{}, absolute)
	assert.False(t, ok)
	_, _, ok = caretOf(nil, absolute)
	assert.False(t, ok)
}
