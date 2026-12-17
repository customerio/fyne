//go:build wasm

package browser

import "syscall/js"

// eventTarget adds listeners to a page object and records how to remove each,
// so Destroy can take them all off before it releases their functions.
type eventTarget struct {
	w      *Window
	target js.Value
}

func (w *Window) eventTarget(target js.Value) eventTarget {
	return eventTarget{w: w, target: target}
}

func (t eventTarget) add(event string, fn js.Func) {
	t.target.Call("addEventListener", event, fn)
	t.w.removeListeners = append(t.w.removeListeners, func() {
		t.target.Call("removeEventListener", event, fn)
	})
}

func (w *Window) removeEventListeners() {
	for _, remove := range w.removeListeners {
		remove()
	}
	w.removeListeners = nil
}
