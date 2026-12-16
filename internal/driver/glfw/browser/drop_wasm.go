//go:build wasm

package browser

import "syscall/js"

// DropCallback receives the files dropped on the window, as a JavaScript
// array of Files, after the cursor callback has been told where they landed.
type DropCallback func(w *Window, files js.Value)

func (w *Window) SetDropCallback(cbfun DropCallback) (previous DropCallback) {
	previous = w.dropCallback
	w.dropCallback = cbfun
	return previous
}

// addDropTarget takes every file dragged over the page, so the browser never
// opens a dropped file in place of the app.
func (w *Window) addDropTarget(newJsFuncFrom func(func(js.Value, []js.Value) any) js.Func) {
	listen := w.eventTarget(document)
	listen.add("dragover", newJsFuncFrom(func(_ js.Value, args []js.Value) any {
		ev := args[0]
		dt := ev.Get("dataTransfer")
		if !carriesFiles(dt) {
			return nil
		}
		ev.Call("preventDefault")
		dt.Set("dropEffect", "copy")
		return nil
	}))
	listen.add("drop", newJsFuncFrom(func(_ js.Value, args []js.Value) any {
		ev := args[0]
		dt := ev.Get("dataTransfer")
		if !carriesFiles(dt) {
			return nil
		}
		ev.Call("preventDefault")
		files := arrayFrom(dt.Get("files"))
		x := ev.Get("clientX").Float() * w.devicePixelRatio
		y := ev.Get("clientY").Float() * w.devicePixelRatio
		w.events.push(func() { w.drop(x, y, files) })
		return nil
	}))
}

// drop moves the cursor to where the files landed first, because a drag from
// outside the page sends no mouse moves.
func (w *Window) drop(x, y float64, files js.Value) {
	w.cursorPos[0], w.cursorPos[1] = x, y
	if w.cursorPosCallback != nil {
		w.cursorPosCallback(w, x, y)
	}
	if w.dropCallback != nil && files.Length() > 0 {
		w.dropCallback(w, files)
	}
}

func carriesFiles(dt js.Value) bool {
	if dt.IsUndefined() || dt.IsNull() {
		return false
	}
	return arrayFrom(dt.Get("types")).Call("includes", "Files").Bool()
}

// arrayFrom copies a FileList, or any array-like, into an array, which stays
// readable after the event that carried it.
func arrayFrom(list js.Value) js.Value {
	if list.IsUndefined() || list.IsNull() {
		return js.Global().Get("Array").New()
	}
	return js.Global().Get("Array").Call("from", list)
}
