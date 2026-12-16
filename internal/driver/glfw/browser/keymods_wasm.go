//go:build wasm

package browser

type keyChange struct {
	key    Key
	action Action
}

var modifierKeys = []struct {
	mod         ModifierKey
	left, right Key
}{
	{ModShift, KeyLeftShift, KeyRightShift},
	{ModControl, KeyLeftControl, KeyRightControl},
	{ModAlt, KeyLeftAlt, KeyRightAlt},
	{ModSuper, KeyLeftSuper, KeyRightSuper},
}

// syncModifiers presses or releases each modifier key whose state disagrees
// with the modifiers a key event reports held, and returns those changes, so
// that a modifier pressed or released while the page lacked focus is not
// missed by a widget that tracks modifiers from their own key events.
func (w *Window) syncModifiers(held ModifierKey) []keyChange {
	var changes []keyChange
	for _, m := range modifierKeys {
		left, right := w.keyDown(m.left), w.keyDown(m.right)
		switch {
		case held&m.mod != 0 && !left && !right:
			w.setKey(m.left, Press)
			changes = append(changes, keyChange{m.left, Press})
		case held&m.mod == 0:
			for _, k := range []Key{m.left, m.right} {
				if w.keyDown(k) {
					w.setKey(k, Release)
					changes = append(changes, keyChange{k, Release})
				}
			}
		}
	}
	return changes
}

func (w *Window) sendKeyChanges(changes []keyChange, mods ModifierKey) {
	if w.keyCallback == nil {
		return
	}
	for _, c := range changes {
		w.keyCallback(w, c.key, -1, c.action, mods)
	}
}

func (w *Window) keyDown(k Key) bool {
	return int(k) < len(w.keys) && w.keys[k] != Release
}

func (w *Window) setKey(k Key, a Action) {
	if need := int(k) + 1; need > len(w.keys) {
		w.keys = append(w.keys, make([]Action, need-len(w.keys))...)
	}
	w.keys[k] = a
}
