# browser

The browser backend of [github.com/fyne-io/glfw-js](https://github.com/fyne-io/glfw-js)
v0.4.0 (MIT, see LICENSE), moved here so the web driver's fixes live with it.
Only the wasm files are kept; the desktop backend went, since the desktop
driver uses go-gl/glfw directly.

Changes from upstream:

- The package is `browser`, not `glfw`.
- `SwapBuffers` waits at most 100 ms for an animation frame and asks for one
  only when none is outstanding, and the frame callback never blocks, so a
  hidden tab no longer freezes the app.
- The window focus and blur callbacks run in a goroutine, like the other
  input callbacks.
- Input events run in DOM order on one goroutine per window (`events_wasm.go`),
  each key with its modifier changes and the text it types.
- A key's text goes with the key to the key callback, by rune, so é, 日 and 😀
  arrive and the app can drop it when the key fired a menu shortcut. Option
  types, and Control+Alt types only when the browser reports AltGraph.
- Dead keys, IME keys and the paste chord keep their browser default, and their
  keyup sends no release. A hidden textarea (`textinput_wasm.go`) holds focus;
  its `compositionend` and non-composing `insertText` become typed text, and
  `FocusTextInput`/`BlurTextInput` let the app use it for a virtual keyboard.
- A paste event goes to a new paste callback as a `Paste`, whose text stands in
  for the clipboard until `SetClipboardString` next writes it.
  `GetClipboardString`'s callbacks never block.
- Before each key event, modifier presses and releases are sent wherever the
  event's modifier flags disagree with the keys seen, except for the event's
  own modifier (`keymods_wasm.go`); a modifier with no location counts as the
  left one; key events carry the DOM keyCode as their scancode.
- `SwapBuffers` returns at once in a hidden tab.
- `Destroy` removes the textarea and the paste listener before releasing their
  functions.
- The canvas and the textarea sit in a div with `role="application"` named by
  the window title, when it has one. `SetFocus` names the textarea after the
  focused object and, when focus moved, speaks it through a visually hidden
  polite live region, at once after 250 ms of quiet and otherwise once focus
  has been still for 250 ms (`a11y_wasm.go`).
