//go:build wasm

package browser

import "syscall/js"

// addPointerLeave tells the cursor enter callback when the pointer leaves the
// page and comes back, because no mouse move follows it out, so whatever it
// hovered would stay hovered.
func (w *Window) addPointerLeave(newJsFuncFrom func(func(js.Value, []js.Value) any) js.Func) {
	listen := w.eventTarget(document)
	listen.add("mouseout", newJsFuncFrom(func(_ js.Value, args []js.Value) any {
		if leavesPage(args[0]) {
			w.events.push(func() { w.pointerEntered(false) })
		}
		return nil
	}))
	listen.add("mouseover", newJsFuncFrom(func(_ js.Value, args []js.Value) any {
		if leavesPage(args[0]) {
			w.events.push(func() { w.pointerEntered(true) })
		}
		return nil
	}))
}

// leavesPage reports a mouseout to, or a mouseover from, outside the page,
// which is the only time either has no related element.
func leavesPage(ev js.Value) bool {
	related := ev.Get("relatedTarget")
	return related.IsNull() || related.IsUndefined()
}

func (w *Window) pointerEntered(entered bool) {
	if entered != w.pointerOutside {
		return
	}
	w.pointerOutside = !entered
	if w.cursorEnterCallback != nil {
		w.cursorEnterCallback(w, entered)
	}
}
