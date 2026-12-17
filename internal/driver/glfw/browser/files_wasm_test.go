//go:build wasm

package browser

import (
	"syscall/js"
	"testing"

	"github.com/stretchr/testify/assert"
)

func jsArray(items ...any) js.Value {
	return js.Global().Get("Array").New(items...)
}

func TestDropMovesTheCursorBeforeDeliveringTheFiles(t *testing.T) {
	var got []string
	w := &Window{}
	w.cursorPosCallback = func(_ *Window, x, y float64) {
		assert.Equal(t, 30.0, x)
		assert.Equal(t, 40.0, y)
		got = append(got, "cursor")
	}
	w.dropCallback = func(_ *Window, files js.Value) {
		assert.Equal(t, 2, files.Length())
		got = append(got, "drop")
	}

	w.drop(30, 40, jsArray("a", "b"))

	assert.Equal(t, []string{"cursor", "drop"}, got)
	x, y := w.GetCursorPos()
	assert.Equal(t, 30.0, x)
	assert.Equal(t, 40.0, y)
}

func TestDropOfNoFilesOnlyMovesTheCursor(t *testing.T) {
	moved, dropped := false, false
	w := &Window{}
	w.cursorPosCallback = func(*Window, float64, float64) { moved = true }
	w.dropCallback = func(*Window, js.Value) { dropped = true }

	w.drop(1, 2, jsArray())

	assert.True(t, moved)
	assert.False(t, dropped)
}

func TestCarriesFiles(t *testing.T) {
	transfer := func(types ...any) js.Value {
		dt := js.Global().Get("Object").New()
		dt.Set("types", jsArray(types...))
		return dt
	}

	assert.True(t, carriesFiles(transfer("text/plain", "Files")))
	assert.False(t, carriesFiles(transfer("text/plain")))
	assert.False(t, carriesFiles(js.Null()))
	assert.False(t, carriesFiles(js.Undefined()))
}

func TestPasteCarriesItsFiles(t *testing.T) {
	assert.Equal(t, 0, newPaste("text only").Files().Length())

	p := newPaste("")
	p.files = arrayFrom(jsArray("image.png"))
	assert.Equal(t, 1, p.Files().Length())
}

func TestPointerLeavingAndReturningIsReportedOnce(t *testing.T) {
	var got []bool
	w := &Window{}
	w.cursorEnterCallback = func(_ *Window, entered bool) { got = append(got, entered) }

	w.pointerEntered(true)
	w.pointerEntered(false)
	w.pointerEntered(false)
	w.pointerEntered(true)

	assert.Equal(t, []bool{false, true}, got, "the pointer starts inside, so only changes are sent")
}

func TestLeavesPage(t *testing.T) {
	event := func(related js.Value) js.Value {
		ev := js.Global().Get("Object").New()
		ev.Set("relatedTarget", related)
		return ev
	}

	assert.True(t, leavesPage(event(js.Null())))
	assert.False(t, leavesPage(event(js.Global().Get("Object").New())))
}

func TestCSSCaret(t *testing.T) {
	assert.Equal(t, caret{left: 50, top: 20, height: 9}, cssCaret(100, 40, 18, 2))
	assert.Equal(t, caret{left: 100, top: 40, height: 1}, cssCaret(100, 40, 0, 0), "no ratio counts as 1, and the line keeps a pixel")
}

func TestSetTextInputCaretMovesTheTextareaOnlyWhenTheCaretMoves(t *testing.T) {
	props := map[string]string{}
	writes := 0
	setProperty := js.FuncOf(func(_ js.Value, args []js.Value) any {
		props[args[0].String()] = args[1].String()
		writes++
		return nil
	})
	defer setProperty.Release()
	style := js.Global().Get("Object").New()
	style.Set("setProperty", setProperty)
	fake := js.Global().Get("Object").New()
	fake.Set("style", style)
	w := &Window{devicePixelRatio: 2, textInput: fake}
	w.SetTextInputCaret(100, 40, 36)

	assert.Equal(t, map[string]string{
		"bottom":      "auto",
		"left":        "50.00px",
		"top":         "20.00px",
		"height":      "18.00px",
		"font-size":   "18.00px",
		"line-height": "18.00px",
	}, props)

	before := writes
	w.SetTextInputCaret(100, 40, 36)
	assert.Equal(t, before, writes)

	w.SetTextInputCaret(120, 40, 36)
	assert.Equal(t, "60.00px", props["left"])

	w.SetTextInputCaret(120, 40, 20)
	assert.Equal(t, "10.00px", props["height"])
	assert.Equal(t, "16.00px", props["font-size"], "below 16px iOS Safari zooms on focus")
}

func TestEachWindowMovesOnlyItsOwnTextarea(t *testing.T) {
	textarea := func() (js.Value, map[string]string, js.Func) {
		props := map[string]string{}
		setProperty := js.FuncOf(func(_ js.Value, args []js.Value) any {
			props[args[0].String()] = args[1].String()
			return nil
		})
		style := js.Global().Get("Object").New()
		style.Set("setProperty", setProperty)
		input := js.Global().Get("Object").New()
		input.Set("style", style)
		return input, props, setProperty
	}
	inputA, propsA, releaseA := textarea()
	defer releaseA.Release()
	inputB, propsB, releaseB := textarea()
	defer releaseB.Release()
	a := &Window{devicePixelRatio: 1, textInput: inputA}
	b := &Window{devicePixelRatio: 1, textInput: inputB}

	a.SetTextInputCaret(10, 20, 16)

	assert.Equal(t, "10.00px", propsA["left"])
	assert.Empty(t, propsB)

	b.SetTextInputCaret(30, 40, 16)
	assert.Equal(t, "30.00px", propsB["left"])
	assert.Equal(t, "10.00px", propsA["left"])
}

func TestAWindowWithoutATextareaIgnoresTheCaret(t *testing.T) {
	w := &Window{devicePixelRatio: 1}
	w.SetTextInputCaret(10, 20, 16)
	w.BlurTextInput()
	assert.Equal(t, caret{}, w.caret)

	var none *Window
	none.FocusTextInput()
	none.BlurTextInput()
}

func TestRemoveEventListenersTakesOffEveryListenerAdded(t *testing.T) {
	record := js.Global().Call("eval", `(function () {
		const t = { added: [], removed: [] };
		t.addEventListener = function (type, fn) { this.added.push([type, fn]); };
		t.removeEventListener = function (type, fn) { this.removed.push([type, fn]); };
		return t;
	})()`)
	noop := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	defer noop.Release()
	w := &Window{}

	w.eventTarget(record).add("drop", noop)
	w.eventTarget(record).add("mouseout", noop)
	assert.Equal(t, 2, record.Get("added").Length())
	assert.Zero(t, record.Get("removed").Length())

	w.removeEventListeners()
	removed := record.Get("removed")
	assert.Equal(t, 2, removed.Length())
	assert.Equal(t, "drop", removed.Index(0).Index(0).String())
	assert.True(t, removed.Index(0).Index(1).Equal(noop.Value))
	assert.Equal(t, "mouseout", removed.Index(1).Index(0).String())

	w.removeEventListeners()
	assert.Equal(t, 2, record.Get("removed").Length(), "each listener is removed once")
}
