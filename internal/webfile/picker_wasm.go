//go:build wasm

package webfile

import (
	"syscall/js"
	"time"

	"fyne.io/fyne/v2"
)

var document = js.Global().Get("document")

// revokeAfter keeps a download's object URL alive long enough for the
// browser to start reading it.
const revokeAfter = time.Minute

// Pick asks for files through a hidden file input and calls done in a
// goroutine with their URIs, or none on cancel, and must run soon after a
// click or key press because a browser opens the picker only then.
func Pick(accept string, multiple bool, done func([]fyne.URI)) {
	input := document.Call("createElement", "input")
	input.Set("type", "file")
	if accept != "" {
		input.Set("accept", accept)
	}
	input.Set("multiple", multiple)
	input.Get("style").Set("display", "none")
	document.Get("body").Call("appendChild", input)

	var onChange, onCancel js.Func
	finish := func(uris []fyne.URI) {
		input.Call("removeEventListener", "change", onChange)
		input.Call("removeEventListener", "cancel", onCancel)
		onChange.Release()
		onCancel.Release()
		input.Call("remove")
		go done(uris)
	}
	onChange = js.FuncOf(func(js.Value, []js.Value) any {
		finish(AddAll(input.Get("files")))
		return nil
	})
	onCancel = js.FuncOf(func(js.Value, []js.Value) any {
		finish(nil)
		return nil
	})
	input.Call("addEventListener", "change", onChange)
	input.Call("addEventListener", "cancel", onCancel)

	if err := openPicker(input); err != nil {
		fyne.LogError("Could not open the file picker", err)
		finish(nil)
	}
}

// openPicker prefers showPicker, which throws NotAllowedError without user
// activation where click would fail silently and leave the input behind.
func openPicker(input js.Value) (err error) {
	if input.Get("showPicker").Type() != js.TypeFunction {
		input.Call("click")
		return nil
	}
	defer func() {
		if r := recover(); r != nil {
			jsErr, ok := r.(js.Error)
			if !ok {
				panic(r)
			}
			err = jsErr
		}
	}()
	input.Call("showPicker")
	return nil
}

// download is a variable so tests, which run without a DOM, can see what
// would be offered.
var download = func(name string, blob js.Value) error {
	urls := js.Global().Get("URL")
	href := urls.Call("createObjectURL", blob)

	a := document.Call("createElement", "a")
	a.Set("href", href)
	a.Set("download", name)
	a.Get("style").Set("display", "none")
	document.Get("body").Call("appendChild", a)
	a.Call("click")
	a.Call("remove")

	var revoke js.Func
	revoke = js.FuncOf(func(js.Value, []js.Value) any {
		urls.Call("revokeObjectURL", href)
		revoke.Release()
		return nil
	})
	js.Global().Call("setTimeout", revoke, revokeAfter.Milliseconds())
	return nil
}
