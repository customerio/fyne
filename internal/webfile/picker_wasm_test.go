//go:build wasm

package webfile

import (
	"syscall/js"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fakeDocument = `(function (picker) {
	const doc = { created: [], body: { appendChild(el) { el.attached = true; } } };
	doc.createElement = function (tag) {
		const el = {
			tag, style: {}, listeners: {}, removed: false, clicked: 0, shown: 0,
			addEventListener(type, fn) { this.listeners[type] = fn; },
			removeEventListener(type, fn) { if (this.listeners[type] === fn) delete this.listeners[type]; },
			remove() { this.removed = true; },
			click() { this.clicked++; },
		};
		if (picker === "allowed") el.showPicker = function () { this.shown++; };
		if (picker === "denied") el.showPicker = function () { throw new DOMException("no activation", "NotAllowedError"); };
		doc.created.push(el);
		return el;
	};
	return doc;
})`

// withFakeDocument swaps the package's document for one whose inputs record
// what Pick does, with showPicker "allowed", "denied" or missing.
func withFakeDocument(t *testing.T, picker string) js.Value {
	t.Helper()
	fake := js.Global().Call("eval", fakeDocument).Invoke(picker)
	saved := document
	document = fake
	t.Cleanup(func() { document = saved })
	return fake
}

func picked(t *testing.T, done chan []fyne.URI) []fyne.URI {
	t.Helper()
	select {
	case uris := <-done:
		return uris
	case <-time.After(time.Second):
		t.Fatal("done was not called")
		return nil
	}
}

func assertCleanedUp(t *testing.T, input js.Value) {
	t.Helper()
	assert.True(t, input.Get("removed").Bool())
	assert.Zero(t, js.Global().Get("Object").Call("keys", input.Get("listeners")).Length())
}

func TestPickReturnsTheChosenFilesAndCleansUp(t *testing.T) {
	doc := withFakeDocument(t, "allowed")
	done := make(chan []fyne.URI, 1)

	Pick(".txt", true, func(uris []fyne.URI) { done <- uris })
	input := doc.Get("created").Index(0)
	assert.Equal(t, ".txt", input.Get("accept").String())
	assert.True(t, input.Get("multiple").Bool())
	assert.Equal(t, 1, input.Get("shown").Int())
	assert.Zero(t, input.Get("clicked").Int())

	input.Set("files", js.Global().Get("Array").New(newFile(t, "notes.txt", []byte("hi"))))
	input.Get("listeners").Call("change")

	uris := picked(t, done)
	require.Len(t, uris, 1)
	assert.Equal(t, "notes.txt", uris[0].Name())
	assertCleanedUp(t, input)
}

func TestPickCancelledReturnsNothingAndCleansUp(t *testing.T) {
	doc := withFakeDocument(t, "missing")
	done := make(chan []fyne.URI, 1)

	Pick("", false, func(uris []fyne.URI) { done <- uris })
	input := doc.Get("created").Index(0)
	assert.Equal(t, 1, input.Get("clicked").Int(), "click stands in for a missing showPicker")

	input.Get("listeners").Call("cancel")

	assert.Empty(t, picked(t, done))
	assertCleanedUp(t, input)
}

func TestPickWithoutUserActivationReturnsNothingAndCleansUp(t *testing.T) {
	doc := withFakeDocument(t, "denied")
	done := make(chan []fyne.URI, 1)

	Pick("", false, func(uris []fyne.URI) { done <- uris })

	assert.Empty(t, picked(t, done))
	assertCleanedUp(t, doc.Get("created").Index(0))
}
